package main

import (
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/aimmetal-tech/1ztrip/server/internal/config"
	"github.com/aimmetal-tech/1ztrip/web"
)

func main() {
	if err := config.LoadEnv(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Could not load .env. Check its format and file permissions.")
	}

	port := "8781"
	if value, ok := os.LookupEnv("WEB_PORT"); ok {
		port = strings.TrimSpace(value)
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		log.Fatal("WEB_PORT must be an integer between 1 and 65535.")
	}

	address := net.JoinHostPort("127.0.0.1", strconv.Itoa(number))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Could not listen on %s: %v", address, err)
	}

	server := &http.Server{
		Handler:           http.FileServer(web.FileSystem()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Printf("1zTrip Web: http://%s/\n", listener.Addr())
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
