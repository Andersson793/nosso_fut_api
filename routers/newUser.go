package routers

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm/clause"
)

func NewUser(c *fiber.Ctx) error {

	var user User
	var status int

	err = c.BodyParser(&user)

	if err != nil {
		status = 403
		fmt.Println(err.Error())
	}

	err = db.Model(User{}).Create(map[string]any{
		"id":         uuid.New(),
		"name":       user.Name,
		"email":      user.Email,
		"password":   clause.Expr{SQL: "crypt(?, gen_salt('bf'))", Vars: []any{user.Password}},
		"pro":        user.Pro,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}).Error

	if err != nil {
		status = 403
		fmt.Println(err.Error())
	}

	return c.SendStatus(status)
}
