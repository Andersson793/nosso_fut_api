package routers

import (
	"github.com/gofiber/fiber/v2"
)

func GetComments(c *fiber.Ctx) error {
	var comments []Comment

	db.Where("league = ?", c.Params("league", "71")).Find(&comments)

	return c.JSON(comments)
}
