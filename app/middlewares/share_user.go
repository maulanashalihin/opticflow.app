package middlewares

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

func ShareUser(store *session.Store, userService *services.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if userService == nil {
			return c.Next()
		}

		userID := c.Locals("user_id")
		if userID == nil {
			return c.Next()
		}

		user, err := userService.GetProfile(userID.(int64))
		if err != nil {
			log.Printf("[ShareUser] GetProfile error: %v\n", err)
			return c.Next()
		}

		c.Locals("user", user)

		return c.Next()
	}
}
