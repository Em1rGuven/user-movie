package database

import (
	"database/sql"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"sync"
)

var (
	DB   *sql.DB
	once sync.Once
)

func Init() {
	once.Do(func() {
		if err := godotenv.Load(); err != nil {
			log.Print(err)
		}
		var err error
		DB, err = sql.Open("sqlite3", "./database/films_users.db")
		if err != nil {
			log.Fatal(err)
		}
		_, err = DB.Exec(`pragma foreign_keys = ON`)
		if err != nil {
			log.Fatal(err)
		}
	})
}

func Close() {
	if err := DB.Close(); err != nil {
		log.Fatal(err)
	}
}
