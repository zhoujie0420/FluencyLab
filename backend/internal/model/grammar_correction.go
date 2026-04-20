package model

// GrammarCorrection stores a grammar correction for a conversation turn.
type GrammarCorrection struct {
	ID            uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	TurnID        uint   `gorm:"index;not null" json:"turn_id"`
	OriginalText  string `gorm:"type:text;not null" json:"original_text"`
	CorrectedText string `gorm:"type:text;not null" json:"corrected_text"`
	Explanation   string `gorm:"type:text;not null" json:"explanation"`
	ErrorType     string `gorm:"type:varchar(50);not null" json:"error_type"`

	// Associations
	Turn ConversationTurn `gorm:"foreignKey:TurnID" json:"turn,omitempty"`
}
