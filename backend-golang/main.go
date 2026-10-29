package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/auth"
	"github.com/burakorkmez/react-go-tutorial/internal/config"
	"github.com/burakorkmez/react-go-tutorial/internal/handlers"
	"github.com/burakorkmez/react-go-tutorial/internal/mailer"
	"github.com/burakorkmez/react-go-tutorial/internal/store"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// A local .env file is optional (docker compose / production inject real environment variables).
	if os.Getenv("ENV") != "production" {
		if err := godotenv.Load(".env"); err != nil {
			log.Println(".env file not found, using environment variables")
		}
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	var (
		users    store.UserStore
		todos    store.TodoStore
		ping     func(context.Context) error
		shutdown = func() {}
	)

	switch cfg.Store {
	case "memory":
		log.Println("WARNING: using the in-memory store - data is lost on restart (local experiments only)")
		users, todos = store.NewMemoryUsers(), store.NewMemoryTodos()
	default:
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.MongoURI))
		if err != nil {
			cancel()
			log.Fatalf("mongodb connect: %v", err)
		}
		if err := client.Ping(ctx, nil); err != nil {
			cancel()
			log.Fatalf("mongodb ping: %v", err)
		}
		mongoUsers, mongoTodos, err := store.NewMongo(ctx, client.Database(cfg.MongoDB))
		cancel()
		if err != nil {
			log.Fatalf("mongodb indexes: %v", err)
		}
		log.Println("connected to MongoDB, database:", cfg.MongoDB)

		users, todos = mongoUsers, mongoTodos
		ping = func(ctx context.Context) error { return client.Ping(ctx, nil) }
		shutdown = func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = client.Disconnect(ctx)
		}
	}

	if cfg.SMTP.User == "" || cfg.SMTP.Pass == "" {
		log.Println("WARNING: SMTP_USER / SMTP_PASS are not set - welcome and password reset e-mails cannot be delivered through Gmail")
	}

	app, err := handlers.NewApp(handlers.Deps{
		Config: cfg,
		Users:  users,
		Todos:  todos,
		Mailer: &mailer.SMTPMailer{Host: cfg.SMTP.Host, Port: cfg.SMTP.Port, User: cfg.SMTP.User, Pass: cfg.SMTP.Pass, From: cfg.SMTP.From},
		Tokens: auth.NewTokenManager([]byte(cfg.JWTSecret), cfg.JWTIssuer, cfg.JWTTTL),
		Ping:   ping,
	})
	if err != nil {
		log.Fatalf("app: %v", err)
	}

	go func() {
		if err := app.Listen("0.0.0.0:" + cfg.Port); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()
	log.Printf("listening on :%s (env=%s, store=%s)", cfg.Port, cfg.Env, cfg.Store)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("shutdown: %v", err)
	}
	shutdown()
}
