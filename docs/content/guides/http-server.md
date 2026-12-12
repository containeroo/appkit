# HTTP server

Keep browser or API traffic separate from operational traffic. `httpserver.New` applies the application route prefix only to the application handler; management endpoints remain on their own listener.

```go
app := http.NewServeMux()
app.HandleFunc("GET /", home)

management := httpserver.NewManagement(httpserver.ManagementRoutes{
    Health:    http.HandlerFunc(health),
    Readiness: http.HandlerFunc(readiness),
    Metrics:   prometheusHandler,
})

handlers := httpserver.New(httpserver.Config{
    Application: app,
    Management:  management,
    RoutePrefix:  cfg.Server.RoutePrefix,
})
if err := httpserver.Run(
    ctx,
    cfg.Server.ListenAddress,
    cfg.Server.ManagementListenAddress,
    handlers,
    logger.With("server", "application"),
    logger.With("server", "management"),
); err != nil {
    return err
}
```

`NewManagement` registers `GET /healthz`, `GET /readyz`, and, when supplied, `GET /metrics`. Go's HTTP router also accepts `HEAD` for these routes and returns `405 Method Not Allowed` for other methods. Omitted handlers are not registered.

The runnable [`examples/basic`](https://github.com/containeroo/appkit/tree/main/examples/basic) program adds common flags, structured logging, graceful shutdown, and both listeners:

```sh
go run ./examples/basic --route-prefix /app
curl http://127.0.0.1:8080/app/
curl -i http://127.0.0.1:8081/healthz
```
## Optional listeners

`Run` supports application-only, management-only and combined deployments without changing its signature. At least one listen address must be configured. Each enabled listener requires its own handler and logger; a management handler may be supplied even when its address is empty, as in existing application-only deployments. To disable the application listener, omit both its address and handler. Management routes never receive the application route prefix.

For a worker that exposes only operational endpoints:

```go
handlers := httpserver.New(httpserver.Config{
    Management: management,
})
return httpserver.Run(ctx, "", cfg.Server.ManagementListenAddress, handlers, nil, logger.With("server", "management"))
```

Both listeners retain the same HTTP limits and coordinated graceful shutdown behavior. A listener failure stops the other listener when both are enabled.
