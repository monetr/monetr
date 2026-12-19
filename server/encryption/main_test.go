package encryption

import (
	"encoding/base64"
	"encoding/json"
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
