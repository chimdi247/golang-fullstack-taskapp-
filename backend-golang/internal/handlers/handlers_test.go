package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/auth"
	"github.com/burakorkmez/react-go-tutorial/internal/config"
	"github.com/burakorkmez/react-go-tutorial/internal/handlers"
	"github.com/burakorkmez/react-go-tutorial/internal/mailer"
	"github.com/burakorkmez/react-go-tutorial/internal/store"
	"github.com/gofiber/fiber/v2"
)

const testSecret = "0123456789abcdef0123456789abcdef"

// fakeMailer records every message instead of talking to an SMTP server.
type fakeMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
	err  error
}

func (f *fakeMailer) Send(_ context.Context, m mailer.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return f.err
}

func (f *fakeMailer) messages() []mailer.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]mailer.Message(nil), f.sent...)
}

func (f *fakeMailer) last(t *testing.T) mailer.Message {
	t.Helper()
	msgs := f.messages()
	if len(msgs) == 0 {
		t.Fatal("no e-mail was sent")
	}
	return msgs[len(msgs)-1]
}

type env struct {
	app    *fiber.App
	mailer *fakeMailer
	tokens *auth.TokenManager
}

func testConfig() config.Config {
	return config.Config{
		Env:             "test",
		Store:           "memory",
		JWTSecret:       testSecret,
		JWTIssuer:       "test",
		JWTTTL:          time.Hour,
		ResetTokenTTL:   30 * time.Minute,
		BcryptCost:      4, // fast hashing in tests
		AppURL:          "http://app.test",
		FrontendOrigins: []string{"http://localhost:5173"},
	}
}

func newEnv(t *testing.T, mutate ...func(*config.Config)) *env {
	t.Helper()
	cfg := testConfig()
	for _, m := range mutate {
		m(&cfg)
	}
	fm := &fakeMailer{}
	tokens := auth.NewTokenManager([]byte(cfg.JWTSecret), cfg.JWTIssuer, cfg.JWTTTL)
	app, err := handlers.NewApp(handlers.Deps{
		Config: cfg,
		Users:  store.NewMemoryUsers(),
		Todos:  store.NewMemoryTodos(),
		Mailer: fm,
		Tokens: tokens,
		Async:  func(f func()) { f() }, // deliver "background" e-mail synchronously so tests are deterministic
	})
	if err != nil {
		t.Fatal(err)
	}
	return &env{app: app, mailer: fm, tokens: tokens}
}

// call performs a request and returns the status and the raw JSON body.
func (e *env) call(t *testing.T, method, path, token string, body interface{}) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func asMap(t *testing.T, raw []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("not a JSON object: %q (%v)", raw, err)
	}
	return m
}

func asList(t *testing.T, raw []byte) []map[string]interface{} {
	t.Helper()
	var l []map[string]interface{}
	if err := json.Unmarshal(raw, &l); err != nil {
		t.Fatalf("not a JSON array: %q (%v)", raw, err)
	}
	return l
}

// register creates an account and returns its JWT.
func (e *env) register(t *testing.T, name, email, password string) string {
	t.Helper()
	status, raw := e.call(t, "POST", "/api/auth/register", "", map[string]string{"name": name, "email": email, "password": password})
	if status != http.StatusCreated {
		t.Fatalf("register %s: %d %s", email, status, raw)
	}
	return asMap(t, raw)["token"].(string)
}

func (e *env) addTodo(t *testing.T, token, body string) string {
	t.Helper()
	status, raw := e.call(t, "POST", "/api/todos", token, map[string]string{"body": body})
	if status != http.StatusCreated {
		t.Fatalf("create todo: %d %s", status, raw)
	}
	return asMap(t, raw)["_id"].(string)
}

// ------------------------------------------------------------------ registration

func TestRegisterCreatesAccountSignsInAndSendsWelcomeEmail(t *testing.T) {
	e := newEnv(t)

	status, raw := e.call(t, "POST", "/api/auth/register", "", map[string]string{
		"name": "Jane Doe", "email": "  Jane@Example.COM ", "password": "Passw0rd!",
	})
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", status, raw)
	}
	body := asMap(t, raw)
	user := body["user"].(map[string]interface{})
	if user["email"] != "jane@example.com" || user["name"] != "Jane Doe" {
		t.Fatalf("e-mail must be normalised: %v", user)
	}
	if _, leaked := user["password"]; leaked {
		t.Fatal("password must never be returned")
	}
	if strings.Contains(string(raw), "password_hash") || strings.Contains(string(raw), "$2") {
		t.Fatalf("password hash leaked: %s", raw)
	}

	// the returned JWT works immediately
	status, raw = e.call(t, "GET", "/api/auth/me", body["token"].(string), nil)
	if status != http.StatusOK || asMap(t, raw)["user"].(map[string]interface{})["email"] != "jane@example.com" {
		t.Fatalf("/me failed: %d %s", status, raw)
	}

	// welcome e-mail
	msg := e.mailer.last(t)
	if msg.To != "jane@example.com" || !strings.Contains(msg.Subject, "Welcome") || !strings.Contains(msg.HTML, "Jane Doe") {
		t.Fatalf("unexpected welcome e-mail: %+v", msg)
	}
}

