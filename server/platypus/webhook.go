package platypus

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MicahParks/jwkset"
	keyfunc "github.com/MicahParks/keyfunc/v3"
	"github.com/monetr/monetr/server/crumbs"
	"github.com/monetr/monetr/server/logging"
	"github.com/pkg/errors"
	plaid "github.com/plaid/plaid-go/v51"
)

type WebhookVerificationKey struct {
	// The alg member identifies the cryptographic algorithm family used with the key.
	Alg string `json:"alg"`
	// The crv member identifies the cryptographic curve used with the key.
	Crv string `json:"crv"`
	// The kid (Key ID) member can be used to match a specific key. This can be used, for instance, to choose among a set of keys within the JWK during key rollover.
	Kid string `json:"kid"`
	// The kty (key type) parameter identifies the cryptographic algorithm family used with the key, such as RSA or EC.
	Kty string `json:"kty"`
	// The use (public key use) parameter identifies the intended use of the public key.
	Use string `json:"use"`
	// The x member contains the x coordinate for the elliptic curve point.
	X string `json:"x"`
	// The y member contains the y coordinate for the elliptic curve point.
	Y         string `json:"y"`
	CreatedAt int32  `json:"created_at"`
	ExpiredAt *int32 `json:"expired_at"`
}

func NewWebhookVerificationKeyFromPlaid(
	input *plaid.JwkPublicKey,
) (WebhookVerificationKey, error) {
	var expiredAt *int32
	if input.GetExpiredAt() != nil {
		expiredAt = new(int32(*input.GetExpiredAt()))
	}

	return WebhookVerificationKey{
		Alg:       input.GetAlg(),
		Crv:       input.GetCrv(),
		Kid:       input.GetKid(),
		Kty:       input.GetKty(),
		Use:       input.GetUse(),
		X:         input.GetX(),
		Y:         input.GetY(),
		CreatedAt: int32(input.GetCreatedAt()),
		ExpiredAt: expiredAt,
	}, nil
}

type WebhookVerification interface {
	GetVerificationKey(
		ctx context.Context,
		keyId string,
	) (keyfunc.Keyfunc, error)
	Close() error
}

var (
	_ WebhookVerification = &memoryWebhookVerification{}
)

func NewInMemoryWebhookVerification(
	log *slog.Logger,
	plaid Platypus,
	cleanupInterval time.Duration,
) WebhookVerification {
	verification := &memoryWebhookVerification{
		closed:        0,
		log:           log,
		plaid:         plaid,
		lock:          sync.Mutex{},
		cache:         map[string]*keyCacheItem{},
		cleanupTicker: time.NewTicker(cleanupInterval),
		closer:        make(chan chan error, 1),
	}
	go verification.cacheWorker() // Start the background worker.

	return verification
}

type keyCacheItem struct {
	expiration  time.Time
	keyFunction keyfunc.Keyfunc
}

type memoryWebhookVerification struct {
	closed        uint32
	log           *slog.Logger
	plaid         Platypus
	lock          sync.Mutex
	cache         map[string]*keyCacheItem
	cleanupTicker *time.Ticker
	closer        chan chan error
}

