package security

import (
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"time"

	"aidanwoods.dev/go-paseto"
	"github.com/benbjohnson/clock"
	"github.com/monetr/monetr/server/build"
	"github.com/pkg/errors"
)

type Scope string

const (
	AuthenticatedScope Scope = "authenticated"
	MultiFactorScope   Scope = "multiFactor"
	ResetPasswordScope Scope = "resetPassword"
	VerifyEmailScope   Scope = "verifyEmail"
)

type Claims struct {
	// CreatedAt represents the timestamp the token was created, if this field is
	// provided by a caller it will be overwritten.
	CreatedAt    time.Time `json:"createdAt"`
	EmailAddress string    `json:"email,string"`
	UserId       string    `json:"userId,string"`
	AccountId    string    `json:"accountId,string"`
	LoginId      string    `json:"loginId,string"`
	Scope        Scope     `json:"scope,string"`
	// ReissueCount will be used to allow tokens to be reissued a certain number
	// of times to allow users to stay logged in for a longer period of time if
	// they are using the application frequently. Tokens will not be reissued if
	// they have expired.
	ReissueCount uint8 `json:"reissueCount,string"`
}

// RequireScope takes an array of allowed scopes. If the claim is any one of the
// specified scopes then this function will return nil. If the claim does not
// contain any of the specified scopes then this will return an error.
func (c Claims) RequireScope(scopes ...Scope) error {
	if c.Scope == "" {
		return errors.New("authentication is missing scope")
	}

	for i := range scopes {
		scope := scopes[i]
		// If the claims have one of the scopes then just return nil. The claims are
		// valid.
		if scope == c.Scope {
			return nil
		}
	}

	return errors.Errorf(
		"authentication does not have required scope; has: [%s] required: %v",
		c.Scope,
		scopes,
	)
}

func (c Claims) Valid() error {
	if c.CreatedAt.IsZero() {
		return errors.New("claims invalid: created at is zero")
	}

	if c.LoginId == "" {
		return errors.New("claims invalid: login Id is not defined")
	}

	if c.Scope == "" {
		return errors.New("claims invalid: scope is not defined")
	}

	if c.Scope == AuthenticatedScope {
		if c.AccountId == "" {
			return errors.New("claims invalid: account Id is not defined")
		}

		if c.UserId == "" {
			return errors.New("claims invalid: userId Id is not defined")
		}
	}

	return nil
}

type ClientTokens interface {
	Parse(token string) (*Claims, error)
	Create(lifetime time.Duration, claims Claims) (string, error)
}

const (
	tokenKeyInfo = "monetr-paseto-v4-local-v1"
)

// Tokens are encrypted with v4.local instead of signed with v4.public because
// ed25519 signatures can be forged by a quantum computer, a 256 bit symmetric
// key can't be. The symmetric key is derived from the ed25519 seed so self
// hosted instances don't need to configure anything new.
type pasetoClientTokens struct {
	log    *slog.Logger
	clock  clock.Clock
	issuer string
	key    paseto.V4SymmetricKey
}

func NewPasetoClientTokens(
	log *slog.Logger,
	clock clock.Clock,
	issuer string,
	private ed25519.PrivateKey,
) (ClientTokens, error) {
	// Derive from the seed and not the expanded private key. HKDF is one way so
	// this stays independent of the ed25519 key and of the proof of work secret
	// which is derived from the same seed.
	keyBytes, err := hkdf.Key(sha256.New, private.Seed(), nil, tokenKeyInfo, 32)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to derive token key from ed25519 seed",
		)
	}

	key, err := paseto.V4SymmetricKeyFromBytes(keyBytes)
	if err != nil {
		return nil, errors.Wrap(
			err,
			"failed to create symmetric key from derived token key",
		)
	}

	return &pasetoClientTokens{
		log:    log,
		clock:  clock,
		issuer: issuer,
		key:    key,
	}, nil
}

func (p *pasetoClientTokens) Parse(token string) (*Claims, error) {
	parser := paseto.NewParserWithoutExpiryCheck()
	parser.AddRule(paseto.IssuedBy(p.issuer))
	parser.AddRule(p.notExpired())
	parser.AddRule(paseto.ValidAt(p.clock.Now()))

	parsedToken, err := parser.ParseV4Local(p.key, token, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse token")
	}

	var claims Claims
	if err := parsedToken.Get("claims", &claims); err != nil {
		return nil, errors.Wrap(err, "failed to parse claims")
	}

	return &claims, nil
}

func (p *pasetoClientTokens) notExpired() paseto.Rule {
	return func(token paseto.Token) error {
		exp, err := token.GetExpiration()
		if err != nil {
			return err
		}

		if p.clock.Now().After(exp) {
			return errors.New("this token has expired")
		}

		return nil
	}
}

func (p *pasetoClientTokens) Create(
	lifetime time.Duration,
	claims Claims,
) (string, error) {
	token := paseto.NewToken()
	now := p.clock.Now()
	token.SetExpiration(now.Add(lifetime))
	token.SetIssuedAt(now)
	token.SetNotBefore(now)
	token.SetIssuer(p.issuer)
	c := claims
	c.CreatedAt = p.clock.Now()
	err := token.Set("claims", c)
	if err != nil {
		panic(err)
	}
	token.SetSubject(c.EmailAddress)
	token.SetFooter(
		[]byte(fmt.Sprintf("monetr %s - %s", build.Release, build.Revision)),
	)

	result := token.V4Encrypt(p.key, nil)
	return result, nil
}
