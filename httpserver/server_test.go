package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewSeparatesApplicationPrefixAndManagement(t *testing.T) {
	application := http.NewServeMux()
	application.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("application"))
	})
	management := http.NewServeMux()
	management.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("management"))
	})

	handlers := New(Config{
		Application: application,
		Management:  management,
		RoutePrefix: "/example",
	})

	cases := []struct {
		name    string
		handler http.Handler
		path    string
		status  int
		body    string
	}{
		{name: "application", handler: handlers.Application, path: "/example/", status: http.StatusOK, body: "application"},
		{name: "management", handler: handlers.Management, path: "/healthz", status: http.StatusOK, body: "management"},
		{name: "prefixed management", handler: handlers.Management, path: "/example/healthz", status: http.StatusNotFound},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			test.handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
			if test.body != "" && response.Body.String() != test.body {
				t.Fatalf("body = %q, want %q", response.Body.String(), test.body)
			}
		})
	}
}

func TestNewSupportsOptionalManagement(t *testing.T) {
	handlers := New(Config{Application: http.NewServeMux()})
	if handlers.Application == nil || handlers.Management != nil {
		t.Fatalf("unexpected handlers: %#v", handlers)
	}
}

func TestNewSupportsManagementOnly(t *testing.T) {
	t.Parallel()

	management := http.NewServeMux()
	management.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handlers := New(Config{
		Management:  management,
		RoutePrefix: "/example",
	})
	if handlers.Application != nil || handlers.Management == nil {
		t.Fatalf("unexpected handlers: %#v", handlers)
	}
	response := httptest.NewRecorder()
	handlers.Management.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	response = httptest.NewRecorder()
	handlers.Management.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/example/healthz", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("prefixed management status = %d, want %d", response.Code, http.StatusNotFound)
	}
}

func TestRunRejectsInvalidListeners(t *testing.T) {
	t.Parallel()

	logger := slog.Default()
	handler := http.NotFoundHandler()

	t.Run("no listeners", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "", "", Handlers{}, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "at least one HTTP listener") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("application handler without address", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "", "127.0.0.1:0", Handlers{Application: handler, Management: handler}, logger, logger)
		if err == nil || !strings.Contains(err.Error(), "application listen address") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("application address without handler", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "127.0.0.1:0", "", Handlers{}, logger, nil)
		if err == nil || !strings.Contains(err.Error(), "application handler") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("application address without logger", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "127.0.0.1:0", "", Handlers{Application: handler}, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "application logger") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("management address without handler", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "", "127.0.0.1:0", Handlers{}, nil, logger)
		if err == nil || !strings.Contains(err.Error(), "management handler") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("management address without logger", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "", "127.0.0.1:0", Handlers{Management: handler}, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "management logger") {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("invalid management prevents starting application", func(t *testing.T) {
		t.Parallel()
		err := Run(context.Background(), "127.0.0.1:0", "127.0.0.1:0", Handlers{Application: handler}, logger, logger)
		if err == nil || !strings.Contains(err.Error(), "management handler") {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestRunListeners(t *testing.T) {

	t.Run("application only", func(t *testing.T) {
		address := freeAddress(t)
		handlers := New(Config{
			Application: responseHandler("application"),
			Management:  responseHandler("management"), // An unbound management handler remains optional.
			RoutePrefix: "/example",
		})
		run := startServer(t, address, "", handlers, slog.Default(), nil)
		assertResponse(t, run, address, "/example/", "application")
	})

	t.Run("management only", func(t *testing.T) {
		address := freeAddress(t)
		handlers := New(Config{
			Management:  responseHandler("management"),
			RoutePrefix: "/example",
		})
		run := startServer(t, "", address, handlers, nil, slog.Default())
		assertResponse(t, run, address, "/healthz", "management")
	})

	t.Run("both listeners", func(t *testing.T) {
		application, management := freeAddress(t), freeAddress(t)
		for application == management {
			management = freeAddress(t)
		}
		handlers := New(Config{
			Application: responseHandler("application"),
			Management:  responseHandler("management"),
			RoutePrefix: "/example",
		})
		run := startServer(t, application, management, handlers, slog.Default(), slog.Default())
		assertResponse(t, run, application, "/example/", "application")
		assertResponse(t, run, management, "/healthz", "management")
	})
}

// freeAddress obtains an ephemeral loopback address for a listener test.
func freeAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return address
}

// responseHandler identifies the listener that handled a request.
func responseHandler(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body)
	})
}

// startServer runs the listeners and verifies graceful shutdown during test cleanup.
func startServer(t *testing.T, application, management string, handlers Handlers, appLogger, mgmtLogger *slog.Logger) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, application, management, handlers, appLogger, mgmtLogger)
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("server returned: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("server did not shut down")
		}
	})
	return ctx
}

// assertResponse waits for a listener to start and checks its response.
func assertResponse(t *testing.T, ctx context.Context, address, path, body string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	client := &http.Client{Timeout: time.Second}
	defer client.CloseIdleConnections()
	for ctx.Err() == nil {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+address+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(request)
		if err == nil {
			data, readErr := io.ReadAll(response.Body)
			_ = response.Body.Close()
			if readErr != nil || response.StatusCode != http.StatusOK || string(data) != body {
				t.Fatalf("response = %d %q, error = %v", response.StatusCode, data, readErr)
			}
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(10 * time.Millisecond):
		}
	}
	t.Fatalf("listener %s did not become reachable", address)
}
