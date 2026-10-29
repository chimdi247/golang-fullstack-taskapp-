package mailer

import (
	"bufio"
	"context"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"testing"
	"time"
)

func addr(s string) *mail.Address { return &mail.Address{Address: s} }

func TestBuildMIMEIsMultipartAndStripsHeaderInjection(t *testing.T) {
	msg := Message{
		To:      "victim@example.com",
		Subject: "Hello\r\nBcc: attacker@evil.com",
		HTML:    "<p>hi</p>",
		Text:    "hi",
	}
	raw, err := buildMIME(addr("noreply@gmail.com"), &mail.Address{Name: "Evil\r\nBcc: x@y.com", Address: "victim@example.com"}, msg, time.Unix(0, 0))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)

	headers := text[:strings.Index(text, "\r\n\r\n")]
	for _, line := range strings.Split(headers, "\r\n") {
		if strings.HasPrefix(strings.ToLower(line), "bcc:") {
			t.Fatalf("header injection: %q", line)
		}
	}
	for _, want := range []string{"MIME-Version: 1.0", "multipart/alternative", "text/plain", "text/html", "<p>hi</p>", "Message-ID: <"} {
		if !strings.Contains(text, want) {
			t.Fatalf("message misses %q:\n%s", want, text)
		}
	}
}

func TestTemplatesEscapeUserInput(t *testing.T) {
	msg, err := Welcome(`<script>alert(1)</script>`, "a@b.com", "http://app.test")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(msg.HTML, "<script>") {
		t.Fatal("user name must be HTML-escaped in the welcome e-mail")
	}
	if !strings.Contains(msg.HTML, "http://app.test") || !strings.Contains(msg.Text, "http://app.test") {
		t.Fatal("welcome e-mail must contain the app link")
	}
}

func TestPasswordResetEmailContainsTheLinkInBothParts(t *testing.T) {
	link := "http://app.test/reset-password?token=abc123"
	msg, err := PasswordReset("Jane", "jane@example.com", link, 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(msg.HTML, link) || ExtractLink(msg.Text) != link {
		t.Fatalf("reset link missing: html=%v text=%q", strings.Contains(msg.HTML, link), msg.Text)
	}
	if !strings.Contains(msg.Text, "30 minutes") {
		t.Fatal("expiry should be mentioned")
	}
}

// fakeSMTP is a minimal SMTP server (no STARTTLS, no AUTH) that records the DATA section.
type fakeSMTP struct {
	ln       net.Listener
	rcpts    []string
	data     string
	starttls bool
	done     chan struct{}
}

func startFakeSMTP(t *testing.T, advertiseSTARTTLS bool) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &fakeSMTP{ln: ln, starttls: advertiseSTARTTLS, done: make(chan struct{})}
	go func() {
		defer close(s.done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		write := func(line string) { _, _ = conn.Write([]byte(line + "\r\n")) }
		write("220 fake ESMTP ready")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				if s.starttls {
					write("250-fake")
					write("250 STARTTLS")
				} else {
					write("250 fake")
				}
			case strings.HasPrefix(cmd, "MAIL FROM"):
				write("250 ok")
			case strings.HasPrefix(cmd, "RCPT TO"):
				s.rcpts = append(s.rcpts, strings.TrimSpace(line))
				write("250 ok")
			case cmd == "DATA":
				write("354 go ahead")
				var b strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil {
						return
					}
					if l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				s.data = b.String()
				write("250 queued")
			case cmd == "QUIT":
				write("221 bye")
				return
			default:
				write("250 ok")
			}
		}
	}()
	return s
}

func (s *fakeSMTP) port() int {
	_, p, _ := net.SplitHostPort(s.ln.Addr().String())
	n, _ := strconv.Atoi(p)
	return n
}

func TestSMTPMailerDeliversThroughAServer(t *testing.T) {
	srv := startFakeSMTP(t, false)
	defer srv.ln.Close()

	m := &SMTPMailer{Host: "127.0.0.1", Port: srv.port(), From: "Daily Tasks <noreply@example.com>"}
	msg, _ := Welcome("Jane", "jane@example.com", "http://app.test")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := m.Send(ctx, msg); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	<-srv.done

	if len(srv.rcpts) != 1 || !strings.Contains(srv.rcpts[0], "jane@example.com") {
		t.Fatalf("unexpected recipients %v", srv.rcpts)
	}
	if !strings.Contains(srv.data, "Welcome to Daily Tasks") || !strings.Contains(srv.data, "To: <jane@example.com>") {
		t.Fatalf("unexpected message:\n%s", srv.data)
	}
}

func TestSMTPMailerNeverSendsCredentialsInClearText(t *testing.T) {
	srv := startFakeSMTP(t, false) // server without STARTTLS
	defer srv.ln.Close()

	m := &SMTPMailer{Host: "127.0.0.1", Port: srv.port(), User: "me@gmail.com", Pass: "secret", From: "me@gmail.com"}
	err := m.Send(context.Background(), Message{To: "x@example.com", Subject: "s", HTML: "h", Text: "t"})
	if err == nil || !strings.Contains(err.Error(), "STARTTLS") {
		t.Fatalf("expected a refusal because STARTTLS is missing, got %v", err)
	}
}

func TestSMTPMailerRejectsInvalidAddresses(t *testing.T) {
	m := &SMTPMailer{Host: "127.0.0.1", Port: 1, From: "not an address"}
	if err := m.Send(context.Background(), Message{To: "x@example.com"}); err == nil {
		t.Fatal("invalid sender accepted")
	}
	m.From = "ok@example.com"
	if err := m.Send(context.Background(), Message{To: "nope"}); err == nil {
		t.Fatal("invalid recipient accepted")
	}
}
