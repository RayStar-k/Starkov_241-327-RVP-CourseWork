package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"kritika-backend/internal/config"
	"kritika-backend/internal/models"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Europe/Moscow",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&models.Genre{},
		&models.Author{},
		&models.User{},
		&models.MediaItem{},
		&models.Tag{},
		&models.Review{},
		&models.ReviewLike{},
		&models.Subscription{},
		&models.MediaItemAdaptation{},
	); err != nil {
		return nil, err
	}

	seedGenres(db)
	approveExistingReviews(db)
	repairCounters(db)
	return db, nil
}

func approveExistingReviews(db *gorm.DB) {
	db.Exec("UPDATE reviews SET status = 'approved' WHERE status IS NULL OR status = ''")
}

func repairCounters(db *gorm.DB) {
	db.Exec(`
		UPDATE media_items SET
			reviews_count = (SELECT COUNT(*) FROM reviews WHERE media_item_id = media_items.id AND status = 'approved'),
			avg_rating    = COALESCE((SELECT ROUND(AVG(rating)::numeric, 1) FROM reviews WHERE media_item_id = media_items.id AND status = 'approved'), 0)
	`)
}

func seedGenres(db *gorm.DB) {
	var count int64
	db.Model(&models.Genre{}).Count(&count)
	if count > 0 {
		return
	}
	genres := []models.Genre{
		{Name: "Роман"}, {Name: "Детектив"}, {Name: "Фантастика"},
		{Name: "Триллер"}, {Name: "Ужасы"}, {Name: "Комедия"},
		{Name: "Мелодрама"}, {Name: "Приключения"}, {Name: "Биография"},
		{Name: "Историческое"}, {Name: "Документальное"}, {Name: "Криминальное"},
		{Name: "Боевик"}, {Name: "Аниме"}, {Name: "Мультфильм"},
	}
	db.CreateInBatches(genres, 15)
}

