package main

import (
	"time"

	"nosso_fut/v1/jwt"
	"nosso_fut/v1/routers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
)

func main() {
	app := fiber.New()

	app.Use(cache.New(cache.Config{
		Expiration:   30 * time.Minute,
		CacheControl: true,
	}))

	api := app.Group("/v1", func(c *fiber.Ctx) error {

		var tokenString string = c.Cookies("token")

		var tokenValided, err = jwt.JwtValidator(tokenString)

		if !tokenValided {
			c.Redirect("/", 403)
			return c.SendString(err.Error())
		} else {
			return c.Next()
		}

	})

	app.Get("/login", routers.Login)

	api.Get("/standings", routers.Standings)
	api.Get("/user/:id", routers.FindUser)
	api.Get("/users", routers.GetUsers)
	api.Get("/comments/:league", routers.GetComments)

	api.Post("/user", routers.NewUser)

	app.Listen(":3000")

}

//71 Serie A
//72 Serie B
