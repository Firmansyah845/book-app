package handler

import (
	"net/http"

	"github.com/Firmansyah845/book-app/internal/book"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateBook(c *gin.Context) {
	var req book.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.bookService.Create(req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "book created successfully", resp)
}

func (h *Handler) GetBooks(c *gin.Context) {
	params := helper.ParsePagination(c)

	books, meta, appErr := h.bookService.FindAll(params, c.Query("author_id"), c.Query("publisher_id"))
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessWithMeta(c, "books retrieved successfully", books, meta)
}

func (h *Handler) GetBook(c *gin.Context) {
	resp, appErr := h.bookService.FindByID(c.Param("id"))
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "book retrieved successfully", resp)
}

func (h *Handler) UpdateBook(c *gin.Context) {
	var req book.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.bookService.Update(c.Param("id"), req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "book updated successfully", resp)
}

func (h *Handler) DeleteBook(c *gin.Context) {
	if appErr := h.bookService.Delete(c.Param("id")); appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "book deleted successfully", nil)
}