func TestRegisterValidation(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		name string
		body map[string]string
	}{
		{"missing name", map[string]string{"email": "a@b.com", "password": "Passw0rd!"}},
		{"name too long", map[string]string{"name": strings.Repeat("x", 81), "email": "a@b.com", "password": "Passw0rd!"}},
		{"invalid email", map[string]string{"name": "A", "email": "not-an-email", "password": "Passw0rd!"}},
		{"email with display name", map[string]string{"name": "A", "email": "Bob <bob@example.com>", "password": "Passw0rd!"}},
		{"email without tld", map[string]string{"name": "A", "email": "bob@localhost", "password": "Passw0rd!"}},
		{"short password", map[string]string{"name": "A", "email": "a@b.com", "password": "a1"}},
		{"password without digit", map[string]string{"name": "A", "email": "a@b.com", "password": "onlyletters"}},
		{"password too long", map[string]string{"name": "A", "email": "a@b.com", "password": strings.Repeat("a", 73) + "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, raw := e.call(t, "POST", "/api/auth/register", "", tc.body)
			if status != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", status, raw)
			}
			if asMap(t, raw)["error"] == nil {
				t.Fatalf("expected an error message: %s", raw)
			}
		})
	}
	if n := len(e.mailer.messages()); n != 0 {
		t.Fatalf("no e-mail may be sent for rejected registrations, got %d", n)
	}
}

func TestRegisterRejectsMalformedJSON(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader("{not json"))
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestRegisterDuplicateEmailIsCaseInsensitive(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")

	status, _ := e.call(t, "POST", "/api/auth/register", "", map[string]string{"name": "Other", "email": "JANE@example.com", "password": "Passw0rd!"})
	if status != http.StatusConflict {
		t.Fatalf("expected 409, got %d", status)
	}
}

func TestRegistrationSucceedsEvenWhenTheMailServerIsDown(t *testing.T) {
	e := newEnv(t)
	e.mailer.err = context.DeadlineExceeded

	status, _ := e.call(t, "POST", "/api/auth/register", "", map[string]string{"name": "Jane", "email": "jane@example.com", "password": "Passw0rd!"})
	if status != http.StatusCreated {
		t.Fatalf("a mail outage must not fail the sign-up, got %d", status)
	}
}

// ------------------------------------------------------------------ login

func TestLogin(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")

	status, raw := e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "Jane@Example.com", "password": "Passw0rd!"})
	if status != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", status, raw)
	}
	body := asMap(t, raw)
	if body["token"] == "" || body["expiresAt"] == nil {
		t.Fatalf("token missing: %s", raw)
	}
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")

	s1, wrongPassword := e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "jane@example.com", "password": "WrongPass1"})
	s2, unknownUser := e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "nobody@example.com", "password": "Passw0rd!"})
	s3, _ := e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "", "password": ""})

	if s1 != http.StatusUnauthorized || s2 != http.StatusUnauthorized || s3 != http.StatusUnauthorized {
		t.Fatalf("expected 401 for all, got %d %d %d", s1, s2, s3)
	}
	if string(wrongPassword) != string(unknownUser) {
		t.Fatalf("responses reveal whether the e-mail exists:\n%s\n%s", wrongPassword, unknownUser)
	}
}

// ------------------------------------------------------------------ JWT middleware

func TestProtectedRoutesRequireAValidToken(t *testing.T) {
	e := newEnv(t)
	token := e.register(t, "Jane", "jane@example.com", "Passw0rd!")
	id := e.addTodo(t, token, "x")

	routes := []struct{ method, path string }{
		{"GET", "/api/auth/me"},
		{"GET", "/api/todos"},
		{"POST", "/api/todos"},
		{"PATCH", "/api/todos/" + id},
		{"DELETE", "/api/todos/" + id},
	}
	for _, r := range routes {
		if status, _ := e.call(t, r.method, r.path, "", map[string]string{"body": "x"}); status != http.StatusUnauthorized {
			t.Errorf("%s %s without token: expected 401, got %d", r.method, r.path, status)
		}
		if status, _ := e.call(t, r.method, r.path, "garbage.token.value", map[string]string{"body": "x"}); status != http.StatusUnauthorized {
			t.Errorf("%s %s with garbage token: expected 401, got %d", r.method, r.path, status)
		}
	}
}

