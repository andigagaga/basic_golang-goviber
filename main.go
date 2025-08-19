package main

import (
	"context"
	"log"
	"os"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL kosong. Isi di file .env")
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal("gagal konek DB:", err)
	}
	defer pool.Close()

	app := fiber.New()

	// Health check
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("OK") })

	// CREATE user
	app.Post("/users", func(c *fiber.Ctx) error {
		var in User
		if err := c.BodyParser(&in); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Body harus JSON")
		}
		if in.Name == "" || in.Email == "" {
			return fiber.NewError(fiber.StatusBadRequest, "name & email wajib")
		}
		err := pool.QueryRow(context.Background(),
			"INSERT INTO users(name,email) VALUES($1,$2) RETURNING id",
			in.Name, in.Email).Scan(&in.ID)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		return c.Status(fiber.StatusCreated).JSON(in)
	})

	// READ all users
	app.Get("/users", func(c *fiber.Ctx) error {
		rows, err := pool.Query(context.Background(),
			"SELECT id,name,email FROM users ORDER BY id")
		if err != nil {
			return fiber.ErrInternalServerError
		}
		defer rows.Close()

		out := []User{}
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
				return fiber.ErrInternalServerError
			}
			out = append(out, u)
		}
		return c.JSON(out)
	})

	// READ by id
	app.Get("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "id harus angka")
		}
		var u User
		err = pool.QueryRow(context.Background(),
			"SELECT id,name,email FROM users WHERE id=$1", id).
			Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			return fiber.ErrNotFound
		}
		return c.JSON(u)
	})

	// UPDATE by id
	app.Put("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "id harus angka")
		}
		var in User
		if err := c.BodyParser(&in); err != nil {
			return fiber.ErrBadRequest
		}
		cmd, err := pool.Exec(context.Background(),
			"UPDATE users SET name=$1, email=$2 WHERE id=$3",
			in.Name, in.Email, id)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		if cmd.RowsAffected() == 0 {
			return fiber.ErrNotFound
		}
		return c.JSON(fiber.Map{"updated": true})
	})

	// DELETE by id
	app.Delete("/users/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "id harus angka")
		}
		cmd, err := pool.Exec(context.Background(),
			"DELETE FROM users WHERE id=$1", id)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		if cmd.RowsAffected() == 0 {
			return fiber.ErrNotFound
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	log.Println("listening on :3000")
	log.Fatal(app.Listen(":3000"))
}
