package controller

import (
	"net/http"

	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/model"
	"github.com/Subhadip-Rapido/testGo/go-bootcamp_e1888/e_com/internal/service"
	"github.com/gin-gonic/gin"
)

type AuthController struct {
	svc service.AuthService
}

type LoginRequest struct {
	UserId   string `json:"userId" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func NewAuthController(svc service.AuthService) *AuthController {
	return &AuthController{svc: svc}
}

func (a *AuthController) Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := a.svc.Login(c.Request.Context(), req.UserId, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})

}

func (a *AuthController) RegisterUser(c *gin.Context) {
	var newUser model.User
	err := c.ShouldBindJSON(&newUser)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := a.svc.Registered(c.Request.Context(), &newUser)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Created",
		"token":   token,
	})

}

func (a *AuthController) UpdateUserDetails(c *gin.Context) {
	var user model.User

	err := c.ShouldBindBodyWithJSON(&user)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := a.svc.UpdateUserDetails(c.Request.Context(), c.Param("id"), &user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"message": "User updated successfully", "data": res})
}

func (a *AuthController) DeleteUser(c *gin.Context) {
	userId := c.Param("id")
	err := a.svc.DeleteUser(c.Request.Context(), userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}
