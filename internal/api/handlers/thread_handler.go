package handlers

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"
    "threads-service/internal/service"
)

type ThreadHandler struct {
    Service *service.ThreadService
}

func NewThreadHandler(s *service.ThreadService) *ThreadHandler {
    return &ThreadHandler{Service: s}
}

type ThreadRequest struct {
    Content string `json:"content" binding:"required"`
}

func (h *ThreadHandler) CreateThread(c *gin.Context) {
    var req ThreadRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    userID := c.GetString("userID")
    thread, err := h.Service.Create(userID, req.Content)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create thread"})
        return
    }
    c.JSON(http.StatusCreated, thread)
}

func (h *ThreadHandler) GetThreads(c *gin.Context) {
    threads, err := h.Service.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get threads"})
        return
    }
    c.JSON(http.StatusOK, threads)
}

func (h *ThreadHandler) GetThreadDetail(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thread ID"})
        return
    }
    thread, err := h.Service.GetByID(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Thread not found"})
        return
    }
    c.JSON(http.StatusOK, thread)
}

func (h *ThreadHandler) DeleteThread(c *gin.Context) {
    id, err := strconv.ParseUint(c.Param("id"), 10, 64)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid thread ID"})
        return
    }
    userID := c.GetString("userID")
    err = h.Service.Delete(uint(id), userID)
    if err != nil {
        if err.Error() == "FORBIDDEN" {
            c.JSON(http.StatusForbidden, gin.H{"error": "Forbidden"})
            return
        }
        c.JSON(http.StatusNotFound, gin.H{"error": "Thread not found"})
        return
    }
    c.Status(http.StatusNoContent)
}