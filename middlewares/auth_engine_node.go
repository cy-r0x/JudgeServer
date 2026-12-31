package middlewares

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/judgenot0/judge-backend/utils"
)

// verifyNodeSignature checks the engine's signature over a node registration.
// The engine signs "register_node\n<timestamp>\n<body>" with ENGINE_KEY. The
// first line keeps this signature from being used as a verdict token, and the
// other way round.
func verifyNodeSignature(body []byte, timestamp, signature, secret string) bool {
	if secret == "" {
		return false
	}

	sec, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(sec, 0)).Abs() > 5*time.Minute {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("register_node\n" + timestamp + "\n"))
	mac.Write(body)

	return hmac.Equal([]byte(hex.EncodeToString(mac.Sum(nil))), []byte(signature))
}

// AuthEngineNode lets a request through only if an engine signed it. The
// signature is in the headers, so the body stays the plain node JSON.
func (m *Middlewares) AuthEngineNode(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const maxBodySize = 10 * 1024
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodySize))
		if err != nil {
			utils.SendResponse(w, http.StatusBadRequest, "Invalid request body", nil)
			return
		}

		signature := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !verifyNodeSignature(body, r.Header.Get("X-Engine-Timestamp"), signature, m.config.EngineKey) {
			utils.SendResponse(w, http.StatusUnauthorized, "Invalid engine signature", nil)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}