func TestExpiredTokenIsRejected(t *testing.T) {
	e := newEnv(t)
	token := e.register(t, "Jane", "jane@example.com", "Passw0rd!")
	claims, err := e.tokens.Verify(token)
	if err != nil {
		t.Fatal(err)
	}

	old := auth.NewTokenManager([]byte(testSecret), "test", time.Hour)
	old.SetClock(func() time.Time { return time.Now().Add(-3 * time.Hour) })
	expired, _, _ := old.Issue(claims.Subject, claims.Email, claims.TokenVersion)

	if status, _ := e.call(t, "GET", "/api/todos", expired, nil); status != http.StatusUnauthorized {
		t.Fatalf("expired token accepted: %d", status)
	}
}

func TestTokenOfADeletedOrUnknownUserIsRejected(t *testing.T) {
	e := newEnv(t)
	ghost, _, _ := e.tokens.Issue("64b7f0f0f0f0f0f0f0f0f0f0", "ghost@example.com", 0)
	if status, _ := e.call(t, "GET", "/api/todos", ghost, nil); status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", status)
	}
}

// ------------------------------------------------------------------ tasks are private to their owner

func TestEachUserOnlySeesTheirOwnTasks(t *testing.T) {
	e := newEnv(t)
	alice := e.register(t, "Alice", "alice@example.com", "Passw0rd!")
	bob := e.register(t, "Bob", "bob@example.com", "Passw0rd!")

	e.addTodo(t, alice, "alice: buy milk")
	e.addTodo(t, alice, "alice: call mom")
	e.addTodo(t, bob, "bob: write report")

	status, raw := e.call(t, "GET", "/api/todos", alice, nil)
	aliceTodos := asList(t, raw)
	if status != http.StatusOK || len(aliceTodos) != 2 {
		t.Fatalf("alice should see exactly her 2 tasks, got %d: %s", len(aliceTodos), raw)
	}
	for _, td := range aliceTodos {
		if !strings.HasPrefix(td["body"].(string), "alice:") {
			t.Fatalf("alice sees a foreign task: %v", td)
		}
	}

	_, raw = e.call(t, "GET", "/api/todos", bob, nil)
	bobTodos := asList(t, raw)
	if len(bobTodos) != 1 || bobTodos[0]["body"] != "bob: write report" {
		t.Fatalf("bob sees %v", bobTodos)
	}
	if _, leaked := bobTodos[0]["userId"]; leaked {
		t.Fatal("owner id must not be exposed in the API")
	}
}

func TestUsersCannotModifyOrDeleteEachOthersTasks(t *testing.T) {
	e := newEnv(t)
	alice := e.register(t, "Alice", "alice@example.com", "Passw0rd!")
	bob := e.register(t, "Bob", "bob@example.com", "Passw0rd!")
	aliceTask := e.addTodo(t, alice, "alice's private task")

	// 404 - the same answer as for a task that does not exist, so ids cannot be probed
	if status, _ := e.call(t, "PATCH", "/api/todos/"+aliceTask, bob, nil); status != http.StatusNotFound {
		t.Fatalf("bob completing alice's task: expected 404, got %d", status)
	}
	if status, _ := e.call(t, "DELETE", "/api/todos/"+aliceTask, bob, nil); status != http.StatusNotFound {
		t.Fatalf("bob deleting alice's task: expected 404, got %d", status)
	}

	// still there and still open
	_, raw := e.call(t, "GET", "/api/todos", alice, nil)
	list := asList(t, raw)
	if len(list) != 1 || list[0]["completed"] != false {
		t.Fatalf("alice's task was affected: %v", list)
	}

	// the owner can
	if status, _ := e.call(t, "PATCH", "/api/todos/"+aliceTask, alice, nil); status != http.StatusOK {
		t.Fatalf("owner update failed: %d", status)
	}
	if status, _ := e.call(t, "DELETE", "/api/todos/"+aliceTask, alice, nil); status != http.StatusOK {
		t.Fatalf("owner delete failed: %d", status)
	}
}

