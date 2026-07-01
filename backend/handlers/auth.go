package handlers

import (
	"backend/database"
	"backend/middleware"
	"backend/models"
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"github.com/lunny/tango"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"time"
)

type RegisterAction struct {
	tango.Ctx
	tango.JSON
}

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *RegisterAction) Post() interface{} {
	var req AuthRequest
	err := json.NewDecoder(a.Req().Body).Decode(&req)
	if err != nil || req.Username == "" || req.Password == "" {
		a.WriteHeader(http.StatusBadRequest)
		return map[string]interface{}{"error": "Invalid request"}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		a.WriteHeader(http.StatusInternalServerError)
		return map[string]interface{}{"error": "Failed to hash password"}
	}

	user := models.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Role:     "User",
	}

	result := database.DB.Create(&user)
	if result.Error != nil {
		a.WriteHeader(http.StatusBadRequest)
		return map[string]interface{}{"error": "Username already exists"}
	}

	return map[string]interface{}{"message": "User registered successfully"}
}

type LoginAction struct {
	tango.Ctx
	tango.JSON
}

func (a *LoginAction) Post() interface{} {
	var req AuthRequest
	err := json.NewDecoder(a.Req().Body).Decode(&req)
	if err != nil || req.Username == "" || req.Password == "" {
		a.WriteHeader(http.StatusBadRequest)
		return map[string]interface{}{"error": "Invalid request"}
	}

	var user models.User
	result := database.DB.Where("username = ?", req.Username).First(&user)
	if result.Error != nil {
		a.WriteHeader(http.StatusUnauthorized)
		return map[string]interface{}{"error": "Invalid credentials"}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		a.WriteHeader(http.StatusUnauthorized)
		return map[string]interface{}{"error": "Invalid credentials"}
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &middleware.Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(middleware.JwtKey)
	if err != nil {
		a.WriteHeader(http.StatusInternalServerError)
		return map[string]interface{}{"error": "Failed to generate token"}
	}

	return map[string]interface{}{
		"token": tokenString,
		"role":  user.Role,
	}
}

type DashboardAction struct {
	tango.Ctx
	tango.JSON
}

func (a *DashboardAction) Get() interface{} {
	userID := a.Req().Header.Get("X-User-ID")
	role := a.Req().Header.Get("X-User-Role")
	return map[string]interface{}{
		"message": "Welcome to the protected dashboard",
		"user_id": userID,
		"role":    role,
	}
}

type AdminDashboardAction struct {
	tango.Ctx
	tango.JSON
}

func (a *AdminDashboardAction) Get() interface{} {
	return map[string]interface{}{
		"message": "Welcome to the admin dashboard, you have sufficient privileges",
	}
}
