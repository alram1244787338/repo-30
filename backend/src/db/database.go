package db

import (
	"food-label-backend/src/config"
	"food-label-backend/src/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {
	dsn := cfg.DSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	DB = db
	log.Println("Database connected successfully")
	return nil
}

func Migrate() error {
	err := DB.AutoMigrate(
		&models.LabelVersion{},
		&models.IngredientDeclaration{},
		&models.NutritionFact{},
		&models.PackageSpec{},
		&models.ReviewOpinion{},
		&models.ApplicableProduct{},
		&models.EffectiveDate{},
		&models.ProcessingRecord{},
		&models.ExceptionEvent{},
		&models.ConfigSetting{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}
	log.Println("Database migration completed")
	return nil
}

func GetDB() *gorm.DB {
	return DB
}
