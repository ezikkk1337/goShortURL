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
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		clicks INTEGER DEFAULT 0
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}

	migrateClicksColumn()

	log.Println("База данных инициализирована")
}

func migrateClicksColumn() {
	checkColumnSQL := `SELECT clicks FROM urls LIMIT 1;`
	_, err := db.Exec(checkColumnSQL)

	if err != nil {
		alterTableSQL := `ALTER TABLE urls ADD COLUMN clicks INTEGER DEFAULT 0;`
		_, err = db.Exec(alterTableSQL)
		if err != nil {
			log.Println("Ошибка добавления колонки clicks:", err)
		} else {
			log.Println("Миграция: колонка clicks добавлена")
		}
	}
}

func addURLToDB(shortCode, longURL string) error {
	quyery := `INSERT INTO urls (short_code, long_url) VALUES (?, ?)`
	_, err := db.Exec(quyery, shortCode, longURL)
	return err
}

func shortCodeExists(shortCode string) bool {
	query := `SELECT 1 FROM urls WHERE short_code = ? LIMIT 1`
	var exists int
	err := db.QueryRow(query, shortCode).Scan(&exists)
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

func incrementClicks(shortCode string) error {
	query := `UPDATE urls SET clicks = clicks + 1 WHERE short_code = ?`
	_, err := db.Exec(query, shortCode)
	return err
}

func getURLStats(shortCode string) (longURL string, clicks int, createdAt string, err error) {
	query := `SELECT long_url, clicks, created_at FROM urls WHERE short_code = ?`
	err = db.QueryRow(query, shortCode).Scan(&longURL, &clicks, &createdAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", 0, "", errors.New("URL не найден")
		}
		return "", 0, "", err
	}
	return longURL, clicks, createdAt, nil
}
