package service

import (
    "time"
    "threads-service/internal/models"
    "threads-service/internal/repository"
)

type ThreadService struct {
    repo *repository.ThreadRepository
}

func NewThreadService(repo *repository.ThreadRepository) *ThreadService {
    return &ThreadService{repo}
}

func (s *ThreadService) Create(userID, content string) (*models.Thread, error) {
    thread := &models.Thread{
        UserID:    userID,
        Content:   content,
        CreatedAt: time.Now(),
    }
    if err := s.repo.Create(thread); err != nil {
        return nil, err
    }
    return thread, nil
}

func (s *ThreadService) GetAll() ([]models.Thread, error) {
    return s.repo.GetAll()
}

func (s *ThreadService) GetByID(id uint) (*models.Thread, error) {
    return s.repo.GetByID(id)
}

func (s *ThreadService) Delete(id uint, userID string) error {
    return s.repo.Delete(id, userID)
}