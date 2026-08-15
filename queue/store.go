package queue

import (
	"sync"
	"example.com/go53/message"
)

type Store struct {
	mu sync.RWMutex
	items map[string]message.MailJob
}

func New() *Store { return &Store{items: make(map[string]message.MailJob)} }

func (s *Store) Save(e message.MailJob) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (message.MailJob, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
