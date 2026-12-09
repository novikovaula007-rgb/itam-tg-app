package checkin

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

const MaxTTL = 30 * time.Minute
const DemoSecret = "local-demo-secret-change-before-deploying"

func Issue(secret, id string, expires time.Time) string {
	payload := "ck_" + id + "_" + strconv.FormatInt(expires.Unix(), 10)
	return payload + "_" + base64.RawURLEncoding.EncodeToString(signature(secret, payload))
}

func Validate(secret, token, id string, now time.Time) error {
	parts := strings.SplitN(token, "_", 4)
	if len(parts) != 4 || parts[0] != "ck" || parts[1] != id || !activity.ValidID(id) {
		return errors.New("invalid check-in code")
	}
	expires, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return errors.New("invalid expiration")
	}
	expiry := time.Unix(expires, 0)
	if !now.Before(expiry) || expiry.After(now.Add(MaxTTL)) {
		return errors.New("check-in code expired or outside expected lifetime")
	}
	value, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil || !hmac.Equal(value, signature(secret, strings.Join(parts[:3], "_"))) {
		return errors.New("invalid signature")
	}
	return nil
}

func signature(secret, payload string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return mac.Sum(nil)[:16]
}
