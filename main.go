package main

import (
    "encoding/json"
    "fmt"
    "io/ioutil"
    "log"
    "net/http"
    "strconv"
    "sync"
    "time"
)

type Note struct {
    ID        int       `json:"id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type NoteStore struct {
    notes  []Note
    nextID int
    mu     sync.RWMutex
}

func NewNoteStore() *NoteStore {
    return &NoteStore{
        notes:  []Note{},
        nextID: 1,
    }
}

func (s *NoteStore) Create(title, content string) Note {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    note := Note{
        ID:        s.nextID,
        Title:     title,
        Content:   content,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    }
    s.notes = append(s.notes, note)
    s.nextID++
    return note
}

func (s *NoteStore) GetAll() []Note {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.notes
}

func (s *NoteStore) GetByID(id int) *Note {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    for _, note := range s.notes {
        if note.ID == id {
            return &note
        }
    }
    return nil
}

func (s *NoteStore) Update(id int, title, content string) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    for i := range s.notes {
        if s.notes[i].ID == id {
            if title != "" {
                s.notes[i].Title = title
            }
            if content != "" {
                s.notes[i].Content = content
            }
            s.notes[i].UpdatedAt = time.Now()
            return true
        }
    }
    return false
}

func (s *NoteStore) Delete(id int) bool {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    for i, note := range s.notes {
        if note.ID == id {
            s.notes = append(s.notes[:i], s.notes[i+1:]...)
            return true
        }
    }
    return false
}

type Server struct {
    store *NoteStore
}

func NewServer() *Server {
    return &Server{
        store: NewNoteStore(),
    }
}

func (srv *Server) handleNotes(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    switch r.Method {
    case http.MethodGet:
        notes := srv.store.GetAll()
        json.NewEncoder(w).Encode(notes)
        
    case http.MethodPost:
        body, _ := ioutil.ReadAll(r.Body)
        var data map[string]string
        json.Unmarshal(body, &data)
        
        note := srv.store.Create(data["title"], data["content"])
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(note)
        
    default:
        w.WriteHeader(http.StatusMethodNotAllowed)
    }
}

func (srv *Server) handleNote(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    
    idStr := r.URL.Query().Get("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
        return
    }
    
    switch r.Method {
    case http.MethodGet:
        note := srv.store.GetByID(id)
        if note == nil {
            w.WriteHeader(http.StatusNotFound)
            json.NewEncoder(w).Encode(map[string]string{"error": "Note not found"})
            return
        }
        json.NewEncoder(w).Encode(note)
        
    case http.MethodPut:
        body, _ := ioutil.ReadAll(r.Body)
        var data map[string]string
        json.Unmarshal(body, &data)
        
        if srv.store.Update(id, data["title"], data["content"]) {
            note := srv.store.GetByID(id)
            json.NewEncoder(w).Encode(note)
        } else {
            w.WriteHeader(http.StatusNotFound)
            json.NewEncoder(w).Encode(map[string]string{"error": "Note not found"})
        }
        
    case http.MethodDelete:
        if srv.store.Delete(id) {
            json.NewEncoder(w).Encode(map[string]string{"message": "Note deleted"})
        } else {
            w.WriteHeader(http.StatusNotFound)
            json.NewEncoder(w).Encode(map[string]string{"error": "Note not found"})
        }
        
    default:
        w.WriteHeader(http.StatusMethodNotAllowed)
    }
}

func main() {
    server := NewServer()
    
    http.HandleFunc("/notes", server.handleNotes)
    http.HandleFunc("/note", server.handleNote)
    
    fmt.Println("Server starting on port 8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
