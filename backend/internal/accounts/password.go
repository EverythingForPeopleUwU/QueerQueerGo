// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (c) 2026 Arina, for original material owned by Arina.
// Made by Arina with love <3
// Section 7(b) attribution terms: see ADDITIONAL_TERMS.md.

package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

//go:embed blocklist/common-long-passwords.sha256
var commonLongPasswords string

var (
	ErrUsername      = errors.New("invalid private username")
	ErrPassword      = errors.New("password does not meet requirements")
	ErrUsernameTaken = errors.New("private username unavailable")
	ErrRecentSignIn  = errors.New("recent sign-in required")
	usernamePattern  = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{2,31}$")
	passwordWorkers  = make(chan struct{}, 4)
	commonPasswords  = [...]string{
		"passwordpassword", "password12345678", "password123456789",
		"123456789012345", "1234567890123456", "12345678901234567890",
		"qwertyuiopasdfgh", "qwertyuiopasdfghjkl", "letmeinletmeinletmein",
		"correcthorsebatterystaple", "correct-horse-battery-staple", "queerqueergopassword",
	}
)

func canonicalUsername(username string) (string, error) {
	if !usernamePattern.MatchString(username) {
		return "", ErrUsername
	}
	return strings.ToLower(username), nil
}

func validPassword(username, password string) bool {
	return validPasswordAtLeast(username, password, 12)
}

func validPasswordAtLeast(username, password string, minLength int) bool {
	if !validPasswordInput(password) || utf8.RuneCountInString(password) < minLength {
		return false
	}
	folded := strings.ToLower(strings.TrimSpace(password))
	if folded == "" || folded == username || strings.Trim(folded, string([]rune(folded)[0])) == "" {
		return false
	}
	for _, common := range commonPasswords {
		if folded == common {
			return false
		}
	}
	digest := sha256.Sum256([]byte(folded))
	return !strings.Contains(commonLongPasswords, "\n"+hex.EncodeToString(digest[:])+"\n")
}

func validPasswordInput(password string) bool {
	return password != "" && len(password) <= 512 && utf8.ValidString(password) && utf8.RuneCountInString(password) <= 128
}

func passwordDigest(ctx context.Context, password string, salt []byte) ([]byte, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case passwordWorkers <- struct{}{}:
		defer func() { <-passwordWorkers }()
	default:
		return nil, ErrRateLimit
	}
	return argon2.IDKey([]byte(password), salt, 2, 19*1024, 1, 32), nil
}

func makePassword(ctx context.Context, password string) ([]byte, []byte, error) {
	var salt [16]byte
	rand.Read(salt[:])
	hash, err := passwordDigest(ctx, password, salt[:])
	return salt[:], hash, err
}

func matchesPassword(ctx context.Context, password string, salt, expected []byte) (bool, error) {
	if len(salt) == 0 {
		salt = make([]byte, 16)
	}
	if !validPasswordInput(password) {
		password = ""
	}
	digest, err := passwordDigest(ctx, password, salt)
	return subtle.ConstantTimeCompare(digest, expected) == 1, err
}
