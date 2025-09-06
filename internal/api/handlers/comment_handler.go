package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "threads-service/internal/service"
)

type CommentHandler struct {
    Service *service.CommentService
}

func NewCommentHandler(s *service.CommentService) *CommentHandler {
    return &CommentHandler{Service: s}
}

type CommentRequest struct {
    Content string `json:"content" binding:"required"`
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
    var req CommentRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    threadID, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thread ID"})
        return
    }
    userID := c.GetString("userID")
    comment, err := h.Service.Create(uint(threadID), userID, req.Content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create comment"})
        return
    }
    c.JSON(http.StatusCreated, comment)
}