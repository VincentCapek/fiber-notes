package storage

import (
	"fiber-notes/models"
	"fmt"
	"sort"
	"sync"
	"time"
)

type NoteStore interface {
	List() []models.Note
	GetById(id int) (models.Note, error)
	Create(title, body string) models.Note
	Update(id int, title, body string) (models.Note, error)
	Delete(id int) error
}

type MemoryStore struct {
	mu sync.RWMutex
	notes map[int]models.Note
	nextId int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		notes: make(map[int]models.Note),
		nextId: 1,
	}
}

func (s *MemoryStore) List() []models.Note {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Note, 0, len(s.notes))
	for _, note := range s.notes {
		result = append(result, note)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (s *MemoryStore) GetById(id int) (models.Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	note, ok := s.notes[id]

	if !ok {
		return models.Note{}, fmt.Errorf("note not found")
	}

	return note, nil
}

func (s *MemoryStore) Create(title, body string) models.Note {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()

	note := models.Note{
		ID: s.nextId,
		Title: title,
		Content: body,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.notes[s.nextId] = note
	s.nextId++

	return note
}

func (s *MemoryStore) Update(id int, title, body string) (models.Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	note, ok := s.notes[id]

	if !ok {
		return models.Note{}, fmt.Errorf("note not found")
	}

	note.Title = title
	note.Content = body
	note.UpdatedAt = time.Now()

	s.notes[id] = note

	return note, nil
}

func (s *MemoryStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.notes[id]

	if !ok {
		return fmt.Errorf("note not found")
	}

	delete(s.notes, id)
	return nil
}