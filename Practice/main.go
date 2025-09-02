package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

type Cookie struct {
	Name        string    `json:"name"`
	Value       string    `json:"value"`
	Path        string    `json:"path"`
	Domain      string    `json:"domain"`
	MaxAge      int       `json:"max_age"`
	Expires     time.Time `json:"expires"`
	Secure      bool      `json:"secure"`
	HTTPOnly    bool      `json:"http_only"`
	SameSite    string    `json:"same_site"`
	SessionOnly bool      `json:"session_only"`
}

func main() {
	app := fiber.New()

	app.Get("/set-cookie", func(ctx *fiber.Ctx) error {
		fmt.Println(" /set-cookie endpoint hit")

		myCookie := Cookie{
			Name:     "user_id",
			Value:    "12345",
			Path:     "/",
			Domain:   "localhost",
			MaxAge:   86400,
			Expires:  time.Now().Add(24 * time.Hour),
			Secure:   false,
			HTTPOnly: true,
			SameSite: "Lax",
		}

		c := new(fiber.Cookie)
		c.Name = myCookie.Name
		c.Value = myCookie.Value
		c.Path = myCookie.Path
		c.Domain = myCookie.Domain
		c.Expires = myCookie.Expires
		c.Secure = myCookie.Secure
		c.HTTPOnly = myCookie.HTTPOnly

		ctx.Cookie(c)
		return ctx.SendString("✅ Cookie set successfully!")
	})

	app.Get("/get-cookie", func(ctx *fiber.Ctx) error {
		fmt.Println(" /get-cookie endpoint hit")
		val := ctx.Cookies("user_id")
		return ctx.SendString("🍪 Cookie value: " + val)
	})

	
	fmt.Println(" Starting server on http://localhost:3000")

if err := app.Listen(":1234"); err != nil {
    fmt.Println(" Error starting server:", err)
}
}
