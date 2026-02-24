package handler

import (
	"net/http"

	"github.com/Firmansyah845/book-app/internal/author"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateAuthor(c *gin.Context) {
	var req author.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.authorService.Create(req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "author created successfully", resp)
}

func (h *Handler) GetAuthors(c *gin.Context) {
	params := helper.ParsePagination(c)

	authors, meta, appErr := h.authorService.FindAll(params)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessWithMeta(c, "authors retrieved successfully", authors, meta)
}

func (h *Handler) GetAuthor(c *gin.Context) {
	resp, appErr := h.authorService.FindByID(c.Param("id"))
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "author retrieved successfully", resp)
}

func (h *Handler) UpdateAuthor(c *gin.Context) {
	var req author.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.authorService.Update(c.Param("id"), req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "author updated successfully", resp)
}

func (h *Handler) DeleteAuthor(c *gin.Context) {
	if appErr := h.authorService.Delete(c.Param("id")); appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "author deleted successfully", nil)
}
