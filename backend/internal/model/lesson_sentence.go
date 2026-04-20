package model

// LessonSentence represents a sentence within a lesson, with audio timing info.
type LessonSentence struct {
	ID                 uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	LessonID           uint   `gorm:"index;not null" json:"lesson_id"`
	ParagraphIndex     int    `gorm:"not null" json:"paragraph_index"`
	SentenceIndex      int    `gorm:"not null" json:"sentence_index"`
	EnglishText        string `gorm:"type:text;not null" json:"english_text"`
	ChineseTranslation string `gorm:"type:text;not null" json:"chinese_translation"`
	AudioStartMs       int    `gorm:"not null" json:"audio_start_ms"`
	AudioEndMs         int    `gorm:"not null" json:"audio_end_ms"`

	// Associations
	Lesson Lesson `gorm:"foreignKey:LessonID" json:"lesson,omitempty"`
}
