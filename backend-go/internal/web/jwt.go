package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

type Tokens struct {
	key []byte
	now func() time.Time
}

func NewTokens(secret string, now func() time.Time) (*Tokens, error) {
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		key, err = base64.RawStdEncoding.DecodeString(secret)
	}
	if err != nil {
		return nil, errors.New("JWT_SECRET is not base64")
	}
	if len(key) < 32 {
		return nil, errors.New("JWT_SECRET must decode to at least 32 bytes")
	}
	result := &Tokens{key: key, now: now}
	return result, nil
}

type claims struct {
	Sub         string          `json:"sub"`
	Exp         *float64        `json:"exp,omitempty"`
	Nbf         *float64        `json:"nbf,omitempty"`
	Iat         *float64        `json:"iat,omitempty"`
	Authorities json.RawMessage `json:"authorities,omitempty"`
}

type Principal struct {
	UserID int64
	Roles  []string
}

func (p Principal) HasRole(roles ...string) bool {
	for _, have := range p.Roles {
		for _, want := range roles {
			if have == want {
				return true
			}
		}
	}
	return false
}

func (t *Tokens) Issue(userID int64, role string, lifetime time.Duration) (string, error) {
	now := t.now().Unix()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"typ":"JWT","alg":"HS256"}`))
	payload, err := json.Marshal(map[string]any{
		"sub":         strconv.FormatInt(userID, 10),
		"iat":         now,
		"exp":         now + int64(lifetime/time.Second),
		"authorities": []string{role},
	})
	if err != nil {
		return "", err
	}
	signingInput := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	result := signingInput + "." + t.sign(signingInput)
	return result, nil
}

func (t *Tokens) sign(input string) string {
	mac := hmac.New(sha256.New, t.key)
	mac.Write([]byte(input))
	result := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return result
}

var errInvalidToken = errors.New("invalid token")

const clockSkew = 60

func (t *Tokens) Verify(token string) (Principal, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Principal{}, errInvalidToken
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Principal{}, errInvalidToken
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(headerBytes, &header) != nil || header.Alg != "HS256" {
		return Principal{}, errInvalidToken
	}
	expected := t.sign(parts[0] + "." + parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Principal{}, errInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Principal{}, errInvalidToken
	}
	var c claims
	if json.Unmarshal(payload, &c) != nil {
		return Principal{}, errInvalidToken
	}
	now := float64(t.now().Unix())
	if c.Exp != nil && now-clockSkew >= *c.Exp {
		return Principal{}, errInvalidToken
	}
	if c.Nbf != nil && now+clockSkew < *c.Nbf {
		return Principal{}, errInvalidToken
	}
	userID, err := strconv.ParseInt(c.Sub, 10, 64)
	if err != nil {
		return Principal{}, errInvalidToken
	}
	roles := authorities(c.Authorities)
	result := Principal{UserID: userID, Roles: roles}
	return result, nil
}

func authorities(raw json.RawMessage) []string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		result := strings.Fields(text)
		return result
	}
	return nil
}
