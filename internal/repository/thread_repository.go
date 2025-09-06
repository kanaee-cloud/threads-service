package repository

import (
    "threads-service/internal/models"
    "gorm.io/gorm"
)

type ThreadRepository struct {
    db *gorm.DB
}

func NewThreadRepository(db *gorm.DB) *ThreadRepository {
    return &ThreadRepository{db}
}

func (r *ThreadRepository) Create(thread *models.Thread) error {
    return r.db.Create(thread).Error
}

func (r *ThreadRepository) GetAll() ([]models.Thread, error) {
    var threads []models.Thread
    err := r.db.Preload("Comments").Order("created_at desc").Find(&threads).Error
    return threads, err
}

func (r *ThreadRepository) GetByID(id uint) (*models.Thread, error) {
    var thread models.Thread
    err := r.db.Preload("Comments").First(&thread, id).Error
    if err != nil {
        return nil, err
    }
    return &thread, nil
}

func (r *ThreadRepository) Delete(id uint, userID string) error {
    var thread models.Thread
    if err := r.db.First(&thread, id).Error; err != nil {
        return err
    }
    if thread.UserID != userID {
        return gorm.ErrInvalidData // Forbidden
    }
    return r.db.Delete(&thread).Error
}