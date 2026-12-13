package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var ErrInitData = errors.New("invalid or expired Telegram initData")
var validUsername = regexp.MustCompile(`^[A-Za-z0-9_]{1,32}$`)

type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
	PhotoURL  string `json:"photo_url"`
}

func (u User) DisplayName() string {
	return strings.Join(strings.Fields(u.FirstName+" "+u.LastName), " ")
}

func Authenticate(initData, token string, now time.Time) (User, error) {
	values, err := url.ParseQuery(initData)
	if err != nil || token == "" {
		return User{}, ErrInitData
	}
	hash, err := hex.DecodeString(values.Get("hash"))
	if err != nil || len(hash) != sha256.Size {
		return User{}, ErrInitData
	}

	lines := make([]string, 0, len(values))
	for key, entries := range values {
		if len(entries) != 1 || strings.ContainsAny(key, "=\r\n") || strings.ContainsAny(entries[0], "\r\n") {
			return User{}, ErrInitData
		}
		if key != "hash" {
			lines = append(lines, key+"="+entries[0])
		}
	}
	sort.Strings(lines)
	mac := hmac.New(sha256.New, digest([]byte("WebAppData"), token))
	mac.Write([]byte(strings.Join(lines, "\n")))
	if !hmac.Equal(hash, mac.Sum(nil)) {
		return User{}, ErrInitData
	}
	issued, err := strconv.ParseInt(values.Get("auth_date"), 10, 64)
	if err != nil {
		return User{}, ErrInitData
	}
	age := now.Sub(time.Unix(issued, 0))
	if age < -time.Minute || age > time.Hour {
		return User{}, ErrInitData
	}

	var user User
	if err := json.Unmarshal([]byte(values.Get("user")), &user); err != nil || user.ID <= 0 {
		return User{}, ErrInitData
	}
	if !validUsername.MatchString(user.Username) {
		user.Username = ""
	}
	photo, err := url.Parse(user.PhotoURL)
	if err != nil || len(user.PhotoURL) > 2048 || photo.Scheme != "https" || photo.Hostname() == "" || photo.User != nil {
		user.PhotoURL = ""
	}
	return user, nil
}

func digest(key []byte, message string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(message))
	return mac.Sum(nil)
}
