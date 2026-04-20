package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// WordScores is a custom type for storing JSON word score data.
type WordScores []WordScore

// WordScore represents the pronunciation score for a single word.
type WordScore struct {
	Word     string         `json:"word"`
	Score    float64        `json:"score"`
	Phonemes []PhonemeScore `json:"phonemes"`
}

// PhonemeScore represents the pronunciation score for a single phoneme.
type PhonemeScore struct {
	Phoneme  string  `json:"phoneme"`
	Score    float64 `json:"score"`
	Detected string  `json:"detected"`
}

// Value implements the driver.Valuer interface for database storage.
func (ws WordScores) Value() (driver.Value, error) {
	if ws == nil {
		return "[]", nil
	}
	b, err := json.Marshal(ws)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements the sql.Scanner interface for database retrieval.
func (ws *WordScores) Scan(value interface{}) error {
	if value == nil {
		*ws = WordScores{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case string:
		bytes = []byte(v)
	case []byte:
		bytes = v
	default:
		return errors.New("unsupported type for WordScores")
	}
	return json.Unmarshal(bytes, ws)
}

// PronunciationResult stores the pronunciation assessment for a conversation turn.
type PronunciationResult struct {
	ID                uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	TurnID            uint       `gorm:"uniqueIndex;not null" json:"turn_id"`
	OverallScore      float64    `gorm:"not null" json:"overall_score"`
	AccuracyScore     float64    `gorm:"not null" json:"accuracy_score"`
	FluencyScore      float64    `gorm:"not null" json:"fluency_score"`
	CompletenessScore float64    `gorm:"not null" json:"completeness_score"`
	WordScores        WordScores `gorm:"type:json;not null" json:"word_scores"`

	// Associations
	Turn ConversationTurn `gorm:"foreignKey:TurnID" json:"turn,omitempty"`
}
