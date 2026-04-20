package model

import (
	"fmt"
	"log"

	"language-learning-platform/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// AllModels returns all GORM models for auto-migration.
var AllModels = []interface{}{
	&User{},
	&WechatBinding{},
	&RefreshToken{},
	&Course{},
	&Lesson{},
	&LessonSentence{},
	&LessonVocabulary{},
	&LearningRecord{},
	&VoiceSession{},
	&ConversationTurn{},
	&PronunciationResult{},
	&GrammarCorrection{},
}

// InitDB connects to MySQL using the provided config and runs AutoMigrate
// for all models. It returns the *gorm.DB instance ready for use.
func InitDB(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	gormLogLevel := logger.Info
	if cfg.Host == "" {
		gormLogLevel = logger.Silent
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Connected to MySQL database")

	if err := db.AutoMigrate(AllModels...); err != nil {
		return nil, fmt.Errorf("failed to run auto migration: %w", err)
	}

	log.Println("Database migration completed")

	return db, nil
}
