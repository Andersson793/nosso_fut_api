package routers

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
)

func Standings(c *fiber.Ctx) error {

	var response fiber.Map

	agent := fiber.Get("https://api-football-v1.p.rapidapi.com/v3/standings?league=" + c.Params("league", "71") + "&season=" + c.Params("season", "2025"))

	agent.Add("x-rapidapi-host", "api-football-v1.p.rapidapi.com")
	agent.Add("x-rapidapi-key", "557a521b21msh8c4be3abcbf017dp18a397jsn51e9520e5515")

	status, body, err := agent.Bytes()

	if err != nil {
		fmt.Fprint(os.Stdout, "error: ", err)

	}

	json.Unmarshal(body, &response)

	c.SendStatus(status)

	return c.JSON(&response)
}
