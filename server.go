package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	LongURL   string `json:"long_url"`
}

type StatsResponse struct {
	TotalURLs   int      `json:"total_urls"`
	LastCreated *LastURL `json:"last_created,omitempty"`
}

type LastURL struct {
	ShortCode string `json:"short_code"`
	LongURL   string `json:"long_url"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	initDB()

	http.HandleFunc("/shorten", handleShorten)
	http.HandleFunc("/", handleRedirect)
	http.HandleFunc("/stats", handleStats)

	fmt.Println("Сервер запущен на http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func handleShorten(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST запросы", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}

	shortCode, err := add(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := ShortenResponse{
		ShortCode: shortCode,
		ShortURL:  "http://localhost:8080/" + shortCode,
		LongURL:   req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[1:]

	if shortCode == "" {
		fmt.Fprintf(w, "URL Shortener API\n")
		return
	}

	longURL, err := search(shortCode)
	if err != nil {
		http.Error(w, "Короткий URL не найден", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}

func search(shortURL string) (string, error) {
	return getLongURLFromDB(shortURL)
}

func generateShortCode(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

func add(longURL string) (string, error) {
	if longURL == "" {
		return "", errors.New("Длинный URL не может быть пустым")
	}

	const maxAttempts = 10
	for i := 0; i < maxAttempts; i++ {
		shortCode := generateShortCode(6)

		if !shortCodeExists(shortCode) {
			err := addURLToDB(shortCode, longURL)
			if err != nil {
				return "", err
			}
			return shortCode, nil
		}
	}

	return "", errors.New("не удалось сгенерировать уникальный короткий код")
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	count, err := getTotalURLCount()
	if err != nil {
		http.Error(w, "Ошибка получения статистики", http.StatusInternalServerError)
		return
	}

	response := StatsResponse{
		TotalURLs: count,
	}

	shortCode, longURL, err := getLastURL()
	if err == nil {
		response.LastCreated = &LastURL{
			ShortCode: shortCode,
			LongURL:   longURL,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
