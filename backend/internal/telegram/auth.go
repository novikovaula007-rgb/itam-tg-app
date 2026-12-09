package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrInitData = errors.New("invalid or expired Telegram initData")

func UserID(initData, token string, now time.Time) (int64, error) {
	values, err := url.ParseQuery(initData)
	if err != nil || token == "" {
		return 0, ErrInitData
	}
	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return 0, ErrInitData
	}

	lines := make([]string, 0, len(values))
	for key, entries := range values {
		if len(entries) != 1 || strings.ContainsAny(key, "=\r\n") || strings.ContainsAny(entries[0], "\r\n") {
			return 0, ErrInitData
		}
		if key != "hash" {
			lines = append(lines, key+"="+entries[0])
		}
	}
	sort.Strings(lines)
	mac := hmac.New(sha256.New, digest([]byte("WebAppData"), token))
	mac.Write([]byte(strings.Join(lines, "\n")))
	if !hmac.Equal(hash, mac.Sum(nil)) {
		return 0, ErrInitData
	}
	issued, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return 0, ErrInitData
	}
	age := now.Sub(time.Unix(issued, 0))
	if age < -time.Minute || age > time.Hour {
		return 0, ErrInitData
	}

	var user struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil || user.ID <= 0 {
		return 0, ErrInitData
	}
	return user.ID, nil
}

func digest(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}
