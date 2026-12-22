package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

// MediaToken derives the token that <img>, <video> and <audio> elements put in
// a media URL. It opens GET /v1/media/{id} and nothing else, so a URL that
// leaks (a log, a copied link) never exposes the rest of the API. The app
// computes the same value from the API token.
func MediaToken(apiToken string) string {
	mac := hmac.New(sha256.New, []byte(apiToken))
	mac.Write([]byte("atrium-media-v1"))
	return hex.EncodeToString(mac.Sum(nil))
}

func tokensEqual(got, want string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}
