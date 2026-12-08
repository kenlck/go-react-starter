package main

import (
	"example.com/go-react-starter/internal/httpapp"
	"example.com/go-react-starter/internal/ui"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("set DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Fatal(err)
	}
	router, _ := httpapp.New(httpapp.FromDatabase(db), ui.Assets())
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	srv := http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
