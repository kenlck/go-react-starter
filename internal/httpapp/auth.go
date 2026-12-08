package httpapp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const cookieName = "starter_session"
const sessionLifetime = 8 * time.Hour

var sessionSecurity = []map[string][]string{{"session": {}}}

func loopback(host string) bool { return host == "localhost" || net.ParseIP(host).IsLoopback() }

func ValidateOrigin(origin, addr string) error {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || origin != u.Scheme+"://"+u.Host {
		return errors.New("set APP_ORIGIN to the exact browser origin (scheme and host including any port)")
	}
	if u.Scheme == "https" {
		return nil
	}
	host, _, err := net.SplitHostPort(addr)
	if u.Scheme == "http" && err == nil && loopback(u.Hostname()) && loopback(host) {
		return nil
	}
	return errors.New("HTTP requires a loopback APP_ORIGIN and LISTEN_ADDR; otherwise configure HTTPS")
}

type sessionInput struct {
	Cookie string `cookie:"starter_session" hidden:"true"`
}
type Session struct {
	TokenDigest []byte
	AccountID   int64
	ExpiresAt   time.Time
}

type Principal struct {
	Username string `json:"username"`
	Role     string `json:"role" enum:"member,admin"`
}
type sessionResponse struct{ Body Principal }
type cookieResponse struct {
	SetCookie string `header:"Set-Cookie"`
}
type loginInput struct {
	Body struct {
		Username string `json:"username" maxLength:"64" minLength:"1"`
		Password string `json:"password" maxLength:"72" minLength:"1" writeOnly:"true"`
	}
}

func digest(token string) ([]byte, bool) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 32 {
		return nil, false
	}
	sum := sha256.Sum256(raw)
	return sum[:], true
}

func currentUser(ctx context.Context, db *gorm.DB, token string) (*Principal, error) {
	hash, ok := digest(token)
	if !ok {
		return nil, huma.Error401Unauthorized("Sign in required")
	}
	var user Principal
	result := db.WithContext(ctx).Raw("SELECT a.username,a.role FROM sessions s JOIN accounts a ON a.id=s.account_id WHERE s.token_digest=? AND s.expires_at>CURRENT_TIMESTAMP", hash).Scan(&user)
	if result.Error != nil {
		return nil, huma.Error500InternalServerError("Session lookup failed")
	}
	if result.RowsAffected == 0 {
		return nil, huma.Error401Unauthorized("Sign in required")
	}
	return &user, nil
}

func registerAuth(api huma.API, db *gorm.DB, origin string) {
	cookie := func(token string, expires time.Time, age int) string {
		return (&http.Cookie{Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(origin, "https://"), SameSite: http.SameSiteLaxMode, Expires: expires, MaxAge: age}).String()
	}
	huma.Register(api, huma.Operation{OperationID: "login", Method: "POST", Path: "/api/login", Summary: "Create a session", DefaultStatus: 204, Errors: []int{401, 403, 500}}, func(ctx context.Context, in *loginInput) (*cookieResponse, error) {
		var account struct {
			ID           int64
			PasswordHash string
		}
		result := db.WithContext(ctx).Raw("SELECT id,password_hash FROM accounts WHERE username=?", in.Body.Username).Scan(&account)
		if result.Error != nil {
			return nil, huma.Error500InternalServerError("Account lookup failed")
		}
		if result.RowsAffected == 0 {
			// Perform the same bcrypt work when the name is unknown.
			account.PasswordHash = "$2a$12$Uc2U7Yp5WtmTIxucjSeIbucfBn8FN6McPzLa9AAZjEAVgoGnC2ouu"
		}
		err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(in.Body.Password))
		if err != nil || result.RowsAffected == 0 || len(in.Body.Password) > 72 {
			return nil, huma.Error401Unauthorized("Invalid username or password")
		}
		var raw [32]byte
		rand.Read(raw[:])
		token := base64.RawURLEncoding.EncodeToString(raw[:])
		hash := sha256.Sum256(raw[:])
		expires := time.Now().Add(sessionLifetime).UTC()
		if err := db.WithContext(ctx).Create(&Session{TokenDigest: hash[:], AccountID: account.ID, ExpiresAt: expires}).Error; err != nil {
			return nil, huma.Error500InternalServerError("Could not create session")
		}
		return &cookieResponse{SetCookie: cookie(token, expires, int(sessionLifetime.Seconds()))}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "getSession", Method: "GET", Path: "/api/session", Summary: "Read current account", Security: sessionSecurity, Errors: []int{401, 500}}, func(ctx context.Context, in *sessionInput) (*sessionResponse, error) {
		user, err := currentUser(ctx, db, in.Cookie)
		if err != nil {
			return nil, err
		}
		return &sessionResponse{Body: *user}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "logout", Method: "POST", Path: "/api/logout", Summary: "Revoke current session", Security: sessionSecurity, DefaultStatus: 204, Errors: []int{401, 403, 500}}, func(ctx context.Context, in *sessionInput) (*cookieResponse, error) {
		hash, ok := digest(in.Cookie)
		if !ok {
			return nil, huma.Error401Unauthorized("Sign in required")
		}
		result := db.WithContext(ctx).Exec("DELETE FROM sessions WHERE token_digest=? AND expires_at>CURRENT_TIMESTAMP", hash)
		if result.Error != nil {
			return nil, huma.Error500InternalServerError("Could not revoke session")
		}
		if result.RowsAffected == 0 {
			return nil, huma.Error401Unauthorized("Sign in required")
		}
		return &cookieResponse{SetCookie: cookie("", time.Unix(1, 0), -1)}, nil
	})
}
