package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"time"

	"log/slog"
	"net/http"

	"github.com/Milua25/go_school_crm/internal/config"
	"github.com/Milua25/go_school_crm/internal/handlers"
	newrouters "github.com/Milua25/go_school_crm/internal/routers/new-routers"
	"github.com/Milua25/go_school_crm/pkg/utils"
	"golang.org/x/net/http2"
)

type app struct {
	cfg         config.Config
	deps        handlers.Dependencies
	tlsConfig   *tls.Config
	middlewares []utils.Middleware
}

func (a *app) start() {
	a.deps.Logger.Info(fmt.Sprintf("Starting server... on http://localhost%s", a.cfg.Addr))

	//changing mux handler
	middlewareMux := utils.ApplyMiddlewares(newrouters.MainRouter(a.deps), a.middlewares...)

	// create a custom HTTP server
	server := &http.Server{
		Addr:         a.cfg.Addr,
		TLSConfig:    a.tlsConfig,
		Handler:      middlewareMux,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
		IdleTimeout:  15 * time.Second,
		ErrorLog:     slog.NewLogLogger(a.deps.Logger.Handler(), slog.LevelError)}

	err := http2.ConfigureServer(server, &http2.Server{})
	if err != nil {
		a.deps.Logger.Error("http2 configure server failed", "error", err)
		log.Fatalln(err)
	}
	err = server.ListenAndServeTLS(a.cfg.TLSConfig.CertFile, a.cfg.TLSConfig.KeyFile)
	if err != nil && err != http.ErrServerClosed {
		a.deps.Logger.Error("server listen failed", "error", err)
		log.Fatalln(err)
	}
}
