package routes

import (
	"finance-backend/handlers"
	appMiddleware "finance-backend/middleware"
	"finance-backend/models"

	"github.com/labstack/echo/v4"
)

func Register(e *echo.Echo) {
	authHandler := handlers.NewAuthHandler()
	userHandler := handlers.NewUserHandler()
	txHandler := handlers.NewTransactionHandler()
	dashHandler := handlers.NewDashboardHandler()

	api := e.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)

	protected := api.Group("", appMiddleware.JWTMiddleware)

	users := protected.Group("/users",
		appMiddleware.RequireRoles(models.RoleAdmin),
	)
	users.GET("", userHandler.GetAll)
	users.PATCH("/:id/role", userHandler.UpdateRole)
	users.PATCH("/:id/status", userHandler.UpdateStatus)


	tx := protected.Group("/transactions")
	tx.GET("", txHandler.GetAll)
	tx.GET("/:id", txHandler.GetByID)
	tx.POST("", txHandler.Create,
		appMiddleware.RequireRoles(models.RoleAdmin),
	)
	tx.PUT("/:id", txHandler.Update,
		appMiddleware.RequireRoles(models.RoleAdmin),
	)
	tx.DELETE("/:id", txHandler.Delete,
		appMiddleware.RequireRoles(models.RoleAdmin),
	)

	dash := protected.Group("/dashboard")

	dash.GET("/summary", dashHandler.GetSummary)
	dash.GET("/recent", dashHandler.GetRecentActivity)

	dash.GET("/trends", dashHandler.GetMonthlyTrends,
		appMiddleware.RequireRoles(models.RoleAnalyst, models.RoleAdmin),
	)
	dash.GET("/categories", dashHandler.GetCategoryTotals,
		appMiddleware.RequireRoles(models.RoleAnalyst, models.RoleAdmin),
	)
}
