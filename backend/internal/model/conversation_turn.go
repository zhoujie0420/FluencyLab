package model

import "time"

// ConversationRole represents who sent a conversation turn.
type ConversationRole string

const (
	RoleUser ConversationRole = "user"
	RoleAI   ConversationRole = "ai"
)

// ConversationTurn represents a single turn in a voice conversation.
type ConversationTurn struct {
	ID          uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID   uint             `gorm:"index;not null" json:"session_id"`
	TurnIndex   int              `gorm:"not null" json:"turn_index"`
	Role        ConversationRole `gorm:"type:enum('user','ai');not null" json:"role"`
	TextContent string           `gorm:"type:text;not null" json:"text_content"`
	AudioURL    string           `gorm:"type:varchar(500)" json:"audio_url"`
	CreatedAt   time.Time        `gorm:"autoCreateTime" json:"created_at"`

	// Associations
	Session             VoiceSession         `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	PronunciationResult *PronunciationResult `gorm:"foreignKey:TurnID" json:"pronunciation_result,omitempty"`
	GrammarCorrections  []GrammarCorrection  `gorm:"foreignKey:TurnID" json:"grammar_corrections,omitempty"`
}
