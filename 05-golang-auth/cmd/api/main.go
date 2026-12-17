package main

import (
	"context"
	"errors"
	"fmt"
	"go-auth/internal/app"
	"go-auth/internal/httpserver"
	"log"
	"net/http"
	"time"
)

func main() {
	// get the root context first
	rootCtx := context.Background()

	theApp, err := app.New(rootCtx)
	if err != nil {
		log.Fatalf("Startup failed with %v", err)
	}

	// defer with closure
	defer func() {
		if err := theApp.Close(rootCtx); err != nil {
			log.Fatalf("Close failed with %v", err)
		}
	}()

	router := httpserver.NewRouter(theApp)

	// std. go type that runs a http server
	server := &http.Server{
		Addr:        fmt.Sprintf(":5003"),
		Handler:     router,
		ReadTimeout: 5 * time.Second,
	}

	log.Printf("go-auth server running on %s", server.Addr)

	if err := server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			log.Println("http server closed")
		}

		log.Fatalf("server error, %v", err)
	}
}
