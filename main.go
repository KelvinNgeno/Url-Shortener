package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type URLStore struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLStore() *URLStore {
	return &URLStore{
		urls: make(map[string]string),
	}
}

func (s *URLStore) Set(short, long string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[short] = long
}

func (s *URLStore) Get(short string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	long, ok := s.urls[short]
	return long, ok
}

func generateShortCode() (string, error) {
	data := make([]byte, 6)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}

	code := base64.RawURLEncoding.EncodeToString(data)
	code = strings.TrimRight(code, "-_")
	if len(code) > 8 {
		code = code[:8]
	}
	return code, nil
}

func newMux(store *URLStore) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprint(w, `<!DOCTYPE html>
<html>
<head><title>URL Shortener</title></head>
<body>
	<h1>Simple URL Shortener</h1>
	<form method="POST" action="/shorten">
		<input type="url" name="url" placeholder="https://example.com" required style="width:350px">
		<button type="submit">Shorten</button>
	</form>
</body>
</html>`)
			return
		}

		short := strings.TrimPrefix(r.URL.Path, "/")
		longURL, ok := store.Get(short)
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, longURL, http.StatusFound)
	})

	mux.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		longURL := strings.TrimSpace(r.FormValue("url"))
		if longURL == "" {
			http.Error(w, "URL is required", http.StatusBadRequest)
			return
		}

		short, err := generateShortCode()
		if err != nil {
			http.Error(w, "Could not generate short URL", http.StatusInternalServerError)
			return
		}
		store.Set(short, longURL)

		fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>Short URL created</title></head>
<body>
	<h2>Short URL created!</h2>
	<p><a href="/%s">http://localhost:8080/%s</a></p>
	<p><a href="/">Create another</a></p>
</body>
</html>`, short, short)
	})

	return mux
}

func main() {
	store := NewURLStore()
	mux := newMux(store)

	fmt.Println("URL Shortener running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
