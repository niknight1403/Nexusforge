package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

type observedListener struct {
	net.Listener
	closed chan struct{}
}

func (l *observedListener) Close() error {
	err := l.Listener.Close()
	if err == nil {
		close(l.closed)
	}
	return err
}

func TestGracefulServerShutdown(t *testing.T) {
	for _, tc := range []struct {
		name   string
		grace  time.Duration
		finish bool
	}{
		{"drains accepted request", 3 * time.Second, true},
		{"forcibly closes when grace expires", 100 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inner, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			listener := &observedListener{Listener: inner, closed: make(chan struct{})}
			t.Cleanup(func() { _ = listener.Close() })
			started := make(chan struct{})
			release := make(chan struct{})
			srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				close(started)
				select {
				case <-release:
					w.WriteHeader(http.StatusOK)
				case <-r.Context().Done():
				}
			})}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() { done <- serveUntilCanceled(ctx, srv, listener, tc.grace) }()
			wait, cancelWait := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancelWait()
			req, err := http.NewRequestWithContext(wait, http.MethodGet, "http://"+listener.Addr().String()+"/", nil)
			if err != nil {
				t.Fatal(err)
			}
			client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
			defer client.CloseIdleConnections()
			type reply struct {
				status int
				err    error
			}
			result := make(chan reply, 1)
			go func() {
				res, err := client.Do(req)
				if err != nil {
					result <- reply{err: err}
					return
				}
				res.Body.Close()
				result <- reply{status: res.StatusCode}
			}()
			select {
			case <-started:
			case <-wait.Done():
				t.Fatal("request did not start")
			}
			cancel()
			select {
			case <-listener.closed:
			case <-wait.Done():
				t.Fatal("listener did not close")
			}
			if tc.finish {
				select {
				case err := <-done:
					t.Fatalf("returned before draining: %v", err)
				default:
				}
				close(release)
			}
			select {
			case got := <-result:
				if tc.finish && (got.err != nil || got.status != http.StatusOK) {
					t.Fatalf("request did not finish: %+v", got)
				}
				if !tc.finish && got.err == nil {
					t.Fatal("timed-out request was not disconnected")
				}
			case <-wait.Done():
				t.Fatal("request did not finish within test deadline")
			}
			select {
			case err := <-done:
				if tc.finish && err != nil {
					t.Fatal(err)
				}
				if !tc.finish && !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("incorrect shutdown error: %v", err)
				}
			case <-wait.Done():
				t.Fatal("server did not stop")
			}
		})
	}
}
