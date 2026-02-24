package handler

import (
	"net/http"

	"github.com/Firmansyah845/book-app/internal/publisher"
	"github.com/Firmansyah845/book-app/pkg/helper"
	"github.com/gin-gonic/gin"
)

func (h *Handler) CreatePublisher(c *gin.Context) {
	var req publisher.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.publisherService.Create(req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "publisher created successfully", resp)
}

func (h *Handler) GetPublishers(c *gin.Context) {
	params := helper.ParsePagination(c)

	publishers, meta, appErr := h.publisherService.FindAll(params)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessWithMeta(c, "publishers retrieved successfully", publishers, meta)
}

func (h *Handler) GetPublisher(c *gin.Context) {
	resp, appErr := h.publisherService.FindByID(c.Param("id"))
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "publisher retrieved successfully", resp)
}

func (h *Handler) UpdatePublisher(c *gin.Context) {
	var req publisher.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.BadRequest(c, "validation error", helper.FormatValidationErrors(err))
		return
	}

	resp, appErr := h.publisherService.Update(c.Param("id"), req)
	if appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "publisher updated successfully", resp)
}

func (h *Handler) DeletePublisher(c *gin.Context) {
	if appErr := h.publisherService.Delete(c.Param("id")); appErr != nil {
		helper.ErrorResponseJSON(c, appErr.Code, appErr.Message, nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "publisher deleted successfully", nil)
}
