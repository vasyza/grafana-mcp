package client_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vasyza/grafana-mcp/internal/client"
)

func TestNew_MissingBaseURL(t *testing.T) {
	_, err := client.New("", "token", "")
	if err == nil {
		t.Fatal("expected error for missing base URL")
	}
}

func TestNew_MissingAuth(t *testing.T) {
	_, err := client.New("http://localhost", "", "")
	if err == nil {
		t.Fatal("expected error for missing auth")
	}
}

func TestGrafanaClient_Do_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer testtoken" {
			t.Errorf("expected Authorization header 'Bearer testtoken', got %q", got)
		}
		if got := r.URL.Path; got != "/api/test" {
			t.Errorf("expected path '/api/test', got %q", got)
		}
		fmt.Fprintln(w, `{"ok":true}`)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "testtoken", "")
	if err != nil {
		t.Fatal(err)
	}

	body, err := c.Do(context.Background(), http.MethodGet, "/api/test", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) == 0 {
		t.Fatal("expected non-empty body")
	}
}

func TestGrafanaClient_Do_CookieAuth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != "session=abc123" {
			t.Errorf("expected Cookie header 'session=abc123', got %q", got)
		}
		fmt.Fprintln(w, `{}`)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "", "session=abc123")
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Do(context.Background(), http.MethodGet, "/api/test", nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestGrafanaClient_Do_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w, `{"message":"not found"}`)
	}))
	defer srv.Close()

	c, err := client.New(srv.URL, "token", "")
	if err != nil {
		t.Fatal(err)
	}

	_, err = c.Do(context.Background(), http.MethodGet, "/api/missing", nil)
	if err == nil {
		t.Fatal("expected error for HTTP 404")
	}
}
