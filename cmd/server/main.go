package main

import (
	"example.com/go-react-starter/internal/httpapp"
	"example.com/go-react-starter/internal/ui"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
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
	sqlLogger := logger.New(log.Default(), logger.Config{LogLevel: logger.Error, ParameterizedQueries: true})
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: sqlLogger})
	if err != nil {
		log.Fatal("could not open database; check DATABASE_URL and server availability")
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	origin := os.Getenv("APP_ORIGIN")
	if err := httpapp.ValidateOrigin(origin, addr); err != nil {
		log.Fatal(err)
	}
	router, _ := httpapp.New(db, ui.Assets(), origin)
	srv := http.Server{Addr: addr, Handler: router, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
