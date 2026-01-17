package usecase

import (
	"github.com/gofrs/uuid"
	"log"
	"math/rand"
	"regexp"
	"strings"
	"time"
)

func RandomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())

	b := make([]byte, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func AlphaNumGenerate() string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, 9)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func CreateSlug(str string) string {
	// Hilangkan karakter selain huruf, angka, dan spasi
	reg, err := regexp.Compile("[^a-zA-Z0-9\\s]+")
	if err != nil {
		return ""
	}
	slug := reg.ReplaceAllString(str, "")

	// Ubah spasi menjadi tanda dash (-) dan ubah semua huruf menjadi huruf kecil
	slug = strings.ToLower(strings.ReplaceAll(slug, " ", "-"))

	return slug + "-" + RandomString(5)
}

func UuidGenerate() string {
	u2, err := uuid.NewV4()
	if err != nil {
		log.Fatalf("failed to generate UUID: %v", err)
	}

	return u2.String()
}