func (m *memoryWebhookVerification) GetVerificationKey(
	ctx context.Context,
	keyId string,
) (keyfunc.Keyfunc, error) {
	if atomic.LoadUint32(&m.closed) > 0 {
		return nil, errors.New("webhook verification is closed")
	}

	span := crumbs.StartFnTrace(ctx)
	defer span.Finish()

	log := m.log.With("keyId", keyId)

	m.lock.Lock()
	defer m.lock.Unlock()

	item, ok := m.cache[keyId]
	if ok {
		if item.expiration.After(time.Now()) {
			log.Log(
				ctx,
				logging.LevelTrace,
				"jwk function already present in cache, returning",
			)
			return item.keyFunction, nil
		}

		log.Log(
			ctx,
			logging.LevelTrace,
			"jwk function present in cache, but is expired; the cached function will be removed and a new one will be retrieved",
		)
		delete(m.cache, keyId)
	}

	log.Log(ctx, logging.LevelTrace, "retrieving jwk from plaid")

	result, err := m.plaid.GetWebhookVerificationKey(span.Context(), keyId)
	if err != nil {
		return nil, err
	}

	var expiration time.Time
	if result.ExpiredAt != nil {
		expiration = time.Unix(int64(*result.ExpiredAt), 0)
	} else {
		// Making a huge assumption here, and this might end up causing problems
		// later on. Maybe we should also add a check here to make sure that items
		// that are close to expiration even here should not be cached?
		expiration = time.Unix(int64(result.CreatedAt), 0).Add(30 * time.Minute)
	}

	xBytes, err := base64.RawURLEncoding.DecodeString(result.X)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to decode x coordinate for webhook verification key",
		)
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(result.Y)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to decode y coordinate for webhook verification key",
		)
	}
	if len(xBytes) > 32 || len(yBytes) > 32 {
		return nil, errors.New(
			"webhook verification key coordinates are too long for P-256",
		)
	}
	// An uncompressed point is 0x04 followed by x and y, each left padded to 32
	// bytes.
	point := make([]byte, 65)
	point[0] = 4
	copy(point[33-len(xBytes):33], xBytes)
	copy(point[65-len(yBytes):], yBytes)
	pubKey, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), point)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse webhook verification key")
	}

	jwk, err := jwkset.NewJWKFromKey(pubKey, jwkset.JWKOptions{
		Metadata: jwkset.JWKMetadataOptions{
			KID: result.Kid,
		},
	})
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to create JWK from webhook verification key",
		)
	}

	storage := jwkset.NewMemoryStorage()
	if err = storage.KeyWrite(ctx, jwk); err != nil {
		return nil, errors.Wrap(err, "failed to write JWK to storage")
	}

	jwksFunc, err := keyfunc.New(keyfunc.Options{
		Ctx:     ctx,
		Storage: storage,
	})
	if err != nil {
		return nil, errors.Wrap(err, "failed to create key function")
	}

	m.cache[keyId] = &keyCacheItem{
		expiration:  expiration,
		keyFunction: jwksFunc,
	}

	return jwksFunc, nil
}

func (m *memoryWebhookVerification) cacheWorker() {
	for {
		select {
		case <-m.cleanupTicker.C:
			m.cleanup()
		case promise := <-m.closer:
			m.log.DebugContext(
				context.Background(),
				"closing jwk cache, stopping background worker",
			)
			promise <- nil
			return
		}
	}
}

func (m *memoryWebhookVerification) cleanup() {
	m.lock.Lock()
	defer m.lock.Unlock()

	if len(m.cache) == 0 {
		m.log.Log(
			context.Background(),
			logging.LevelTrace,
			"no items in Plaid jwk cache, nothing to cleanup",
		)
		return
	}

	m.log.Log(
		context.Background(),
		logging.LevelTrace,
		"cleaning up Plaid jwk cache",
	)

	itemsToRemove := make([]string, 0, len(m.cache))
	for key, item := range m.cache {
		// If the item expiration is not in the future, then we need to add it to our list to be removed.
		if !item.expiration.After(time.Now()) {
			itemsToRemove = append(itemsToRemove, key)
		}
	}

	if len(itemsToRemove) == 0 {
		m.log.Log(
			context.Background(),
			logging.LevelTrace,
			"no items have expired in cache",
		)
		return
	}

	m.log.Log(
		context.Background(),
		logging.LevelTrace,
		fmt.Sprintf(
			"found %d expired item(s); cleaning them up",
			len(itemsToRemove),
		),
	)

	for _, key := range itemsToRemove {
		delete(m.cache, key)
	}
}

func (m *memoryWebhookVerification) Close() error {
	if ok := atomic.CompareAndSwapUint32(&m.closed, 0, 1); !ok {
		return errors.New("webhook verification is already closed")
	}

	promise := make(chan error)
	m.closer <- promise

	return <-promise
}
