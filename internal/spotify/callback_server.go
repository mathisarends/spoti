package spotify

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
)

type callbackServer struct {
	srv    *http.Server
	addr   string
	state  string
	codeCh chan<- string
	errCh  chan<- error
}

func newCallbackServer(redirect *url.URL, state string, codeCh chan<- string, errCh chan<- error) *callbackServer {
	cs := &callbackServer{addr: redirect.Host, state: state, codeCh: codeCh, errCh: errCh}

	path := redirect.Path
	if path == "" {
		path = "/"
	}
	cs.srv = &http.Server{Addr: cs.addr, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		cs.handle(w, r)
	})}
	return cs
}

func (cs *callbackServer) handle(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	if errParam := q.Get("error"); errParam != "" {
		_, _ = fmt.Fprintf(w, "Authorization failed: %s. You can close this tab.", errParam)
		cs.errCh <- fmt.Errorf("spotify authorization failed: %s", errParam)
		return
	}
	if q.Get("state") != cs.state {
		http.Error(w, "state mismatch", http.StatusBadRequest)
		cs.errCh <- fmt.Errorf("oauth state mismatch")
		return
	}

	_, _ = fmt.Fprint(w, "Authorization complete. You can close this tab and return to the terminal.")
	cs.codeCh <- q.Get("code")
}

func (cs *callbackServer) Start() error {
	ln, err := net.Listen("tcp", cs.addr)
	if err != nil {
		return fmt.Errorf("could not start OAuth callback server on %s: %w", cs.addr, err)
	}
	go func() { _ = cs.srv.Serve(ln) }()
	return nil
}

func (cs *callbackServer) Shutdown(ctx context.Context) {
	_ = cs.srv.Shutdown(ctx)
}
