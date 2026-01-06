package model

import (
    "time"
    "gorm.io/gorm"
)

type URL struct {
    ID          uint64         `gorm:"primaryKey;autoIncrement"`
    Code        string         `gorm:"size:10;uniqueIndex;not null"`
    OriginalURL string         `gorm:"type:text;not null"`
    CreatedAt   time.Time
    Clicks      int64          `gorm:"default:0"`
    DeletedAt   gorm.DeletedAt `gorm:"index"` // opcional, para soft delete
}
