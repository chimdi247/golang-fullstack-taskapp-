package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/burakorkmez/react-go-tutorial/internal/auth"
	"github.com/burakorkmez/react-go-tutorial/internal/mailer"
	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"github.com/burakorkmez/react-go-tutorial/internal/store"
	"github.com/gofiber/fiber/v2"
)

const (
	genericForgotMessage = "If an account exists for that e-mail address, a password reset link has been sent."
	invalidResetMessage  = "This password reset link is invalid or has expired. Please request a new one."
	maxNameRunes         = 80
)

type authResponse struct {
	Token     string            `json:"token"`
	ExpiresAt time.Time         `json:"expiresAt"`
	User      models.PublicUser `json:"user"`
}

// issue creates the JWT for a user and builds the response body.
func (h *Handler) issue(user *models.User) (authResponse, error) {
	token, expires, err := h.d.Tokens.Issue(user.ID.Hex(), user.Email, user.TokenVersion)
	if err != nil {
		return authResponse{}, err
	}
	return authResponse{Token: token, ExpiresAt: expires, User: user.Public()}, nil
}

// sendAsync delivers an e-mail in the background. A mail outage must never fail the request that triggered it;
// the error is logged for the operator.
func (h *Handler) sendAsync(build func() (mailer.Message, error)) {
	h.d.Async(func() {
		msg, err := build()
		if err != nil {
			h.d.Logger.Printf("mail: build failed: %v", err)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := h.d.Mailer.Send(ctx, msg); err != nil {
			h.d.Logger.Printf("mail: sending %q failed: %v", msg.Subject, err)
		}
	})
}

// Register creates an account, e-mails a welcome message and signs the user in.
//
// POST /api/auth/register  {name, email, password}
func (h *Handler) Register(c *fiber.Ctx) error {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid JSON body")
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return fail(c, fiber.StatusBadRequest, "Name is required (max 80 characters)")
	}
	email, ok := normalizeEmail(req.Email)
	if !ok {
		return fail(c, fiber.StatusBadRequest, "A valid e-mail address is required")
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}

	hash, err := auth.HashPassword(req.Password, h.d.Config.BcryptCost)
	if err != nil {
		return err
	}
	user := &models.User{Name: name, Email: email, PasswordHash: hash}
	if err := h.d.Users.Create(c.UserContext(), user); err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			return fail(c, fiber.StatusConflict, "An account with this e-mail address already exists")
		}
		return err
	}

	resp, err := h.issue(user)
	if err != nil {
		return err
	}

	appURL := h.d.Config.AppURL
	h.sendAsync(func() (mailer.Message, error) { return mailer.Welcome(user.Name, user.Email, appURL) })

	return c.Status(fiber.StatusCreated).JSON(resp)
}

// Login verifies the credentials and returns a JWT.
//
// POST /api/auth/login  {email, password}
func (h *Handler) Login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid JSON body")
	}
	const invalid = "Invalid e-mail or password"

	email, ok := normalizeEmail(req.Email)
	if !ok || req.Password == "" {
		return fail(c, fiber.StatusUnauthorized, invalid)
	}

	user, err := h.d.Users.FindByEmail(c.UserContext(), email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			auth.CheckPassword(h.dummyHash, req.Password) // equalise timing with the "wrong password" path
			return fail(c, fiber.StatusUnauthorized, invalid)
		}
		return err
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		return fail(c, fiber.StatusUnauthorized, invalid)
	}

	resp, err := h.issue(user)
	if err != nil {
		return err
	}
	return c.JSON(resp)
}

// ForgotPassword e-mails a single-use reset link. The response is identical whether or not the address has an
// account, so the endpoint cannot be used to find out who is registered.
//
// POST /api/auth/forgot-password  {email}
func (h *Handler) ForgotPassword(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(c.Body(), &req); err != nil || strings.TrimSpace(req.Email) == "" {
		return fail(c, fiber.StatusBadRequest, "E-mail address is required")
	}
	generic := fiber.Map{"message": genericForgotMessage}

	email, ok := normalizeEmail(req.Email)
	if !ok {
		return c.JSON(generic)
	}
	user, err := h.d.Users.FindByEmail(c.UserContext(), email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.JSON(generic)
		}
		return err
	}

	token, tokenHash, err := auth.NewResetToken()
	if err != nil {
		return err
	}
	ttl := h.d.Config.ResetTokenTTL
	if err := h.d.Users.SetResetToken(c.UserContext(), user.ID.Hex(), tokenHash, time.Now().Add(ttl)); err != nil {
		return err
	}

	link := h.d.Config.AppURL + "/reset-password?token=" + token
	h.sendAsync(func() (mailer.Message, error) { return mailer.PasswordReset(user.Name, user.Email, link, ttl) })

	return c.JSON(generic)
}

// ResetPassword sets a new password from a reset token. The token is single use, expires, and the password change
// invalidates every JWT issued before it.
//
// POST /api/auth/reset-password  {token, password}
func (h *Handler) ResetPassword(c *fiber.Ctx) error {
	var req struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid JSON body")
	}
	token := strings.TrimSpace(req.Token)
	if token == "" {
		return fail(c, fiber.StatusBadRequest, invalidResetMessage)
	}
	// validate the password first so a typo does not burn the single-use token
	if err := auth.ValidatePassword(req.Password); err != nil {
		return fail(c, fiber.StatusBadRequest, err.Error())
	}

	user, err := h.d.Users.FindByResetToken(c.UserContext(), auth.HashResetToken(token), time.Now())
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fail(c, fiber.StatusBadRequest, invalidResetMessage)
		}
		return err
	}

	hash, err := auth.HashPassword(req.Password, h.d.Config.BcryptCost)
	if err != nil {
		return err
	}
	if err := h.d.Users.UpdatePassword(c.UserContext(), user.ID.Hex(), hash); err != nil {
		return err
	}

	h.sendAsync(func() (mailer.Message, error) { return mailer.PasswordChanged(user.Name, user.Email) })

	return c.JSON(fiber.Map{"message": "Your password has been updated. You can now sign in."})
}

// Me returns the authenticated user.
//
// GET /api/auth/me
func (h *Handler) Me(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"user": currentUser(c).Public()})
}

// RequireAuth validates the "Authorization: Bearer <jwt>" header and loads the user into the request context.
// A token is rejected when its signature/expiry is invalid, the user no longer exists, or the user's
// TokenVersion changed (password reset) since it was issued.
func (h *Handler) RequireAuth(c *fiber.Ctx) error {
	unauthorized := func() error {
		c.Set("WWW-Authenticate", "Bearer")
		return fail(c, fiber.StatusUnauthorized, "Authentication required: missing, invalid or expired token")
	}

	header := c.Get("Authorization")
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return unauthorized()
	}
	claims, err := h.d.Tokens.Verify(strings.TrimSpace(header[len(prefix):]))
	if err != nil {
		return unauthorized()
	}

	user, err := h.d.Users.FindByID(c.UserContext(), claims.Subject)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return unauthorized()
		}
		return err
	}
	if user.TokenVersion != claims.TokenVersion {
		return unauthorized()
	}

	c.Locals(userKey, user)
	return c.Next()
}

const userKey = "user"

func currentUser(c *fiber.Ctx) *models.User {
	return c.Locals(userKey).(*models.User)
}
