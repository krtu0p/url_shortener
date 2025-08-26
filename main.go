package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type urlStore struct {
	urls  map[string]string
	mu    sync.Mutex
	count int
}

type Request struct {
	URL string `json:"url"`
}

type Response struct {
	ShortURL string `json:"short_url"`
}

var store = urlStore{
	urls: make(map[string]string),
}

func main() {
	rand.Seed(time.Now().UnixNano())

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/r/", redirectHandler)

	fmt.Println("start server on port 8080")
	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "template error:"+err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	var req Request
	if r.Method != "POST" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid json", http.StatusBadRequest)
			return
		}
	} else {
		req.URL = r.FormValue("url")
	}

	if req.URL == "" {
		http.Error(w, "empty url", http.StatusBadRequest)
		return
	}

	shortCode := generateShortCode(6)

	store.mu.Lock()
	store.urls[shortCode] = req.URL
	store.count++
	store.mu.Unlock()

	resp := Response{ShortURL: fmt.Sprintf("http://%s/r/%s", r.Host, shortCode)}

	if contentType == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	} else {
		tmpl, _ := template.ParseFiles("index.html")
		tmpl.Execute(w, resp)
	}
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := r.URL.Path[len("/r/"):]

	if shortCode == "" {
		http.NotFound(w, r)
		return
	}

	store.mu.Lock()
	originalURL, exist := store.urls[shortCode]
	store.mu.Unlock()

	if !exist {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

func generateShortCode(length int) string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

