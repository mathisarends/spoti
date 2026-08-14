package spotify

import (
	"context"
	"net"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestCallbackServerHandleSuccess(t *testing.T) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	redirect, _ := url.Parse("http://127.0.0.1:0/callback")
	cs := newCallbackServer(redirect, "expected-state", codeCh, errCh)

	req := httptest.NewRequest("GET", "/callback?code=abc123&state=expected-state", nil)
	rec := httptest.NewRecorder()
	cs.handle(rec, req)

	select {
	case code := <-codeCh:
		if code != "abc123" {
			t.Errorf("code = %q, want %q", code, "abc123")
		}
	default:
		t.Fatal("expected a code to be sent on codeCh")
	}
	if rec.Code != 200 {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestCallbackServerHandleStateMismatch(t *testing.T) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	redirect, _ := url.Parse("http://127.0.0.1:0/callback")
	cs := newCallbackServer(redirect, "expected-state", codeCh, errCh)

	req := httptest.NewRequest("GET", "/callback?code=abc123&state=wrong-state", nil)
	rec := httptest.NewRecorder()
	cs.handle(rec, req)

	select {
	case err := <-errCh:
		if err == nil {
			t.Error("expected non-nil error on errCh")
		}
	default:
		t.Fatal("expected an error to be sent on errCh")
	}
	if rec.Code != 400 {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestCallbackServerHandleAuthorizationError(t *testing.T) {
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	redirect, _ := url.Parse("http://127.0.0.1:0/callback")
	cs := newCallbackServer(redirect, "expected-state", codeCh, errCh)

	req := httptest.NewRequest("GET", "/callback?error=access_denied", nil)
	rec := httptest.NewRecorder()
	cs.handle(rec, req)

	select {
	case err := <-errCh:
		if err == nil {
			t.Error("expected non-nil error on errCh")
		}
	default:
		t.Fatal("expected an error to be sent on errCh")
	}
}

func TestNewCallbackServerDefaultsRootPath(t *testing.T) {
	redirect, _ := url.Parse("http://127.0.0.1:0")
	cs := newCallbackServer(redirect, "state", make(chan string, 1), make(chan error, 1))
	if cs.srv == nil {
		t.Fatal("expected server to be initialized")
	}
}

func TestCallbackServerStartAndShutdown(t *testing.T) {
	redirect, _ := url.Parse("http://127.0.0.1:0/callback")
	cs := newCallbackServer(redirect, "state", make(chan string, 1), make(chan error, 1))

	if err := cs.Start(); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	cs.Shutdown(context.Background())
}

func TestCallbackServerStartAddressInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen() error = %v", err)
	}
	defer func() { _ = ln.Close() }()

	redirect, _ := url.Parse("http://" + ln.Addr().String() + "/callback")
	cs := newCallbackServer(redirect, "state", make(chan string, 1), make(chan error, 1))
	if err := cs.Start(); err == nil {
		t.Error("Start() on an in-use address error = nil, want error")
	}
}
