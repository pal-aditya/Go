package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pal-aditya/studentdemo/pkg"
	"golang.org/x/time/rate"
)

var limitter = rate.NewLimiter(8, 10)

func rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limitter.Allow() {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Header().Set("Retry-After", "1")
			_, err := w.Write([]byte("Too Many Requests"))
			if err != nil {
				slog.Error("Error:", slog.String("", err.Error()))
			}
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	// Configuration handling
	cfg := pkg.Mustload()
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, err := w.Write([]byte("Welcome to students"))
		if err != nil {
			slog.Error("Server can't handle the request", slog.String("error", err.Error()))
		}
		// w.Header()
	})
	server := http.Server{
		Addr:    cfg.Addr,
		Handler: rateLimitMiddleware(router),
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGABRT, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Could Not start the server ", err.Error())
		}
	}()
	<-done
	slog.Info("Shutting Down the server")
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	// Shutdown the server we did not created the server yet
	err := server.Shutdown(ctx)
	if err != nil {
		slog.Error("Server cannot be shutdown", slog.String("error", err.Error()))
	}
	slog.Info("Server shutdown successfully")
}
