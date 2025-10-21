package main

import (
	"testing"
)

func TestGenerateShortCode(t *testing.T) {
	code := generateShortCode(6)
	if len(code) != 6 {
		t.Errorf("Ожидалась длина 6, получена %d", len(code))
	}
	validChars := "abcdefghijklmnopqrstuvwxyz0123456789"
	for _, char := range code {
		found := false
		for _, valid := range validChars {
			if char == valid {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Недопустимый символ в коротком коде: %c", char)
		}
	}

	code2 := generateShortCode(6)
	if code == code2 {
		t.Errorf("Сгенерированы одинаковые коды: %s и %s", code, code2)
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{"Валидный HTTPS", "https://google.com", true},
		{"Валидный HTTP", "http://example.com", true},
		{"С путём", "https://github.com/user/repo", true},
		{"С портом", "http://localhost:8080/test", true},

		{"Без схемы", "google.com", false},
		{"Только цифры", "https://12345678", false},
		{"Невалидная схема", "ftp://example.com", false},
		{"Пустая строка", "", false},
		{"Только текст", "hello world", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidURL(tt.url)
			if result != tt.expected {
				t.Errorf("isValidURL(%q) = %v, ожидалось %v", tt.url, result, tt.expected)
			}
		})
	}
}
