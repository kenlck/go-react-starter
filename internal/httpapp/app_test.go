package httpapp

import (
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	assets := fstest.MapFS{"index.html": {Data: []byte("<html>Projects</html>")}, "assets/app.js": {Data: []byte("console.log(1)")}}
	router, _ := New(nil, assets, "")
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/", 200, "<html>"}, {"/projects", 200, "<html>"}, {"/api/projects", 401, "Sign in"},
		{"/api/missing", 404, "API route not found"}, {"/assets/app.js", 200, "console.log"},
		{"/assets/missing.js", 404, ""}, {"/favicon.ico", 404, ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, httptest.NewRequest("GET", tc.path, nil))
			if rr.Code != tc.status || !strings.Contains(rr.Body.String(), tc.body) || (tc.status == 404 && strings.Contains(rr.Body.String(), "<html>")) {
				t.Errorf("got %d %q", rr.Code, rr.Body.String())
			}
		})
	}
}

func TestLoginValidationHidesPassword(t *testing.T) {
	const origin = "http://127.0.0.1:3000"
	router, _ := New(nil, nil, origin)
	for _, body := range []string{`{"password":"credential-sentinel"}`, `{"password":"credential-sentinel",`} {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/login", strings.NewReader(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rr, req)
		if rr.Code < 400 || strings.Contains(rr.Body.String(), "credential-sentinel") {
			t.Errorf("got %d %s", rr.Code, rr.Body.String())
		}
	}
}

func TestOriginConfiguration(t *testing.T) {
	for _, tc := range []struct {
		origin, addr string
		valid        bool
	}{
		{"http://127.0.0.1:5173", "127.0.0.1:3000", true},
		{"http://localhost:5173", "[::1]:3000", true},
		{"https://app.example", "0.0.0.0:3000", true},
		{"http://app.example", "127.0.0.1:3000", false},
		{"http://localhost:5173", "0.0.0.0:3000", false},
		{"http://localhost:5173", ":3000", false},
		{"https://host.example/path", "127.0.0.1:3000", false},
		{"https://user@host.example", "127.0.0.1:3000", false},
		{"", "127.0.0.1:3000", false},
	} {
		if valid := ValidateOrigin(tc.origin, tc.addr) == nil; valid != tc.valid {
			t.Errorf("ValidateOrigin(%q,%q) valid=%v", tc.origin, tc.addr, valid)
		}
	}
}
