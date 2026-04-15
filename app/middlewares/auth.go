package middlewares

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/session"
)

func AuthRequired(store *session.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		log.Printf("[AuthRequired] Checking auth for path: %s\n", c.Path())

		sess, err := store.Get(c)
		if err != nil {
			log.Printf("[AuthRequired] Get session error: %v\n", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to get session",
			})
		}

		userID := sess.Get("user_id")
		log.Printf("[AuthRequired] userID=%v\n", userID)

		if userID == nil {
			log.Printf("[AuthRequired] Not authenticated, redirecting to /login\n")
			if c.Get("X-Inertia") == "true" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"component": "Login",
					"props": fiber.Map{
						"error": "Please login to continue",
					},
				})
			}
			return c.Redirect("/login")
		}

		c.Locals("user_id", userID)
		c.Locals("email", sess.Get("email"))
		c.Locals("role", sess.Get("role"))
		log.Printf("[AuthRequired] Auth successful, user_id=%v\n", userID)

		return c.Next()
	}
}

func AdminRequired(store *session.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		sess, err := store.Get(c)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to get session",
			})
		}

		userID := sess.Get("user_id")
		if userID == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Not authenticated",
			})
		}

		role := sess.Get("role")
		if role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Admin access required",
			})
		}

		c.Locals("user_id", userID)
		c.Locals("email", sess.Get("email"))
		c.Locals("role", role)

		return c.Next()
	}
}

func Guest(store *session.Store) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.Next()
	}
}

func CORS() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Inertia, X-Inertia-Version, X-Requested-With")
		c.Set("Access-Control-Allow-Credentials", "true")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Next()
		return nil
	}
}
