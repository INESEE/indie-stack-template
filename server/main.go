package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	db := initDB()
	defer db.Close()
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is not set")
	}
	r := gin.Default()

	r.GET("/api/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"data": "Hello from Go backend"})
	})

	r.GET("/api/db-check", func(c *gin.Context) {
		var now time.Time
		err := db.QueryRow(context.Background(), "select now()").Scan(&now)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"db_time": now})
	})
	r.POST("/api/users", createUser(db))
	r.POST("/api/login", loginUser(db, jwtSecret))
	auth := r.Group("/api")
	auth.Use(jwtAuth(jwtSecret))

	auth.GET("/users", listUsers(db))
	auth.GET("/me", func(c *gin.Context) {
		claims := c.MustGet("claims").(jwt.MapClaims)

		c.JSON(http.StatusOK, gin.H{
			"user_id":  claims["sub"],
			"username": claims["username"],
			"level":    claims["level"],
		})
	})

	r.Run(":8080")
}

func initDB() *pgxpool.Pool {
	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "disable"
	}

	dsn := "postgres://" +
		os.Getenv("DB_USER") + ":" +
		os.Getenv("DB_PASSWORD") + "@" +
		os.Getenv("DB_HOST") + ":" +
		os.Getenv("DB_PORT") + "/" +
		os.Getenv("DB_NAME") +
		"?sslmode=" + sslMode

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	if maxConnsStr := os.Getenv("DB_MAX_CONNS"); maxConnsStr != "" {
		if maxConns, err := strconv.ParseInt(maxConnsStr, 10, 32); err == nil && maxConns > 0 {
			cfg.MaxConns = int32(maxConns)
		} else if err != nil {
			log.Printf("invalid DB_MAX_CONNS=%s: %v", maxConnsStr, err)
		}
	}

	if minConnsStr := os.Getenv("DB_MIN_CONNS"); minConnsStr != "" {
		if minConns, err := strconv.ParseInt(minConnsStr, 10, 32); err == nil && minConns >= 0 {
			cfg.MinConns = int32(minConns)
		} else if err != nil {
			log.Printf("invalid DB_MIN_CONNS=%s: %v", minConnsStr, err)
		}
	}

	if lifetimeStr := os.Getenv("DB_MAX_CONN_LIFETIME"); lifetimeStr != "" {
		if lifetime, err := time.ParseDuration(lifetimeStr); err == nil {
			cfg.MaxConnLifetime = lifetime
		} else {
			log.Printf("invalid DB_MAX_CONN_LIFETIME=%s: %v", lifetimeStr, err)
		}
	}

	db, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		panic(err)
	}

	return db
}

func createUser(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			Email    string `json:"email"`
			Level    int    `json:"level"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.Level == 0 {
			req.Level = 1
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "password hash failed"})
			return
		}

		_, err = db.Exec(
			context.Background(),
			`INSERT INTO users (username, password_hash, email, level)
			 VALUES ($1, $2, $3, $4)`,
			req.Username,
			string(hash),
			req.Email,
			req.Level,
		)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "user created"})
	}
}

func listUsers(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(
			context.Background(),
			`SELECT id, username, email, level, created_at FROM users`,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var users []gin.H
		for rows.Next() {
			var (
				id        string
				username  string
				email     string
				level     int
				createdAt time.Time
			)
			rows.Scan(&id, &username, &email, &level, &createdAt)
			users = append(users, gin.H{
				"id":         id,
				"username":   username,
				"email":      email,
				"level":      level,
				"created_at": createdAt,
			})
		}

		c.JSON(http.StatusOK, users)
	}
}



func loginUser(db *pgxpool.Pool, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}

		var (
			id           string
			passwordHash string
			level        int
		)

		err := db.QueryRow(
			context.Background(),
			`SELECT id, password_hash, level FROM users WHERE username = $1`,
			req.Username,
		).Scan(&id, &passwordHash, &level)

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}

		claims := jwt.MapClaims{
			"sub":      id,
			"username": req.Username,
			"level":    level,
			"iat":      time.Now().Unix(),
			"exp":      time.Now().Add(24 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		signed, err := token.SignedString([]byte(jwtSecret))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "token generation failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"access_token": signed,
			"token_type":   "Bearer",
		})
	}
}



func jwtAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
			return
		}

		// 把 claims 放进 context，供后续 handler 使用
		c.Set("claims", claims)
		c.Next()
	}
}


