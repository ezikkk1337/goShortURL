package main

import (
	"database/sql"
	"errors"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Fatal("Ошибка открытия БД: ", err)
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS urls (
		short_code TEXT PRIMARY KEY,
		long_url TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}

	log.Println("База данных инициализирована")
}

func addURLToDB(shortCode, longURL string) error {
	quyery := `INSERT INTO urls (short_code, long_url) VALUES (?, ?)`
	_, err := db.Exec(quyery, shortCode, longURL)
	return err
}

func shortCodeExists(shortCode string) bool {
	query := `SELECT 1 FROM urls WHERE short_code = ? LIMIT 1`
	var exists int
	err := db.QueryRow(query).Scan(&exists)
	return err == nil
}

func getLongURLFromDB(shortCode string) (string, error) {
	query := `SELECT long_url FROM urls WHERE short_code = ?`
	var longURL string
	err := db.QueryRow(query, shortCode).Scan(&longURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", errors.New("URL не найден")
		}
		return "", err
	}
	return longURL, nil
}

func getTotalURLCount() (int, error) {
	query := `SELECT COUNT(*) FROM urls`
	var count int
	err := db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func getLastURL() (shortCode string, longURL string, err error) {
	query := `SELECT short_code, long_url FROM urls ORDER BY created_at DESC LIMIT 1`
	err = db.QueryRow(query).Scan(&shortCode, &longURL)
	return
}
