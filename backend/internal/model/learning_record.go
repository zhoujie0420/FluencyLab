package model

import "time"

// LearningStatus represents the status of a learning record.
type LearningStatus string

const (
	LearningStatusNotStarted LearningStatus = "not_started"
	LearningStatusInProgress LearningStatus = "in_progress"
	LearningStatusCompleted  LearningStatus = "completed"
)

// LearningRecord tracks a user's progress on a specific lesson.
type LearningRecord struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint           `gorm:"not null;uniqueIndex:idx_user_lesson" json:"user_id"`
	LessonID    uint           `gorm:"not null;uniqueIndex:idx_user_lesson" json:"lesson_id"`
	Status      LearningStatus `gorm:"type:enum('not_started','in_progress','completed');not null" json:"status"`
	CompletedAt *time.Time     `json:"completed_at"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`

	// Associations
	User   User   `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Lesson Lesson `gorm:"foreignKey:LessonID" json:"lesson,omitempty"`
}
