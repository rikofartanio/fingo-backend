package handlers

import (
	"fingo/internal/dto"
	"fingo/internal/models"
	"fingo/internal/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
    userService *services.UserService
    authService *services.AuthService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
    return &UserHandler{
        userService: userService,
    }
}

// NewUserHandlerWithAuth creates a UserHandler with auth service
func NewUserHandlerWithAuth(userService *services.UserService, authService *services.AuthService) *UserHandler {
    return &UserHandler{userService: userService, authService: authService}
}

func (h *UserHandler) Register(c *gin.Context) {
    var req dto.RegisterUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user := &models.User{
        Email:    req.Email,
        Password: req.Password,
        FullName: req.FullName,
        Phone:    req.Phone,
    }

    if err := h.userService.CreateUser(user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

func (h *UserHandler) Login(c *gin.Context) {
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    userID, err := h.userService.ValidateCredentials(req.Email, req.Password)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
    token, err := h.authService.GenerateToken(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
}

// GetProfile returns the profile of the authenticated user
func (h *UserHandler) GetProfile(c *gin.Context) {
    userID := c.GetUint("user_id") // from JWT middleware
    userResp, err := h.userService.GetUserProfile(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user profile"})
        return
    }
    c.JSON(http.StatusOK, userResp)
}

// UpdateProfile updates the user's profile information
func (h *UserHandler) UpdateProfile(c *gin.Context) {
    userID := c.GetUint("user_id") // from JWT middleware
    var req dto.UpdateProfileRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    user := &models.User{
        ID: userID,
        FullName: req.FullName,
        Phone: req.Phone,
    }

    if err := h.userService.UpdateUser(user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Profile updated successfully"})
}

// UpdatePassword updates the user's password
func (h *UserHandler) UpdatePassword(c *gin.Context) {
    userID := c.GetUint("user_id") // from JWT middleware
    var req dto.UpdatePasswordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := h.userService.UpdatePassword(userID, req.OldPassword, req.NewPassword); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}