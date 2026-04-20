package model

import "time"

// User represents a registered user of the platform.
type User struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email        string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	Nickname     string    `gorm:"type:varchar(100)" json:"nickname"`
	AvatarURL    string    `gorm:"type:varchar(500)" json:"avatar_url"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	// Associations
	WechatBinding   *WechatBinding   `gorm:"foreignKey:UserID" json:"wechat_binding,omitempty"`
	RefreshTokens   []RefreshToken   `gorm:"foreignKey:UserID" json:"refresh_tokens,omitempty"`
	LearningRecords []LearningRecord `gorm:"foreignKey:UserID" json:"learning_records,omitempty"`
	VoiceSessions   []VoiceSession   `gorm:"foreignKey:UserID" json:"voice_sessions,omitempty"`
}
