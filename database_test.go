package main

import (
	"database/sql"
	"testing"
)

func setupTestDB(t *testing.T) {
	var err error
	db, err = sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("Ошибка открытия тестовой БД: %v", err)
	}

	createTableSQL := `
	CREATE TABLE urls (
		short_code TEXT PRIMARY KEY,
		long_url TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		clicks INTEGER DEFAULT 0
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		t.Fatalf("Ошибка создания таблицы: %v", err)
	}
}

func teardownTestDB() {
	if db != nil {
		db.Close()
	}
}

func TestAddURLToDB(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB()

	err := addURLToDB("test123", "https://example.com")
	if err != nil {
		t.Fatalf("Ошибка добавления URL: %v", err)
	}

	longURL, err := getLongURLFromDB("test123")
	if err != nil {
		t.Fatalf("Ошибка получения URL: %v", err)
	}

	if longURL != "https://example.com" {
		t.Errorf("Получен неверный URL: %s", longURL)
	}
}

func TestShortCodeExists(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB()

	addURLToDB("exists123", "https://test.com")

	if !shortCodeExists("exists123") {
		t.Error("shortCodeExists вернул false для существующего кода")
	}

	if shortCodeExists("notexists") {
		t.Error("shortCodeExists вернул true для несуществующего кода")
	}
}

func TestIncrementClicks(t *testing.T) {
	setupTestDB(t)
	defer teardownTestDB()

	addURLToDB("click123", "https://example.com")

	for i := 0; i < 3; i++ {
		err := incrementClicks("click123")
		if err != nil {
			t.Fatalf("Ошибка увеличения счётчика: %v", err)
		}
	}

	_, clicks, _, err := getURLStats("click123")
	if err != nil {
		t.Fatalf("Ошибка получения статистики: %v", err)
	}

	if clicks != 3 {
		t.Errorf("Ожидалось clicks=3, получено %d", clicks)
	}
}
