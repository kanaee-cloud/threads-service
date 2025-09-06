package models

import (
    "time"
)

type Comment struct {
    ID        uint      `gorm:"primaryKey" json:"id"`
    ThreadID  uint      `gorm:"not null" json:"thread_id"`
    UserID    string    `gorm:"type:uuid;not null" json:"user_id"`
    Content   string    `gorm:"type:text;not null" json:"content"`
    CreatedAt time.Time `json:"created_at"`
}