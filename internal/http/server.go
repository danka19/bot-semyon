package http

import (
    "context"
    "log"
    "net/http"
    "time"
)

type Server struct {
    addr   string
    logger *log.Logger
    srv    *http.Server
}

func New(addr string, logger *log.Logger) *Server {
    mux := http.NewServeMux()
    mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte("ok"))
    })

    srv := &http.Server{
        Addr:    addr,
        Handler: mux,
    }
    return &Server{addr: addr, logger: logger, srv: srv}
}

func (s *Server) Start(ctx context.Context) {
    go func() {
        <-ctx.Done()
        ctxShut, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        _ = s.srv.Shutdown(ctxShut)
    }()

    s.logger.Printf("HTTP health server listening on %s", s.addr)
    if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        s.logger.Printf("http server error: %v", err)
    }
}

