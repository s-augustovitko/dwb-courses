package smtp_test

import (
	"net"
	"net/textproto"
	"strings"
	"sync"
	"testing"
)

// fakeServer is a minimal SMTP server on 127.0.0.1 that records each message.
type fakeServer struct {
	listener  net.Listener
	rcptReply string

	mu       sync.Mutex
	commands []string
	messages []string
}

func newFakeServer(t *testing.T, rcptReply string) *fakeServer {
	t.Helper()

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	server := &fakeServer{
		listener:  listener,
		rcptReply: rcptReply,
		mu:        sync.Mutex{},
		commands:  nil,
		messages:  nil,
	}

	go server.serve()

	return server
}

func (s *fakeServer) port() int {
	addr, _ := s.listener.Addr().(*net.TCPAddr)

	return addr.Port
}

func (s *fakeServer) serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}

		go s.handle(textproto.NewConn(conn))
	}
}

func (s *fakeServer) handle(conn *textproto.Conn) {
	defer func() { _ = conn.Close() }()

	_ = conn.PrintfLine("220 fake ESMTP")

	for {
		line, err := conn.ReadLine()
		if err != nil {
			return
		}

		s.record(&s.commands, line)

		switch strings.ToUpper(strings.SplitN(line, " ", 2)[0]) {
		case "EHLO":
			_ = conn.PrintfLine("250-fake")
			_ = conn.PrintfLine("250 AUTH PLAIN")
		case "AUTH":
			_ = conn.PrintfLine("235 2.7.0 accepted")
		case "RCPT":
			_ = conn.PrintfLine("%s", s.rcptReply)
		case "DATA":
			_ = conn.PrintfLine("354 go ahead")

			data, err := conn.ReadDotBytes()
			if err != nil {
				return
			}

			s.record(&s.messages, string(data))

			_ = conn.PrintfLine("250 queued")
		case "QUIT":
			_ = conn.PrintfLine("221 bye")

			return
		default:
			_ = conn.PrintfLine("250 ok")
		}
	}
}

func (s *fakeServer) record(list *[]string, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	*list = append(*list, value)
}

// received returns the commands and messages the server got so far.
func (s *fakeServer) received() ([]string, []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]string(nil), s.commands...),
		append([]string(nil), s.messages...)
}
