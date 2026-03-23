package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"my-go-app/compiler"
	"my-go-app/executor"
)

type QueryRequest struct {
	Query string `json:"query"`
}

type HistoryEntry struct {
	Query      string    `json:"query"`
	Status     string    `json:"status"`
	Message    string    `json:"message,omitempty"`
	ExecutedAt time.Time `json:"executedAt"`
}

type ImageEntry struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

var (
	historyMu sync.Mutex
	history   []HistoryEntry
)

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func addHistory(query, status, message string) {
	historyMu.Lock()
	defer historyMu.Unlock()

	entry := HistoryEntry{
		Query:      query,
		Status:     status,
		Message:    message,
		ExecutedAt: time.Now(),
	}

	history = append([]HistoryEntry{entry}, history...)
	if len(history) > 50 {
		history = history[:50]
	}
}

func resolveProjectPath(paths ...string) (string, error) {
	candidates := []string{
		filepath.Join(paths...),
		filepath.Join(append([]string{".."}, paths...)...),
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	return "", fmt.Errorf("path not found: %s", filepath.Join(paths...))
}

func queryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req QueryRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" {
		writeError(w, http.StatusBadRequest, "query is required")
		return
	}
	// LEXER

	tokens := compiler.Lexer(req.Query)

	fmt.Println("TOKENS GENERADOS:")

	for _, t := range tokens {
		fmt.Println(t.Type, "->", t.Value)
	}
	// PARSER

	queryAST, err := compiler.Parse(tokens)

	if err != nil {
		addHistory(req.Query, "error", err.Error())
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	// VALIDACIÓN SEMÁNTICA

	err = compiler.ValidateColumns(queryAST.Columns)

	if err != nil {
		addHistory(req.Query, "error", err.Error())
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// EJECUTOR SQL

	db, err := conectarDB()

	if err != nil {
		addHistory(req.Query, "error", "database connection error")
		writeError(w, http.StatusInternalServerError, "database connection error")
		return
	}
	defer db.Close()

	resultados, err := executor.EjecutarConsulta(db, req.Query)

	if err != nil {
		addHistory(req.Query, "error", err.Error())
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	addHistory(req.Query, "success", fmt.Sprintf("%d filas", len(resultados)))
	writeJSON(w, http.StatusOK, resultados)
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	historyMu.Lock()
	defer historyMu.Unlock()

	writeJSON(w, http.StatusOK, history)
}

func imagesHandler(imagesDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		entries, err := os.ReadDir(imagesDir)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "unable to read images")
			return
		}

		var images []ImageEntry
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			ext := strings.ToLower(filepath.Ext(entry.Name()))
			switch ext {
			case ".jpg", ".jpeg", ".png", ".gif", ".webp":
				images = append(images, ImageEntry{
					Name: entry.Name(),
					URL:  "/assets/images/" + entry.Name(),
				})
			}
		}

		sort.Slice(images, func(i, j int) bool {
			return images[i].Name < images[j].Name
		})

		writeJSON(w, http.StatusOK, images)
	}
}

func main() {
	staticDir, err := resolveProjectPath("backend_go", "static")
	if err != nil {
		log.Fatal(err)
	}

	imagesDir, err := resolveProjectPath("images")
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("/query", queryHandler)
	http.HandleFunc("/history", historyHandler)
	http.HandleFunc("/images", imagesHandler(imagesDir))
	http.Handle("/assets/images/", http.StripPrefix("/assets/images/", http.FileServer(http.Dir(imagesDir))))
	http.Handle("/", http.FileServer(http.Dir(staticDir)))

	fmt.Println("Servidor en puerto 8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
