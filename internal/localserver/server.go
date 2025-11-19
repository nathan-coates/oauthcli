package localserver

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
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
	otherError
	success
)

const timeout = 300 * time.Second
const shutdownTimeout = 3 * time.Second
const callbackPath = "/callback"

func isValidPortAddr(addr string) bool {
	match, _ := regexp.MatchString(`^:\d+$`, addr)
	if !match {
		return false
	}

	portStr := addr[1:]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return false
	}

	return port >= 1 && port <= 65535
}

type LocalServer struct {
	srv           *http.Server
	address       string
	providedState string
	responseCode  string
	err           error
	shutdownOnce  sync.Once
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

func NewLocalServer(address ...string) (*LocalServer, error) {
	if len(address) > 0 {
		providedAddr := address[0]

		if !isValidPortAddr(providedAddr) {
			return nil, errors.New("invalid port address")
		}

		return &LocalServer{
			address: providedAddr,
		}, nil
	}

	return &LocalServer{
		address: ":8080",
	}, nil
}

func (s *LocalServer) singleHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != callbackPath {
			http.NotFound(w, r)
			return
		}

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

			oauthError := values.Get("error")
			if oauthError != "" {
				errState = otherError
				oauthErrorDescription := values.Get("error_description")
				s.err = errors.New(fmt.Sprintf("%s: %s", oauthError, oauthErrorDescription))
			}

			switch errState {
			case otherError:
				errorAuthResponse("OAuth error", w)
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

				_ = s.srv.Shutdown(ctx)
			}()
		})
	}
}

func (s *LocalServer) Address() string {
	return fmt.Sprintf("http://localhost%s/callback", s.address)
}

func (s *LocalServer) Run(state string) (string, error) {
	s.shutdownOnce = sync.Once{}

	mux := http.NewServeMux()
	mux.HandleFunc(callbackPath, s.singleHandler())
	s.srv = &http.Server{Addr: ":8080", Handler: mux}

	s.providedState = state
	serverErr := make(chan error, 1)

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
