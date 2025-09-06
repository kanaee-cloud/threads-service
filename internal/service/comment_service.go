package service

import (
    "time"
    "threads-service/internal/models"
    "threads-service/internal/repository"
)

type CommentService struct {
    repo *repository.CommentRepository
}

func NewCommentService(repo *repository.CommentRepository) *CommentService {
    return &CommentService{repo}
}

func (s *CommentService) Create(threadID uint, userID, content string) (*models.Comment, error) {
    comment := &models.Comment{
        ThreadID:  threadID,
        UserID:    userID,
        Content:   content,
        CreatedAt: time.Now(),
    }
    if err := s.repo.Create(comment); err != nil {
        return nil, err
    }
    return comment, nil
}

func (s *CommentService) GetByThreadID(threadID uint) ([]models.Comment, error) {
    return s.repo.GetByThreadID(threadID)
}