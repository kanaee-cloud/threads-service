package repository

import (
    "threads-service/internal/models"
    "gorm.io/gorm"
)

type CommentRepository struct {
    db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
    return &CommentRepository{db}
}

func (r *CommentRepository) Create(comment *models.Comment) error {
    return r.db.Create(comment).Error
}

func (r *CommentRepository) GetByThreadID(threadID uint) ([]models.Comment, error) {
    var comments []models.Comment
    err := r.db.Where("thread_id = ?", threadID).Order("created_at asc").Find(&comments).Error
    return comments, err
}