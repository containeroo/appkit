// Package httpserver composes application and management HTTP handlers and serves them independently.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/containeroo/httpkit/grace"
	"github.com/containeroo/httpkit/prefix"
	kitserver "github.com/containeroo/httpkit/server"
)

// Config supplies public and operational routes and the application deployment prefix.
type Config struct {
	// Application serves application and API traffic.
	Application http.Handler
	// Management serves operational traffic such as health, readiness, and metrics.
	Management http.Handler
	// RoutePrefix mounts public routes beneath the deployment prefix; management routes remain unprefixed.
	RoutePrefix string
}

// Handlers contains the assembled application and management handlers.
type Handlers struct {
	// Application is served on the public listener.
	Application http.Handler
	// Management is served on the operational listener when configured.
	Management http.Handler
}

// New constructs independent HTTP handlers; only application routes use the route prefix.
func New(config Config) Handlers {
	var handlers Handlers

	if config.Application != nil {
		handlers.Application = prefix.MountUnderPrefixWithOptions(
			config.Application,
			config.RoutePrefix,
			prefix.WithRedirectRewriting(),
		)
	}

	handlers.Management = config.Management

	return handlers
}

// Run serves the configured application and management listeners until shutdown or a listener fails.
// At least one address is required. An empty management address disables management;
// management-only mode requires an empty application address and a nil application handler.
func Run(
	ctx context.Context,
	applicationAddress string,
	managementAddress string,
	handlers Handlers,
	appLogger *slog.Logger,
	mgmtLogger *slog.Logger,
) error {
	if applicationAddress == "" && managementAddress == "" {
		return errors.New("at least one HTTP listener is required")
	}
	if applicationAddress == "" && handlers.Application != nil {
		return errors.New("application listen address is required when application handler is configured")
	}

	var listeners []kitserver.Listener
	if applicationAddress != "" {
		listener, err := newListener("application", applicationAddress, handlers.Application, appLogger)
		if err != nil {
			return err
		}
		listeners = append(listeners, listener)
	}
	if managementAddress != "" {
		listener, err := newListener("management", managementAddress, handlers.Management, mgmtLogger)
		if err != nil {
			return err
		}
		listeners = append(listeners, listener)
	}

	return kitserver.Run(ctx, listeners...)
}

// newListener validates one enabled listener and applies the shared HTTP server options.
func newListener(name, address string, handler http.Handler, logger *slog.Logger) (kitserver.Listener, error) {
	if handler == nil {
		return kitserver.Listener{}, fmt.Errorf("%s handler is required", name)
	}
	if logger == nil {
		return kitserver.Listener{}, fmt.Errorf("%s logger is required", name)
	}

	return kitserver.Listener{
		Address: address,
		Handler: handler,
		Logger:  logger,
		Options: []grace.Option{grace.WithMaxHeaderValueCount(100)},
	}, nil
}
