package auth

import (
	"crypto/rand"
	"encoding/hex"
	"examgo/internal/platform/config"
	"sync"
	"time"
)

type session struct {
	uid     int
	admin   bool
	expires time.Time
}
type Store struct {
	mu    sync.Mutex
	ttl   time.Duration
	items map[string]session
}

func New(c config.Config) *Store { return &Store{ttl: c.Auth.TTL, items: make(map[string]session)} }
func Token() string              { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func (s *Store) Create(uid int, admin bool) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.items {
		if time.Now().After(v.expires) {
			delete(s.items, k)
		}
	}
	k := Token()
	s.items[k] = session{uid, admin, time.Now().Add(s.ttl)}
	return k
}
func (s *Store) Lookup(k string, admin bool) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.items[k]
	if v.admin != admin || time.Now().After(v.expires) {
		return 0
	}
	return v.uid
}
func (s *Store) Remove(k string) { s.mu.Lock(); defer s.mu.Unlock(); delete(s.items, k) }
func (s *Store) Revoke(uid int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, v := range s.items {
		if v.uid == uid {
			delete(s.items, k)
		}
	}
}
