package routers

import (
	"fmt"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

func Login(c *fiber.Ctx) error {

	godotenv.Load(".env.local", ".env")

	var user User

	var Login struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	c.BodyParser(&Login)

	err = db.Where("email = ? AND  password = crypt(?, password)", Login.Email, Login.Password).First(&user).Scan(&user).Error

	if err != nil {
		c.SendStatus(403)

		fmt.Println(err)
	}

	token := jwt.New(jwt.SigningMethodHS256)

	key := os.Getenv("JWT_KEY")

	tokeString, err := token.SignedString([]byte(key))

	if err != nil {
		fmt.Println(err)
	}

	cookie1 := new(fiber.Cookie)
	cookie2 := new(fiber.Cookie)
	cookie3 := new(fiber.Cookie)
	cookie4 := new(fiber.Cookie)

	dayDuration := 24 * time.Hour

	cookie1.Name = "id"
	cookie1.Value = user.ID.String()
	cookie1.MaxAge = int(dayDuration.Milliseconds())

	cookie2.Name = "name"
	cookie2.Value = user.Name
	cookie2.MaxAge = int(dayDuration.Milliseconds())

	cookie3.Name = "email"
	cookie3.Value = user.Email
	cookie3.MaxAge = int(dayDuration.Milliseconds())

	cookie3.Name = "token"
	cookie3.Value = tokeString
	cookie3.MaxAge = int(dayDuration.Milliseconds())

	c.Cookie(cookie1)
	c.Cookie(cookie2)
	c.Cookie(cookie3)
	c.Cookie(cookie4)

	return c.SendString(user.Name)
}
