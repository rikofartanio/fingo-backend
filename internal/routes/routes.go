package routes

import (
	"github.com/gin-gonic/gin"
	"fingo/internal/handlers"
	"fingo/internal/middleware"
	"fingo/internal/services"
)

func SetupRoutes(r *gin.Engine) {
	// Initialize services
	userSvc := services.NewUserService()
	accountSvc := services.NewAccountService()
	transactionSvc := services.NewTransactionService()
	authSvc := services.NewAuthService()

	// Initialize handlers
	userHandler := handlers.NewUserHandlerWithAuth(userSvc, authSvc)
	accountHandler := handlers.NewAccountHandler(accountSvc)
	transactionHandler := handlers.NewTransactionHandler(transactionSvc)

	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	// API v1 routes
	v1 := r.Group("/api/v1")

	// Public routes
	auth := v1.Group("/auth")
	{
		auth.POST("/register", userHandler.Register)
		auth.POST("/login", userHandler.Login)
	}

	// Protected routes
	api := v1.Group("")
	api.Use(middleware.JWTAuth(authSvc))
	{
		// User routes
		users := api.Group("/users")
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.PUT("/password", userHandler.UpdatePassword)
		}

		// Account routes
		accounts := api.Group("/accounts")
		{
			accounts.POST("", accountHandler.CreateAccount)
			accounts.GET("", accountHandler.GetAccounts)
			accounts.GET("/:id", accountHandler.GetAccount)
			accounts.GET("/:id/balance", accountHandler.GetBalance)
			accounts.PUT("/:id", accountHandler.UpdateAccount)
			accounts.DELETE("/:id", accountHandler.DeleteAccount)
		}

		// Transaction routes
		transactions := api.Group("/transactions")
		{
			transactions.GET("", transactionHandler.GetTransactions)
			transactions.GET("/:id", transactionHandler.GetTransaction)
			transactions.POST("/deposit", transactionHandler.CreateDeposit)
			transactions.POST("/transfer", transactionHandler.CreateTransfer)
		}
	}
}
