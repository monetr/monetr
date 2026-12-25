package models_test

import (
	"context"
	"crypto/rand"
	"testing"

	. "github.com/monetr/monetr/server/models"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/chacha20poly1305"
)

var _ DataKeyWrapper = &TestDataKeyWrapper{}

// TestDataKeyWrapper wraps data keys with a single in memory KEK so encrypted
// values can be tested without a database or keyring.
type TestDataKeyWrapper struct {
	KeyEncryptionKeyId ID[KeyEncryptionKey]
	kek                []byte
}

func NewTestDataKeyWrapper(t *testing.T) *TestDataKeyWrapper {
	kek := make([]byte, chacha20poly1305.KeySize)
	_, err := rand.Read(kek)
	require.NoError(t, err, "must be able to generate a KEK")

	return &TestDataKeyWrapper{
		KeyEncryptionKeyId: NewID[KeyEncryptionKey](),
		kek:                kek,
	}
}

func (w *TestDataKeyWrapper) WrapDataKey(
	_ context.Context,
	_ []byte,
	dek []byte,
) (ID[KeyEncryptionKey], []byte, error) {
	aead, err := chacha20poly1305.NewX(w.kek)
	if err != nil {
		return "", nil, err
	}

	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	rand.Read(nonce)
	return w.KeyEncryptionKeyId, aead.Seal(nonce, nonce, dek, nil), nil
}

func (w *TestDataKeyWrapper) UnwrapDataKey(
	_ context.Context,
	_ ID[KeyEncryptionKey],
	_ []byte,
	wrapped []byte,
) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(w.kek)
	if err != nil {
		return nil, err
	}

	nonce := wrapped[:chacha20poly1305.NonceSizeX]
	return aead.Open(nil, nonce, wrapped[chacha20poly1305.NonceSizeX:], nil)
}