func TestOwnerCannotBeSetFromTheRequestBody(t *testing.T) {
	e := newEnv(t)
	alice := e.register(t, "Alice", "alice@example.com", "Passw0rd!")
	bob := e.register(t, "Bob", "bob@example.com", "Passw0rd!")

	// bob tries to plant a task into alice's list by sending an owner id
	_, raw := e.call(t, "GET", "/api/auth/me", alice, nil)
	aliceID := asMap(t, raw)["user"].(map[string]interface{})["id"].(string)
	e.call(t, "POST", "/api/todos", bob, map[string]string{"body": "planted", "userId": aliceID, "user_id": aliceID})

	_, raw = e.call(t, "GET", "/api/todos", alice, nil)
	if n := len(asList(t, raw)); n != 0 {
		t.Fatalf("a task was planted in alice's list (%d)", n)
	}
}

func TestTodoValidationAndLifecycle(t *testing.T) {
	e := newEnv(t)
	token := e.register(t, "Jane", "jane@example.com", "Passw0rd!")

	if status, _ := e.call(t, "POST", "/api/todos", token, map[string]string{"body": "   "}); status != http.StatusBadRequest {
		t.Fatalf("blank body: expected 400, got %d", status)
	}
	if status, _ := e.call(t, "POST", "/api/todos", token, map[string]string{"body": strings.Repeat("x", 501)}); status != http.StatusBadRequest {
		t.Fatalf("too long body: expected 400, got %d", status)
	}
	if status, _ := e.call(t, "PATCH", "/api/todos/not-an-id", token, nil); status != http.StatusBadRequest {
		t.Fatalf("invalid id: expected 400, got %d", status)
	}
	if status, _ := e.call(t, "DELETE", "/api/todos/64b7f0f0f0f0f0f0f0f0f0f0", token, nil); status != http.StatusNotFound {
		t.Fatalf("unknown id: expected 404, got %d", status)
	}

	id := e.addTodo(t, token, "  write tests  ")
	_, raw := e.call(t, "GET", "/api/todos", token, nil)
	list := asList(t, raw)
	if len(list) != 1 || list[0]["body"] != "write tests" || list[0]["completed"] != false || list[0]["_id"] != id {
		t.Fatalf("unexpected list: %v", list)
	}

	e.call(t, "PATCH", "/api/todos/"+id, token, nil)
	_, raw = e.call(t, "GET", "/api/todos", token, nil)
	if asList(t, raw)[0]["completed"] != true {
		t.Fatal("task not completed")
	}

	e.call(t, "DELETE", "/api/todos/"+id, token, nil)
	_, raw = e.call(t, "GET", "/api/todos", token, nil)
	if string(bytes.TrimSpace(raw)) != "[]" {
		t.Fatalf("an empty list must be [] (not null), got %s", raw)
	}
}

// ------------------------------------------------------------------ forgot / reset password

func TestForgotPasswordGivesTheSameAnswerForUnknownAddresses(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")
	before := len(e.mailer.messages())

	s1, known := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "jane@example.com"})
	s2, unknown := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "nobody@example.com"})
	s3, malformed := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "nonsense"})

	if s1 != http.StatusOK || s2 != http.StatusOK || s3 != http.StatusOK {
		t.Fatalf("expected 200 for all, got %d %d %d", s1, s2, s3)
	}
	if string(known) != string(unknown) || string(known) != string(malformed) {
		t.Fatalf("responses differ, which would reveal registered addresses:\n%s\n%s\n%s", known, unknown, malformed)
	}
	if got := len(e.mailer.messages()) - before; got != 1 {
		t.Fatalf("exactly one reset e-mail (for the existing account) expected, got %d", got)
	}
	if status, _ := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": ""}); status != http.StatusBadRequest {
		t.Fatalf("a missing e-mail should be a 400, got %d", status)
	}
}

func tokenFromEmail(t *testing.T, msg mailer.Message) string {
	t.Helper()
	link := mailer.ExtractLink(msg.Text)
	const marker = "/reset-password?token="
	i := strings.Index(link, marker)
	if i < 0 || !strings.HasPrefix(link, "http://app.test") {
		t.Fatalf("no reset link in e-mail: %q", msg.Text)
	}
	return link[i+len(marker):]
}

