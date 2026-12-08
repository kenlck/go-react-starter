package httpapp

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	assets := fstest.MapFS{"index.html": {Data: []byte("<html>Projects</html>")}, "assets/app.js": {Data: []byte("console.log(1)")}}
	router, _ := New(func(context.Context) ([]Project, error) { return []Project{}, nil }, assets)
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/", 200, "<html>"}, {"/projects", 200, "<html>"}, {"/api/projects", 200, `"projects":[]`},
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

func TestDatabaseError(t *testing.T) {
	router, _ := New(func(context.Context) ([]Project, error) { return nil, errors.New("internal database details") }, nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, httptest.NewRequest("GET", "/api/projects", nil))
	if rr.Code != 500 || strings.Contains(rr.Body.String(), "internal database details") {
		t.Errorf("got %d %s", rr.Code, rr.Body.String())
	}
}
