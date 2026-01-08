package database

import (
	"fmt"
	"log"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"fingo/internal/models" // Updated import path
)

var DB *gorm.DB

func InitDB() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// If the error indicates the database does not exist, try to create it using the postgres default DB
		if strings.Contains(err.Error(), "does not exist") || strings.Contains(err.Error(), "3D000") {
			log.Printf("Target database %s does not exist; attempting to create it...", os.Getenv("DB_NAME"))

			adminDSN := fmt.Sprintf(
				"host=%s user=%s password=%s dbname=postgres port=%s sslmode=disable",
				os.Getenv("DB_HOST"),
				os.Getenv("DB_USER"),
				os.Getenv("DB_PASSWORD"),
				os.Getenv("DB_PORT"),
			)

			adminDB, adminErr := gorm.Open(postgres.Open(adminDSN), &gorm.Config{})
			if adminErr != nil {
				log.Fatalf("Failed to connect to admin database to create target DB: %v", adminErr)
			}

			// Create database (note: requires sufficient privileges)
			createSQL := fmt.Sprintf("CREATE DATABASE %s;", os.Getenv("DB_NAME"))
			if execErr := adminDB.Exec(createSQL).Error; execErr != nil {
				log.Fatalf("Failed to create database %s: %v", os.Getenv("DB_NAME"), execErr)
			}

			// Try connecting again to the newly created database
			db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
			if err != nil {
				log.Fatalf("Failed to connect to database after creating it: %v", err)
			}

		} else {
			log.Fatalf("Failed to connect to database: %v", err)
		}
	}

	DB = db
	log.Println("Database connection established")

	// Drop existing tables in development mode
	if os.Getenv("GO_ENV") != "production" {
		err = db.Migrator().DropTable(&models.Transaction{}, &models.Account{}, &models.User{})
		if err != nil {
			log.Printf("Warning: Failed to drop tables: %v", err)
		}
	}

	// Auto Migrate the schemas
	err = db.AutoMigrate(&models.User{}, &models.Account{}, &models.Transaction{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	log.Println("Database migration completed")
}