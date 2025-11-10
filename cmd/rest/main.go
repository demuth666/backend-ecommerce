package main

import (
	"go-grpc-ecommerce-be/internal/handler"
	"log"
	"mime"
	"os"
	"path"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func handleGetFileName(c *fiber.Ctx) error {
	fileName := c.Params("fileName")
	filePath := path.Join("storage", "products", fileName)
	if _, err := os.Stat(filePath); err != nil {
		if os.IsNotExist(err) {
			return c.Status(fiber.StatusNotFound).SendString("file not found")
		}

		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).SendString("internal server error")
	}
	file, err := os.Open(filePath)
	if err != nil {
		log.Println(err)
		return c.Status(fiber.StatusInternalServerError).SendString("internal server error")
	}

	ext := path.Ext(filePath)
	mimeType := mime.TypeByExtension(ext)

	c.Set("Content-Type", mimeType)
	return c.SendStream(file)
}

func main() {
	app := fiber.New()

	app.Use(cors.New())

	app.Get("/storage/products/:fileName", handleGetFileName)
	app.Post("/product/upload", handler.UploadProductImageHandler)

	err := app.Listen(":3000")
	if err != nil {
		return
	}
}
