package httpapi

import (
	"log/slog"
	"net/http"
	"time"
	"yunbian-xunhang/internal/app"
)

type Server struct {
	app    *app.App
	logger *slog.Logger
	mux    *http.ServeMux
}

func New(application *app.App, logger *slog.Logger) *Server {
	server := &Server{app: application, logger: logger, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler {
	return recoverer(s.logger, requestLog(s.logger, securityHeaders(s.mux)))
}
func NewHTTP(address string, handler http.Handler, readTimeout, writeTimeout time.Duration) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: readTimeout, WriteTimeout: writeTimeout, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
}
