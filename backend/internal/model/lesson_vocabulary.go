package model

// LessonVocabulary represents a vocabulary word associated with a lesson.
type LessonVocabulary struct {
	ID              uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	LessonID        uint   `gorm:"index;not null" json:"lesson_id"`
	Word            string `gorm:"type:varchar(100);not null" json:"word"`
	Phonetic        string `gorm:"type:varchar(100)" json:"phonetic"`
	PartOfSpeech    string `gorm:"type:varchar(50)" json:"part_of_speech"`
	Definition      string `gorm:"type:text;not null" json:"definition"`
	ExampleSentence string `gorm:"type:text" json:"example_sentence"`
	AudioURL        string `gorm:"type:varchar(500)" json:"audio_url"`

	// Associations
	Lesson Lesson `gorm:"foreignKey:LessonID" json:"lesson,omitempty"`
}
