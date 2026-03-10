package main

import (
	"context"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	
	"github.com/jcasu/not-twitter/internal/adapter/auth"
	"github.com/jcasu/not-twitter/internal/adapter/handler"
	"github.com/jcasu/not-twitter/internal/adapter/repository"
	"github.com/jcasu/not-twitter/internal/app"
)

func main() {
	// Connect to database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/not_twitter?sslmode=disable"
	}
	
	pool, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("Unable to ping database: %v", err)
	}
	log.Println("Connected to PostgreSQL successfully.")

	// Create tables if they do not exist
	initSchema(pool)

	// Dependency Injection Setup
	signingSecret := os.Getenv("JWT_SECRET")
	if signingSecret == "" {
		signingSecret = "supersecret_default_key"
	}

	userRepo := repository.NewUserRepository(pool)
	tokenGen := auth.NewJWTGenerator(signingSecret)
	userService := app.NewUserService(userRepo, tokenGen)
	userHandler := handler.NewUserHandler(userService)

	tweetRepo := repository.NewTweetRepository(pool)
	tweetService := app.NewTweetService(tweetRepo)
	tweetHandler := handler.NewTweetHandler(tweetService)

	// Initialize Gin router
	r := gin.Default()
	r.Use(corsMiddleware())

	// API Routes (Public)
	api := r.Group("/api")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "message": "Backend is running smoothly!"})
		})

		// Users
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)
	}

	// API Routes (Protected)
	protected := r.Group("/api")
	protected.Use(handler.AuthMiddleware(signingSecret))
	{
		// Tweets
		protected.POST("/tweets", tweetHandler.Create)
		protected.GET("/tweets", tweetHandler.GetGlobalFeed)
		protected.GET("/tweets/following", tweetHandler.GetFollowingFeed)
		protected.POST("/tweets/:id/like", tweetHandler.ToggleLike)
	}

	log.Println("Starting server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func initSchema(db *pgxpool.Pool) {
	query1 := `
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		username VARCHAR(50) UNIQUE NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := db.Exec(context.Background(), query1)
	if err != nil {
		log.Fatalf("Failed to initialize database schema for users: %v", err)
	}

	query2 := `
	CREATE TABLE IF NOT EXISTS tweets (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		parent_id UUID REFERENCES tweets(id) ON DELETE CASCADE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err = db.Exec(context.Background(), query2)
	if err != nil {
		log.Fatalf("Failed to initialize database schema for tweets: %v", err)
	}

	query3 := `
	CREATE TABLE IF NOT EXISTS follows (
		follower_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		following_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (follower_id, following_id)
	);
	`
	_, err = db.Exec(context.Background(), query3)
	if err != nil {
		log.Fatalf("Failed to initialize database schema for follows: %v", err)
	}

	query4 := `
	CREATE TABLE IF NOT EXISTS likes (
		user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		tweet_id UUID NOT NULL REFERENCES tweets(id) ON DELETE CASCADE,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (user_id, tweet_id)
	);
	`
	_, err = db.Exec(context.Background(), query4)
	if err != nil {
		log.Fatalf("Failed to initialize database schema for likes: %v", err)
	}

	log.Println("Database schema initialized.")
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
