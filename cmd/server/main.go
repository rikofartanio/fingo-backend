package main

import (
    "log"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
    "fingo/internal/database"
    "fingo/internal/routes"
)

func main() {
    // Load environment
    if err := godotenv.Load(); err != nil {
        log.Printf(".env not found or failed to load: %v", err)
    }

    // Initialize DB
    database.InitDB()

    // Setup router
    r := gin.Default()
    routes.SetupRoutes(r)

    // Run server
    log.Print("Starting server on :8080")
    if err := r.Run(":8080"); err != nil {
        log.Fatalf("Server failed to start: %v", err)
    }
}
