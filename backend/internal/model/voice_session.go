package model

import "time"

// DifficultyLevel represents the difficulty of a voice conversation session.
type DifficultyLevel string

const (
	DifficultyBeginner     DifficultyLevel = "beginner"
	DifficultyIntermediate DifficultyLevel = "intermediate"
	DifficultyAdvanced     DifficultyLevel = "advanced"
)

// VoiceSession represents an AI voice conversation session.
type VoiceSession struct {
	ID                        uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID                    uint            `gorm:"index;not null" json:"user_id"`
	LessonID                  uint            `gorm:"index;not null" json:"lesson_id"`
	DifficultyLevel           DifficultyLevel `gorm:"type:enum('beginner','intermediate','advanced');not null" json:"difficulty_level"`
	OverallPronunciationScore *float64        `json:"overall_pronunciation_score"`
	TotalGrammarErrors        int             `gorm:"default:0" json:"total_grammar_errors"`
	StartedAt                 time.Time       `gorm:"not null" json:"started_at"`
	EndedAt                   *time.Time      `json:"ended_at"`

	// Associations
	User              User               `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Lesson            Lesson             `gorm:"foreignKey:LessonID" json:"lesson,omitempty"`
	ConversationTurns []ConversationTurn `gorm:"foreignKey:SessionID" json:"conversation_turns,omitempty"`
}
