package model

import "time"

// WechatBinding represents a WeChat identity bound to a user account.
type WechatBinding struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	OpenID    string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"open_id"`
	UnionID   string    `gorm:"type:varchar(100);uniqueIndex" json:"union_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Associations
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
