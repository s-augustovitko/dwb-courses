package apitest

import (
	"context"
	"sync"

	"dwb-courses/internal/mail"
)

// Sender is a fake mail.Sender: it records sent messages, or fails every send
// once Fail is called.
type Sender struct {
	mu     sync.Mutex
	err    error
	sent   []mail.Message
	onSend func()
}

// Send runs the BeforeNextSend function, then records message or returns the
// error given to Fail.
func (s *Sender) Send(_ context.Context, message mail.Message) error {
	s.mu.Lock()
	onSend := s.onSend
	s.onSend = nil
	s.mu.Unlock()

	if onSend != nil {
		onSend()
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.err != nil {
		return s.err
	}

	s.sent = append(s.sent, message)

	return nil
}

// Fail makes every later send return err.
func (s *Sender) Fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.err = err
}

// BeforeNextSend runs fn once, when the next send starts.
func (s *Sender) BeforeNextSend(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.onSend = fn
}

// Messages returns the messages sent so far.
func (s *Sender) Messages() []mail.Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]mail.Message(nil), s.sent...)
}
