package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"kritika-backend/internal/models"
)

func ListMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		if page < 1 {
			page = 1
		}
		if limit < 1 || limit > 100 {
			limit = 20
		}

		q := db.Model(&models.MediaItem{}).Preload("Genre").Preload("Author")

		if t := c.Query("type"); t != "" {
			q = q.Where("type = ?", t)
		}
		if g := c.Query("genre_id"); g != "" {
			q = q.Where("genre_id = ?", g)
		}
		if s := c.Query("search"); s != "" {
			like := "%" + s + "%"
			q = q.Where("title ILIKE ? OR original_title ILIKE ?", like, like)
		}

		switch c.DefaultQuery("sort", "created_at") {
		case "rating":
			q = q.Order("avg_rating DESC, reviews_count DESC")
		case "year":
			q = q.Order("year DESC")
		case "reviews":
			q = q.Order("reviews_count DESC")
		default:
			q = q.Order("created_at DESC")
		}

		var total int64
		q.Count(&total)

		var items []models.MediaItem
		q.Offset((page - 1) * limit).Limit(limit).Find(&items)

		c.JSON(http.StatusOK, gin.H{
			"items": items,
			"total": total,
			"page":  page,
			"limit": limit,
		})
	}
}

func GetMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var item models.MediaItem
		if err := db.Preload("Genre").Preload("Author").First(&item, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		var adaptations []models.MediaItemAdaptation
		db.Preload("Source.Genre").Preload("Source.Author").
			Preload("Adaptation.Genre").Preload("Adaptation.Author").
			Where("source_id = ? OR adaptation_id = ?", id, id).
			Find(&adaptations)

		c.JSON(http.StatusOK, gin.H{"item": item, "adaptations": adaptations})
	}
}

type mediaInput struct {
	Type          string     `json:"type" binding:"required,oneof=book movie"`
	Title         string     `json:"title" binding:"required,min=1,max=500"`
	OriginalTitle *string    `json:"original_title"`
	GenreID       *uuid.UUID `json:"genre_id"`
	AuthorID      *uuid.UUID `json:"author_id"`
	Year          int        `json:"year" binding:"required,min=1800,max=2100"`
	Description   *string    `json:"description"`
}

func CreateMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input mediaInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		item := models.MediaItem{
			Type: input.Type, Title: input.Title,
			OriginalTitle: input.OriginalTitle, GenreID: input.GenreID,
			AuthorID: input.AuthorID, Year: input.Year, Description: input.Description,
		}

		if err := db.Create(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		db.Preload("Genre").Preload("Author").First(&item, item.ID)
		c.JSON(http.StatusCreated, gin.H{"item": item})
	}
}

func UpdateMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var item models.MediaItem
		if err := db.First(&item, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		var input mediaInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		item.Type = input.Type
		item.Title = input.Title
		item.OriginalTitle = input.OriginalTitle
		item.GenreID = input.GenreID
		item.AuthorID = input.AuthorID
		item.Year = input.Year
		item.Description = input.Description

		if err := db.Save(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		db.Preload("Genre").Preload("Author").First(&item, item.ID)
		c.JSON(http.StatusOK, gin.H{"item": item})
	}
}

func DeleteMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var item models.MediaItem
		if err := db.First(&item, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}
		removeOldFile(item.CoverURL)
		db.Where("source_id = ? OR adaptation_id = ?", id, id).Delete(&models.MediaItemAdaptation{})
		if err := db.Delete(&item).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "deleted"})
	}
}

func UploadCover(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var item models.MediaItem
		if err := db.First(&item, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Не найдено"})
			return
		}

		url, err := saveUploadedFile(c.Request, "cover", "covers")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		removeOldFile(item.CoverURL)
		item.CoverURL = &url
		db.Save(&item)
		c.JSON(http.StatusOK, gin.H{"cover_url": url})
	}
}

func GetAdaptations(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var adaptations []models.MediaItemAdaptation
		db.Preload("Source.Genre").Preload("Adaptation.Genre").
			Where("source_id = ? OR adaptation_id = ?", id, id).
			Find(&adaptations)
		c.JSON(http.StatusOK, gin.H{"adaptations": adaptations})
	}
}

type adaptationInput struct {
	AdaptationID uuid.UUID `json:"adaptation_id" binding:"required"`
	RelationType string    `json:"relation_type" binding:"required,oneof=adaptation sequel other"`
}

func AddAdaptation(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		sourceID, err := uuid.Parse(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный идентификатор"})
			return
		}

		var input adaptationInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if sourceID == input.AdaptationID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Нельзя связать произведение с самим собой"})
			return
		}

		link := models.MediaItemAdaptation{
			SourceID:     sourceID,
			AdaptationID: input.AdaptationID,
			RelationType: input.RelationType,
		}
		if err := db.Create(&link).Error; err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Связь уже существует"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"adaptation": link})
	}
}

func UpdateAdaptation(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		src := c.Param("id")
		aid := c.Param("aid")

		var link models.MediaItemAdaptation
		if err := db.First(&link, "source_id = ? AND adaptation_id = ?", src, aid).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Связь не найдена"})
			return
		}

		var input struct {
			RelationType string `json:"relation_type" binding:"required,oneof=adaptation sequel other"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Model(&link).Update("relation_type", input.RelationType).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"adaptation": link})
	}
}

func RemoveAdaptation(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		src := c.Param("id")
		aid := c.Param("aid")
		db.Delete(&models.MediaItemAdaptation{}, "source_id = ? AND adaptation_id = ?", src, aid)
		c.JSON(http.StatusOK, gin.H{"message": "removed"})
	}
}
