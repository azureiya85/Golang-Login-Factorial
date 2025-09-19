package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type User struct {
	RealName string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	RealName string `json:"realname,omitempty"`
	Email    string `json:"email,omitempty"`
}

var (
	rdb *redis.Client
	ctx = context.Background()
)

func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	fmt.Println("Connected to Redis successfully!")
}

func hashPassword(password string) string {
	h := sha1.New()
	h.Write([]byte(password))
	return fmt.Sprintf("%x", h.Sum(nil))
}

func getUserFromRedis(username string) (*User, error) {
	key := fmt.Sprintf("login_%s", username)

	val, err := rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var user User
	err = json.Unmarshal([]byte(val), &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func setUserInRedis(username string, user User) error {
	key := fmt.Sprintf("login_%s", username)

	userData, err := json.Marshal(user)
	if err != nil {
		return err
	}

	return rdb.Set(ctx, key, userData, 0).Err()
}

func loginHandler(c *fiber.Ctx) error {
	var req LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(LoginResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(LoginResponse{
			Success: false,
			Message: "Username and password are required",
		})
	}

	user, err := getUserFromRedis(req.Username)
	if err != nil {
		if err == redis.Nil {
			return c.Status(401).JSON(LoginResponse{
				Success: false,
				Message: "Invalid username or password",
			})
		}
		return c.Status(500).JSON(LoginResponse{
			Success: false,
			Message: "Internal server error",
		})
	}

	hashedPassword := hashPassword(req.Password)
	if hashedPassword != user.Password {
		return c.Status(401).JSON(LoginResponse{
			Success: false,
			Message: "Invalid username or password",
		})
	}

	return c.JSON(LoginResponse{
		Success:  true,
		Message:  "Login successful",
		RealName: user.RealName,
		Email:    user.Email,
	})
}

func createSampleUser(c *fiber.Ctx) error {
	sampleUser := User{
		RealName: "Abeto Doni Sianturi",
		Email:    "adss@gmail.com",
		Password: hashPassword("password123"),
	}

	err := setUserInRedis("abeto", sampleUser)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create sample user",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Sample user created with username: abeto, password: password123",
	})
}

func getLoginKeys(c *fiber.Ctx) error {
	keys, err := rdb.Keys(ctx, "login_*").Result()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to get keys",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"keys":    keys,
	})
}

func main() {
	initRedis()

	app := fiber.New(fiber.Config{
		AppName: "Test Login",
	})

	app.Use(logger.New())
	app.Use(cors.New())

	app.Post("/login", loginHandler)

	app.Post("/create-sample", createSampleUser)
	app.Get("/keys", getLoginKeys)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Test Login is running!",
			"endpoints": []string{
				"POST /login - Login with username and password",
				"POST /create-sample - Create sample user for testing",
				"GET /keys - View all login keys (testing)",
			},
		})
	})

	log.Fatal(app.Listen(":3000"))
}
