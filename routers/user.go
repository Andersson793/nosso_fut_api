package routers

import "github.com/gofiber/fiber/v2"

func FindUser(c *fiber.Ctx) error {
	var user User

	db.Where("id = ?", c.Params("id")).Find(&user).Scan(&user)

	return c.JSON(&user)
}
