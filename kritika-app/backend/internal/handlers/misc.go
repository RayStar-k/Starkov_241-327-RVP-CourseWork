package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"kritika-backend/internal/models"
)


func ListGenres(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var genres []models.Genre
		db.Order("name").Find(&genres)
		c.JSON(http.StatusOK, gin.H{"genres": genres})
	}
}

type genreInput struct {
	Name        string  `json:"name" binding:"required,min=1,max=100"`
	Description *string `json:"description"`
}

func CreateGenre(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input genreInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		genre := models.Genre{Name: input.Name, Description: input.Description}
		if err := db.Create(&genre).Error; err != nil {
			c.JSON(http.StatusConflict, gin.H{"error": "Жанр уже существует"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"genre": genre})
	}
}

func ListAuthors(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		q := db.Order("name")
		if s := c.Query("search"); s != "" {
			q = q.Where("name ILIKE ?", "%"+s+"%")
		}
		var authors []models.Author
		q.Limit(50).Find(&authors)
		c.JSON(http.StatusOK, gin.H{"authors": authors})
	}
}

type authorInput struct {
	Name     string  `json:"name" binding:"required,min=1,max=200"`
	Bio      *string `json:"bio"`
	BornYear *int    `json:"born_year"`
}

func CreateAuthor(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input authorInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		author := models.Author{Name: input.Name, Bio: input.Bio, BornYear: input.BornYear}
		if err := db.Create(&author).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"author": author})
	}
}

func ListTags(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tags []models.Tag
		db.Order("name").Find(&tags)
		c.JSON(http.StatusOK, gin.H{"tags": tags})
	}
}

func TopMedia(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		if limit < 1 || limit > 50 {
			limit = 10
		}

		q := db.Model(&models.MediaItem{}).
			Preload("Genre").Preload("Author").
			Where("reviews_count > 0").
			Order("avg_rating DESC, reviews_count DESC")

		if t := c.Query("type"); t != "" {
			q = q.Where("type = ?", t)
		}
		if g := c.Query("genre_id"); g != "" {
			q = q.Where("genre_id = ?", g)
		}

		var items []models.MediaItem
		q.Limit(limit).Find(&items)
		c.JSON(http.StatusOK, gin.H{"items": items})
	}
}
