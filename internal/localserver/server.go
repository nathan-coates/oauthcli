package localserver

import (
	"context"
	"embed"
	"errors"
	"html/template"
	"net/http"
	"sync"
	"time"
)

//go:embed success.html
var successHtml []byte

//go:embed error.gohtml
var errorHtml embed.FS

type authErrorData struct {
	Message string
}

type redirectState int

const (
	mismatchState redirectState = iota
	noCodeReturned
	success
)

const timeout = 300 * time.Second
const shutdownTimeout = 3 * time.Second

type LocalServer struct {
	srv           *http.Server
	providedState string
	responseCode  string
	err           error
	shutdownOnce  sync.Once
	errorChan     chan error
}

func successfulAuthResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html")
	_, _ = w.Write(successHtml)
}

func errorAuthResponse(err string, w http.ResponseWriter) {
	tmpl, _ := template.ParseFS(errorHtml, "error.gohtml")
	w.Header().Set("Content-Type", "text/html")
	_ = tmpl.Execute(w, authErrorData{Message: err})
}

func NewLocalServer() *LocalServer {
	ls := &LocalServer{}

	mux := http.NewServeMux()
	srv := &http.Server{Addr: ":8080", Handler: mux}
	mux.HandleFunc("/", ls.singleHandler())

	ls.srv = srv
	return ls
}

func (s *LocalServer) singleHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.shutdownOnce.Do(func() {
			values := r.URL.Query()

			errState := success

			state := values.Get("state")
			if state != s.providedState {
				errState = mismatchState
			}

			code := values.Get("code")
			if code == "" {
				errState = noCodeReturned
			}

			switch errState {
			case mismatchState:
				errorAuthResponse("State mismatch", w)
				s.err = errors.New("state mismatch")
			case noCodeReturned:
				errorAuthResponse("No code returned", w)
				s.err = errors.New("no code returned")
			default:
				successfulAuthResponse(w)
				s.responseCode = code
				s.err = nil
			}

			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
				defer cancel()
				if err := s.srv.Shutdown(ctx); err != nil {
					s.errorChan <- err
				}
				close(s.errorChan)
			}()
		})
	}
}

func (s *LocalServer) Run(state string) (string, error) {
	serverErr := make(chan error, 1)
	s.errorChan = serverErr

	s.providedState = state

	go func() {
		err := s.srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-timer.C:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := s.srv.Shutdown(shutdownCtx); err != nil {
			return "", err
		}

		return "", errors.New("server timed out waiting for callback")

	case err := <-serverErr:
		if err != nil {
			return "", err
		}
	}

	return s.responseCode, s.err
}
