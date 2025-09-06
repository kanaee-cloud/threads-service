package routes

import (
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
    "gorm.io/gorm"
    "threads-service/internal/api/handlers"
    "threads-service/internal/api/middleware"
    "threads-service/internal/repository"
    "threads-service/internal/service"
)

func SetupRouter(db *gorm.DB, logger *zap.Logger) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery())

    // Logging middleware
    r.Use(func(c *gin.Context) {
        logger.Info("request",
            zap.String("method", c.Request.Method),
            zap.String("path", c.Request.URL.Path),
        )
        c.Next()
    })

    threadRepo := repository.NewThreadRepository(db)
    commentRepo := repository.NewCommentRepository(db)
    threadService := service.NewThreadService(threadRepo)
    commentService := service.NewCommentService(commentRepo)
    threadHandler := handlers.NewThreadHandler(threadService)
    commentHandler := handlers.NewCommentHandler(commentService)

    // Public endpoints
    r.GET("/threads", threadHandler.GetThreads)
    r.GET("/threads/:id", threadHandler.GetThreadDetail)

    // Auth endpoints
    auth := r.Group("/")
    auth.Use(middleware.AuthMiddleware())
    auth.POST("/threads", threadHandler.CreateThread)
    auth.DELETE("/threads/:id", threadHandler.DeleteThread)
    auth.POST("/threads/:id/comments", commentHandler.CreateComment)

    return r
}