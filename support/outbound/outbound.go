// Package outbound builds the HTTP client for calls to third parties such as AWS and webhook receivers.
package outbound

import (
	"crypto/tls"
	"net/http"
	"time"
)

// Client offers ML-KEM first. Third parties that don't support it yet get classical key exchange, which the encryption rules allow for them only.
func Client() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			ForceAttemptHTTP2: true,
			TLSClientConfig: &tls.Config{
				MinVersion:       tls.VersionTLS12,
				CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
			},
		},
	}
}
