// Package handlers contains the HTTP API: routing, middleware and request handlers.
package handlers

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/auth"
	"github.com/burakorkmez/react-go-tutorial/internal/config"
	"github.com/burakorkmez/react-go-tutorial/internal/mailer"
	"github.com/burakorkmez/react-go-tutorial/internal/store"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Deps are the collaborators of the HTTP layer.
type Deps struct {
	Config config.Config
	Users  store.UserStore
	Todos  store.TodoStore
	Mailer mailer.Mailer
	Tokens *auth.TokenManager
	// Async runs background work (sending e-mail). nil means "in a new goroutine"; tests pass a synchronous runner.
	Async func(func())
	// Ping checks the database for /api/health. Optional.
	Ping func(ctx context.Context) error
	// Logger defaults to the standard logger.
	Logger *log.Logger
}

// Handler holds the dependencies of every route handler.
type Handler struct {
	d         Deps
	dummyHash string // compared against when the e-mail is unknown, so login timing does not reveal which e-mails exist
}

// NewApp builds the Fiber application with all routes and middleware.
func NewApp(d Deps) (*fiber.App, error) {
	if d.Logger == nil {
		d.Logger = log.Default()
	}
	if d.Async == nil {
		d.Async = func(f func()) { go f() }
	}

	dummy, err := auth.HashPassword("not-a-real-password-1", d.Config.BcryptCost)
	if err != nil {
		return nil, err
	}
	h := &Handler{d: d, dummyHash: dummy}

	app := fiber.New(fiber.Config{
		AppName:               "taskapp-api",
		DisableStartupMessage: true,
		BodyLimit:             64 * 1024,
		ReadTimeout:           15 * time.Second,
		WriteTimeout:          30 * time.Second,
		// behind nginx the client address is in X-Forwarded-For (used by the rate limiter)
		ProxyHeader:  fiber.HeaderXForwardedFor,
		ErrorHandler: h.errorHandler,
	})

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{Format: "${time} ${status} ${method} ${path} ${latency} ${ip}\n", TimeFormat: "2006-01-02T15:04:05Z07:00"}))
	app.Use(securityHeaders)
	app.Use(cors.New(cors.Config{
		AllowOrigins: strings.Join(d.Config.FrontendOrigins, ","),
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
		AllowMethods: "GET,POST,PATCH,DELETE,OPTIONS",
	}))

	app.Get("/health", h.Health)

	api := app.Group("/api")
	api.Get("/health", h.Health)

	authRoutes := api.Group("/auth")
	authRoutes.Post("/register", rateLimit(d.Config.RegisterRateLimit), h.Register)
	authRoutes.Post("/login", rateLimit(d.Config.LoginRateLimit), h.Login)
	authRoutes.Post("/forgot-password", rateLimit(d.Config.ForgotRateLimit), h.ForgotPassword)
	authRoutes.Post("/reset-password", rateLimit(d.Config.LoginRateLimit), h.ResetPassword)
	authRoutes.Get("/me", h.RequireAuth, h.Me)

	// every task route requires a valid JWT; handlers only ever touch the caller's own tasks
	todos := api.Group("/todos", h.RequireAuth)
	todos.Get("/", h.ListTodos)
	todos.Post("/", h.CreateTodo)
	todos.Patch("/:id", h.UpdateTodo)
	todos.Delete("/:id", h.DeleteTodo)

	return app, nil
}

func securityHeaders(c *fiber.Ctx) error {
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("X-Frame-Options", "DENY")
	c.Set("Referrer-Policy", "no-referrer")
	if strings.HasPrefix(c.Path(), "/api/auth") {
		c.Set("Cache-Control", "no-store")
	}
	return c.Next()
}

// rateLimit limits requests per client IP and minute. max <= 0 disables it.
func rateLimit(max int) fiber.Handler {
	if max <= 0 {
		return func(c *fiber.Ctx) error { return c.Next() }
	}
	return limiter.New(limiter.Config{
		Max:          max,
		Expiration:   time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return fail(c, fiber.StatusTooManyRequests, "Too many requests, please try again in a minute")
		},
	})
}

func (h *Handler) errorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal server error"

	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		message = fe.Message
	}
	if code >= 500 {
		h.d.Logger.Printf("error: %s %s: %v", c.Method(), c.Path(), err)
	}
	return fail(c, code, message)
}

// fail writes {"error": message}, the shape the React client already expects.
func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": message})
}

// Health is the liveness / readiness probe.
func (h *Handler) Health(c *fiber.Ctx) error {
	if h.d.Ping != nil {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := h.d.Ping(ctx); err != nil {
			return fail(c, fiber.StatusServiceUnavailable, "database unavailable")
		}
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
