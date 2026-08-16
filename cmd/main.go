package main

import (
	"flag"
	"log"

	arachne "github.com/christoskataxenos/arachne"
	"github.com/christoskataxenos/arachne/internal/api"
	"github.com/christoskataxenos/arachne/internal/db"
	"github.com/christoskataxenos/arachne/internal/scanner"
)

func main() {
	port := flag.String("port", "8090", "API server port")
	dbPath := flag.String("db-path", "arachne.db", "SQLite database path")
	flag.Parse()

	database, err := db.Init(*dbPath)
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	s := scanner.NewScanner(database)
	server := api.NewServer(database, s, arachne.DashboardFS)

	if err := server.Start(*port); err != nil {
		log.Fatal("Server failed:", err)
	}
}
