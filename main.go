package main

import (
	"fmt"
	"strconv"
	"time"
	"log"
	"github.com/gofiber/fiber/v2"
)

type User struct {
	ID 			int			`json:"id"`
	Username	string		`json:"username"`
	Email		string		`json:"email"`
	Password	string		`json:"-"`
	CreatedAt	time.Time	`json:"created_at"`
	IsActive	bool		`json:"is_active"`
}

type CreateUserRequest struct {
	Username	string		`json:"username"`
	Email 		string		`json:"email"`
	Password 	string		`json:"password"`
}

type UpdateUserRequest struct {
	Username	*string		`json:"username,omitempty"`
	Email		*string		`json:"email,omitempty"`
	IsActive	*bool 		`json:"is_active,omitempty"`
}

var users []User
var nextID int = 1

func (u *User) Activate() {
	u.IsActive = true
}

func (u *User) Deactivate() {
	u.IsActive = false
}

func (u *User) GetSafeUser() User {
	return User{
		ID:			u.ID,
		Username:	u.Username,
		Email: 		u.Email,
		CreatedAt: 	u.CreatedAt,
		IsActive: 	u.IsActive,
	}
}

func findUserByID(id int) *User {
	for i := range users {
		if users[i].ID == id {
			return &users[i]
		}
	}
	return nil
}

func findUserIndex(id int) int {
	for i, user := range users {
		if user.ID == id {
			return i
		}
	}
	return -1
}

func getAllUsers(c *fiber.Ctx) error {
	var safeUsers []User
	for _, user := range users {
		safeUsers = append(safeUsers, user.GetSafeUser())
	}

	return c.JSON(fiber.Map{
		"status":	"success",
		"data":		safeUsers,
		"count":	len(safeUsers),
	})
}

func getUserByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":	"error",
			"message":	"Invalid user ID",
		})
	}

	user := findUserByID(id)
	if user == nil {
		return c.Status(404).JSON(fiber.Map{
			"status": 	"error",
			"message":	"User not found",
		})
	}

	return c.JSON(fiber.Map{
		"status":	"success",
		"data":		user.GetSafeUser(),
	})
}

func createUser(c *fiber.Ctx) error {
	var req CreateUserRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":	"error",
			"message":	"Username, email and password are required",
		})
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"status": 	"error",
			"message":	"Username, email, and password are required",
		})
	}

	newUser := User{
		ID:			nextID,
		Username: 	req.Username,
		Email:		req.Email,
		Password: 	req.Password,
		CreatedAt: 	time.Now(),
		IsActive: 	true,
	}

	users = append(users, newUser)
	nextID++

	return c.Status(201).JSON(fiber.Map{
		"status": 	"success",
		"message":	"User created succesfully",
		"data":		newUser.GetSafeUser(),
	})
}

func updateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status": 	"error",
			"message": 	"Invalid user ID",
		})
	}

	user := findUserByID(id)
	if user == nil {
		return c.Status(404).JSON(fiber.Map{
			"status":	"error",
			"message":	"Cannot parse JSON",
		})
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":  "error",
			"message": "Cannot parse JSON",
		})
	}

	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
		if *req.IsActive {
			user.Activate()
		}else{
			user.Deactivate()
		}
	}

	return c.JSON(fiber.Map{
		"status": 	"success",
		"message":	"User updated successfully",
		"data":		user.GetSafeUser(),
	})
}

func deleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":	"error",
			"message":	"Invalid user ID",
		})
	}

	index := findUserIndex(id)
	if index == -1 {
		return c.Status(404).JSON(fiber.Map{
			"status":	"error",
			"message":	"User not found",
		})
	}

	users = append(users[:index], users[index+1:]...)

	return c.JSON(fiber.Map{
		"status":	"success",
		"message":	"User deleted succesfully",
	})
}

func activateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":	"error",
			"message":	"Invalid user ID",
		})
	}

	user := findUserByID(id)
	if user == nil {
		return c.Status(404).JSON((fiber.Map{
			"status": "error",
			"message": "User not found",
		}))
	}
	user.Activate()

	return c.JSON(fiber.Map{
		"status": "success",
		"message": "User activated successfully",
		"data": user.GetSafeUser(),
	})
}

func deactivateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"status":	"error",
			"message":	"Invalid user ID",
		})
	}

	user := findUserByID(id)
	if user == nil {
		return c.Status(404).JSON((fiber.Map{
			"status": "error",
			"message": "User not found",
		}))
	}
	user.Deactivate()

	return c.JSON(fiber.Map{
		"status": "success",
		"message": "User activated successfully",
		"data": user.GetSafeUser(),
	})
}

func main() {
	app:= fiber.New(fiber.Config{
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return ctx.Status(code).JSON(fiber.Map{
				"status": "error",
				"message": err.Error(),
			})
			},
	})

	app.Get("/", func(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Welcome to the API 🚀, check /api/v1/health for status",
	})
})


	api := app.Group("/api/v1")

	users := api.Group("/users")
	users.Get("/", getAllUsers)
	users.Get("/:id", getUserByID)
	users.Post("/", createUser)
	users.Put("/:id", updateUser)
	users.Delete("/:id", deleteUser)
	users.Post("/:id/activate", activateUser)
	users.Post("/:id/deactivate", deactivateUser)

	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "success",
			"message": "Server is running",
			"timestamp": time.Now(),
		})
	})

	fmt.Println("Server starting on :3000")
	log.Fatal(app.Listen(":3000"))
}