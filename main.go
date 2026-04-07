package main

import (
	"finance-backend/config"
	"finance-backend/routes"
	"finance-backend/utils"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading environment variables from system")
	}

	// Establish MongoDB connection
	config.Connect()

	// Initialise Echo
	e := echo.New()
	e.HideBanner = true

	//  Global middleware 
	e.Use(middleware.Logger())  
	e.Use(middleware.Recover())  
	e.Use(middleware.CORS())     
	e.Use(middleware.RequestID()) 

	//  Custom validator 
	e.Validator = utils.NewValidator()

	//  Custom error handler 
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		code := http.StatusInternalServerError
		message := "internal server error"

		if he, ok := err.(*echo.HTTPError); ok {
			code = he.Code
			if m, ok := he.Message.(string); ok {
				message = m
			}
		}

		_ = c.JSON(code, map[string]interface{}{
			"success": false,
			"error":   message,
		})
	}

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":  "ok",
			"service": "finance-backend",
		})
	})

	//  Register all application routes 
	routes.Register(e)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}
}
