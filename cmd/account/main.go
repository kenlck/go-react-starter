package main

import (
	"bufio"
	"database/sql"
	"flag"
	"log"
	"os"
	"regexp"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	username := flag.String("username", "", "account name")
	role := flag.String("role", "member", "member or admin")
	flag.Parse()
	if !regexp.MustCompile("^[a-z0-9_-]{1,64}$").MatchString(*username) || (*role != "member" && *role != "admin") {
		log.Fatal("use a lowercase username (1–64 letters, digits, underscores or hyphens) and role member or admin")
	}
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("set DATABASE_URL")
	}
	reader := bufio.NewScanner(os.Stdin)
	if !reader.Scan() {
		log.Fatal("read one password line from stdin")
	}
	password := strings.TrimSuffix(reader.Text(), "\r")
	if len(password) < 12 || len(password) > 72 {
		log.Fatal("use 12–72 password bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		log.Fatal("password hashing failed")
	}
	db, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("database configuration failed")
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO accounts (username,password_hash,role) VALUES ($1,$2,$3)", *username, string(hash), *role); err != nil {
		log.Fatal("could not create account; check database, migrations and username availability")
	}
}
