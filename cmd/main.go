package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "Server: ", log.LstdFlags)

	serv := server.NewServer(logger)

	if err := serv.HTTPServer.ListenAndServe(); err != nil {
		log.Fatal()
	}
}
