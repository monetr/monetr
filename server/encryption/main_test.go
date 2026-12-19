package encryption

import (
	"encoding/base64"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// GivenIHaveOpenBaoTransit will start a fake OpenBao API and return its URL. It
// only knows the token lookup and the transit encrypt and decrypt endpoints. It
// does not really encrypt anything, the ciphertext is just the plaintext and
// the associated data it was given. But decrypt will fail if the associated
// data is not the same as it was for encrypt, like the real thing does.
func GivenIHaveOpenBaoTransit(t *testing.T) string {
	type sealed struct {
		Plaintext      string `json:"plaintext"`
		AssociatedData string `json:"associated_data"`
	}

	mux := http.NewServeMux()
	// The token auth method looks up its own token when the client is created.
	mux.HandleFunc("/v1/auth/token/lookup-self", func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"ttl": 0,
			},
		})
	})
	mux.HandleFunc("/v1/transit/encrypt/{key}", func(w http.ResponseWriter, r *http.Request) {
		var request sealed
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		ciphertext, _ := json.Marshal(request)
		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"ciphertext": "vault:v1:" + base64.StdEncoding.EncodeToString(ciphertext),
			},
		})
	})
	mux.HandleFunc("/v1/transit/decrypt/{key}", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Ciphertext     string `json:"ciphertext"`
			AssociatedData string `json:"associated_data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var original sealed
		raw, err := base64.StdEncoding.DecodeString(
			strings.TrimPrefix(request.Ciphertext, "vault:v1:"),
		)
		if err == nil {
			err = json.Unmarshal(raw, &original)
		}
		if err != nil || original.AssociatedData != request.AssociatedData {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]any{
				"errors": []string{
					"cipher: message authentication failed",
				},
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"plaintext": original.Plaintext,
			},
		})
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server.URL
}

// GivenIHaveAWSKMS will start a fake AWS KMS API and return its URL. It only
// knows DescribeKey, Encrypt and Decrypt. Like the OpenBao one it does not
// really encrypt anything, the ciphertext is just the key, the plaintext and
// the encryption context it was given. But decrypt will fail if the key or the
// encryption context is not the same as it was for encrypt, like the real thing
// does. It also wants a session token for temporary access keys (the ones that
// start with ASIA), AWS rejects those without one.
func GivenIHaveAWSKMS(t *testing.T) string {
	// Otherwise the AWS SDK can pick up a profile or a config file from whatever
	// machine the tests are running on.
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_CONFIG_FILE", "/dev/null")
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/dev/null")

	type sealed struct {
		KeyId             string            `json:"KeyId"`
		Plaintext         []byte            `json:"Plaintext"`
		EncryptionContext map[string]string `json:"EncryptionContext"`
	}

	fail := func(w http.ResponseWriter, kind string) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]any{
			"__type": kind,
		})
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")

		temporary := strings.Contains(r.Header.Get("Authorization"), "Credential=ASIA")
		if temporary && r.Header.Get("X-Amz-Security-Token") == "" {
			fail(w, "UnrecognizedClientException")
			return
		}

		var request struct {
			sealed
			CiphertextBlob []byte `json:"CiphertextBlob"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			fail(w, "SerializationException")
			return
		}

		// Every KMS operation is a POST to the same path, the header says which
		// one it is.
		switch r.Header.Get("X-Amz-Target") {
		case "TrentService.DescribeKey":
			// An alias resolves to the key it points to.
			id := strings.TrimPrefix(request.KeyId, "alias/")
			json.NewEncoder(w).Encode(map[string]any{
				"KeyMetadata": map[string]any{
					"KeyId": id,
					"Arn":   "arn:aws:kms:us-east-1:123456789012:key/" + id,
				},
			})
		case "TrentService.Encrypt":
			ciphertext, _ := json.Marshal(request.sealed)
			json.NewEncoder(w).Encode(map[string]any{
				"KeyId":          request.KeyId,
				"CiphertextBlob": ciphertext,
			})
		case "TrentService.Decrypt":
			var original sealed
			err := json.Unmarshal(request.CiphertextBlob, &original)
			if err != nil ||
				original.KeyId != request.KeyId ||
				!maps.Equal(original.EncryptionContext, request.EncryptionContext) {
				fail(w, "InvalidCiphertextException")
				return
			}

			json.NewEncoder(w).Encode(map[string]any{
				"KeyId":     original.KeyId,
				"Plaintext": original.Plaintext,
			})
		default:
			fail(w, "UnknownOperationException")
		}
	}))
	t.Cleanup(server.Close)

	return server.URL
}
