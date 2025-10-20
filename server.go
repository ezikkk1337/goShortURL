package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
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

type URLStats struct {
	ShortCode string `json:"short_code"`
	LongURL   string `json:"long_url"`
	Clicks    int    `json:"clicks"`
	CreatedAt string `json:"created_at"`
}

func main() {
	rand.Seed(time.Now().UnixNano())

	initDB()

	http.HandleFunc("/shorten", handleShorten)
	http.HandleFunc("/stats/", handleURLStats)
	http.HandleFunc("/stats", handleStats)
	http.HandleFunc("/", handleRedirect)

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

	if !isValidURL(req.URL) {
		http.Error(w, "Некорректный URL", http.StatusBadRequest)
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

	err = incrementClicks(shortCode)
	if err != nil {
		log.Println("Ошибка увеличения счетчика кликов:", err)
	}

	http.Redirect(w, r, longURL, http.StatusFound)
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

func handleURLStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Только GET запросы", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	if !strings.HasPrefix(path, "/stats/") {
		http.Error(w, "Неверный формат URL", http.StatusBadRequest)
		return
	}

	shortCode := strings.TrimPrefix(path, "/stats/")
	if shortCode == "" {
		http.Error(w, "Короткий код не указан", http.StatusBadRequest)
		return
	}

	longURL, clicks, createdAt, err := getURLStats(shortCode)
	if err != nil {
		http.Error(w, "URL не найден", http.StatusNotFound)
		return
	}

	response := URLStats{
		ShortCode: shortCode,
		LongURL:   longURL,
		Clicks:    clicks,
		CreatedAt: createdAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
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

func isValidURL(input string) bool {
	u, err := url.ParseRequestURI(input)
	if err != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	if u.Host == "" {
		return false
	}

	host := strings.Split(u.Host, ":")[0]

	hasLetter := false
	for _, char := range host {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
			hasLetter = true
			break
		}
	}
	return hasLetter
}
