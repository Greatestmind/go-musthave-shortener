package main

import (
	"net/http"
)

type storage struct {
	urls    map[string]string
	urlToID map[string]string
}

func newStorage() *storage {
	return &storage{
		urls:    make(map[string]string),
		urlToID: make(map[string]string),
	}
}

func (s *storage) save(originalURL string) string {
	if id, exists := s.urlToID[originalURL]; exists {
		return id
	}

	id := generateID()
	s.urls[id] = originalURL
	s.urlToID[originalURL] = id
	return id
}

func (s *storage) get(id string) (string, bool) {
	url, exists := s.urls[id]
	return url, exists
}

func generateID() string {
	charset := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	id := make([]byte, 8)
	for i := range id {
		id[i] = charset[(i*7+13)%len(charset)]
	}
	return string(id)
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	s := newStorage()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/" {
			createShortURL(w, r, s)
		} else if r.Method == http.MethodGet && r.URL.Path != "/" {
			redirectURL(w, r, s)
		} else {
			w.WriteHeader(http.StatusBadRequest)
		}
	})

	return http.ListenAndServe(":8080", nil)
}

func createShortURL(w http.ResponseWriter, r *http.Request, s *storage) {
	body := make([]byte, r.ContentLength)
	r.Body.Read(body)
	defer r.Body.Close()

	originalURL := string(body)

	if originalURL == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if len(originalURL) < 8 || (originalURL[:7] != "http://" && originalURL[:8] != "https://") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := s.save(originalURL)
	shortURL := "http://localhost:8080/" + id

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(shortURL))
}

func redirectURL(w http.ResponseWriter, r *http.Request, s *storage) {
	id := r.URL.Path[1:]

	originalURL, exists := s.get(id)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Location", originalURL)
	w.WriteHeader(http.StatusTemporaryRedirect)
}