func TestForgotAndResetPasswordFlow(t *testing.T) {
	e := newEnv(t)
	oldJWT := e.register(t, "Jane", "jane@example.com", "OldPassw0rd")
	e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "jane@example.com"})

	msg := e.mailer.last(t)
	if msg.To != "jane@example.com" || !strings.Contains(msg.Subject, "Reset") {
		t.Fatalf("unexpected e-mail: %+v", msg)
	}
	token := tokenFromEmail(t, msg)

	// a weak password is rejected WITHOUT consuming the token
	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": token, "password": "weak"}); status != http.StatusBadRequest {
		t.Fatalf("weak password: expected 400, got %d", status)
	}
	// a wrong token is rejected
	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": "deadbeef", "password": "NewPassw0rd"}); status != http.StatusBadRequest {
		t.Fatalf("wrong token: expected 400, got %d", status)
	}

	status, raw := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": token, "password": "NewPassw0rd"})
	if status != http.StatusOK {
		t.Fatalf("reset failed: %d %s", status, raw)
	}

	// old password no longer works, the new one does
	if status, _ := e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "jane@example.com", "password": "OldPassw0rd"}); status != http.StatusUnauthorized {
		t.Fatalf("old password still works: %d", status)
	}
	status, raw = e.call(t, "POST", "/api/auth/login", "", map[string]string{"email": "jane@example.com", "password": "NewPassw0rd"})
	if status != http.StatusOK {
		t.Fatalf("new password rejected: %d %s", status, raw)
	}
	newJWT := asMap(t, raw)["token"].(string)

	// every session that existed before the reset is signed out; the new one works
	if status, _ := e.call(t, "GET", "/api/todos", oldJWT, nil); status != http.StatusUnauthorized {
		t.Fatalf("a JWT issued before the reset must be invalid, got %d", status)
	}
	if status, _ := e.call(t, "GET", "/api/todos", newJWT, nil); status != http.StatusOK {
		t.Fatalf("new JWT rejected: %d", status)
	}

	// single use
	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": token, "password": "AnotherPassw0rd"}); status != http.StatusBadRequest {
		t.Fatalf("reset token was reusable: %d", status)
	}

	// confirmation e-mail
	if last := e.mailer.last(t); !strings.Contains(last.Subject, "changed") {
		t.Fatalf("expected a 'password changed' e-mail, got %q", last.Subject)
	}
}

func TestRequestingANewResetLinkInvalidatesTheOldOne(t *testing.T) {
	e := newEnv(t)
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")

	e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "jane@example.com"})
	first := tokenFromEmail(t, e.mailer.last(t))
	e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "jane@example.com"})
	second := tokenFromEmail(t, e.mailer.last(t))

	if first == second {
		t.Fatal("each request must produce a new token")
	}
	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": first, "password": "NewPassw0rd"}); status != http.StatusBadRequest {
		t.Fatalf("the first link must no longer work, got %d", status)
	}
	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": second, "password": "NewPassw0rd"}); status != http.StatusOK {
		t.Fatalf("the latest link must work, got %d", status)
	}
}

func TestResetTokenExpires(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.ResetTokenTTL = 20 * time.Millisecond })
	e.register(t, "Jane", "jane@example.com", "Passw0rd!")
	e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "jane@example.com"})
	token := tokenFromEmail(t, e.mailer.last(t))

	time.Sleep(60 * time.Millisecond)

	if status, _ := e.call(t, "POST", "/api/auth/reset-password", "", map[string]string{"token": token, "password": "NewPassw0rd"}); status != http.StatusBadRequest {
		t.Fatalf("an expired token must be rejected, got %d", status)
	}
}

// ------------------------------------------------------------------ misc

func TestForgotPasswordIsRateLimited(t *testing.T) {
	e := newEnv(t, func(c *config.Config) { c.ForgotRateLimit = 2 })
	for i := 0; i < 2; i++ {
		if status, _ := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "a@example.com"}); status != http.StatusOK {
			t.Fatalf("request %d: expected 200, got %d", i+1, status)
		}
	}
	if status, _ := e.call(t, "POST", "/api/auth/forgot-password", "", map[string]string{"email": "a@example.com"}); status != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on the 3rd request, got %d", status)
	}
}

func TestHealthAndSecurityHeaders(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := e.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("status %d, headers %v", resp.StatusCode, resp.Header)
	}

	resp, _ = e.app.Test(httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(`{}`)), -1)
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("auth responses must not be cached")
	}
}

func TestCORSAllowsTheAuthorizationHeader(t *testing.T) {
	e := newEnv(t)
	req := httptest.NewRequest("OPTIONS", "/api/todos", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	resp, err := e.app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(resp.Header.Get("Access-Control-Allow-Headers")), "authorization") {
		t.Fatalf("CORS must allow the Authorization header, got %q", resp.Header.Get("Access-Control-Allow-Headers"))
	}
}
