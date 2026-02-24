package handler

import (
	"net/http"

	"github.com/Firmansyah845/book-app/internal/user"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/gin-gonic/gin"
)

func (h *Handler) Register(c *gin.Context) {
	var req user.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.userService.Register(req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "registration successful", resp)
}

func (h *Handler) Login(c *gin.Context) {
	var req user.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.userService.Login(req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "login successful", resp)
}

func (h *Handler) Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userEmail, _ := c.Get("user_email")
	userName, _ := c.Get("user_name")

	helper.SuccessResponse(c, http.StatusOK, "user info retrieved", user.UserResponse{
		ID:    userID.(string),
		Name:  userName.(string),
		Email: userEmail.(string),
	})
}
