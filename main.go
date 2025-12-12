package main

import (
        "encoding/json"
        "fmt"
        "io"
        "log"
        "net/http"
        "os"
        "sync"

        "github.com/gorilla/mux"
)

const (
        storeFile = "store.json"
        port      = "8080"
)

type PutRequest struct {
        Key   string          `json:"key"`
        Value json.RawMessage `json:"value"`
}

type Store struct {
        data map[string]json.RawMessage
        mu   sync.RWMutex
        file string
}

func NewStore(filename string) (*Store, error) {
        s := &Store{
                data: make(map[string]json.RawMessage),
                file: filename,
        }

        // Load existing data from file if it exists
        if err := s.load(); err != nil {
                return nil, err
        }

        return s, nil
}

func (s *Store) load() error {
        s.mu.Lock()
        defer s.mu.Unlock()

        // If file doesn't exist, start with empty store
        if _, err := os.Stat(s.file); os.IsNotExist(err) {
                return nil
        }

        file, err := os.Open(s.file)
        if err != nil {
                return fmt.Errorf("failed to open store file: %w", err)
        }
        defer file.Close()

        data, err := io.ReadAll(file)
        if err != nil {
                return fmt.Errorf("failed to read store file: %w", err)
        }

        // If file is empty, start with empty store
        if len(data) == 0 {
                return nil
        }

        if err := json.Unmarshal(data, &s.data); err != nil {
                return fmt.Errorf("failed to unmarshal store data: %w", err)
        }

        return nil
}

func (s *Store) save() error {
        data, err := json.MarshalIndent(s.data, "", "  ")
        if err != nil {
                return fmt.Errorf("failed to marshal store data: %w", err)
        }

        if err := os.WriteFile(s.file, data, 0644); err != nil {
                return fmt.Errorf("failed to write store file: %w", err)
        }

        return nil
}

func (s *Store) Put(key string, value json.RawMessage) error {
        s.mu.Lock()
        defer s.mu.Unlock()

        s.data[key] = value
        return s.save()
}

func (s *Store) Get(key string) (json.RawMessage, bool) {
        s.mu.RLock()
        defer s.mu.RUnlock()

        value, exists := s.data[key]
        return value, exists
}

func (s *Store) PutHandler(w http.ResponseWriter, r *http.Request) {
        // Check Content-Type
        contentType := r.Header.Get("Content-Type")
        if contentType != "application/json" {
                http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
                return
        }

        body, err := io.ReadAll(r.Body)
        if err != nil {
                http.Error(w, "Failed to read request body", http.StatusBadRequest)
                return
        }
        defer r.Body.Close()

        var req PutRequest
        if err := json.Unmarshal(body, &req); err != nil {
                http.Error(w, "Invalid JSON format", http.StatusBadRequest)
                return
        }

        if req.Key == "" {
                http.Error(w, "Key is required", http.StatusBadRequest)
                return
        }

        if err := s.Put(req.Key, req.Value); err != nil {
                log.Printf("Error storing data: %v", err)
                http.Error(w, "Internal server error", http.StatusInternalServerError)
                return
        }

        // Return 200 OK with empty body as per specification
        w.WriteHeader(http.StatusOK)
}

func (s *Store) GetHandler(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)
        key := vars["key"]

        value, exists := s.Get(key)
        if !exists {
                w.WriteHeader(http.StatusNotFound)
                return
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusOK)
        w.Write(value)
}

func main() {
        store, err := NewStore(storeFile)
        if err != nil {
                log.Fatalf("Failed to initialize store: %v", err)
        }

        router := mux.NewRouter()
        router.HandleFunc("/objects", store.PutHandler).Methods("PUT")
        router.HandleFunc("/objects/{key}", store.GetHandler).Methods("GET")

        addr := "0.0.0.0:" + port
        log.Printf("Server starting on %s", addr)
        if err := http.ListenAndServe(addr, router); err != nil {
                log.Fatalf("Server failed: %v", err)
        }
}
