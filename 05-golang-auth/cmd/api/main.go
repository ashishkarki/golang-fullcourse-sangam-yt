package main

import (
	"errors"
	"fmt"
	"go-auth/internal/httpserver"
	"log"
	"net/http"
	"time"
)

func main() {
	router := httpserver.NewRouter()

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
