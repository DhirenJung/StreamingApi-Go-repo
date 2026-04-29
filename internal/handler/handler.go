package handler

import (
	"go-gorm-clean-api/internal/domain"
	"go-gorm-clean-api/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	service service.VideoService
}
func NewVideoHandler(s service.VideoService) *VideoHandler {
	return &VideoHandler{s}
}


func (h *VideoHandler) CreateVideo(c *gin.Context) {
	var video domain.Video
	err := c.ShouldBindJSON(&video)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(c.Request.Context(), &video); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusCreated, video)
}
func (h *VideoHandler) GetVideo(c *gin.Context) {
	video, err := h.service.FindAll(c.Request.Context(), 10, 0)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, video)
}
