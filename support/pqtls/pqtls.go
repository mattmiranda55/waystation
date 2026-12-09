// Package pqtls builds HTTP clients that only connect over TLS 1.3 with ML-KEM key exchange.
package pqtls

import (
	"crypto/tls"
	"net/http"
	"time"
)

func Client() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			ForceAttemptHTTP2: true,
			TLSClientConfig: &tls.Config{
				MinVersion:       tls.VersionTLS13,
				CurvePreferences: []tls.CurveID{tls.X25519MLKEM768},
			},
		},
	}
}
