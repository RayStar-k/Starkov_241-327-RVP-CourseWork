package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"kritika-backend/internal/config"
	"kritika-backend/internal/database"
	"kritika-backend/internal/handlers"
	"kritika-backend/internal/middleware"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	os.MkdirAll("./uploads/avatars", 0755)
	os.MkdirAll("./uploads/covers", 0755)

	r := gin.Default()
	r.Use(middleware.CORS(cfg))
	r.Static("/uploads", "./uploads")

	api := r.Group("/api")

	authGroup := api.Group("/auth")
	{
		authGroup.POST("/register", handlers.Register(db, cfg))
		authGroup.POST("/login", handlers.Login(db, cfg))
		authGroup.POST("/logout", handlers.Logout())
		authGroup.GET("/me", middleware.Auth(cfg), handlers.Me(db))
	}

	api.GET("/genres", handlers.ListGenres(db))
	api.POST("/genres", middleware.Auth(cfg), middleware.Admin(), handlers.CreateGenre(db))
	api.GET("/authors", handlers.ListAuthors(db))
	api.POST("/authors", middleware.Auth(cfg), middleware.Admin(), handlers.CreateAuthor(db))
	api.GET("/tags", handlers.ListTags(db))
	api.GET("/stats/top", handlers.TopMedia(db))

	mediaGroup := api.Group("/media")
	{
		mediaGroup.GET("", handlers.ListMedia(db))
		mediaGroup.POST("", middleware.Auth(cfg), middleware.Admin(), handlers.CreateMedia(db))
		mediaGroup.GET("/:id", handlers.GetMedia(db))
		mediaGroup.PUT("/:id", middleware.Auth(cfg), middleware.Admin(), handlers.UpdateMedia(db))
		mediaGroup.DELETE("/:id", middleware.Auth(cfg), middleware.Admin(), handlers.DeleteMedia(db))
		mediaGroup.POST("/:id/cover", middleware.Auth(cfg), middleware.Admin(), handlers.UploadCover(db))
		mediaGroup.GET("/:id/adaptations", handlers.GetAdaptations(db))
		mediaGroup.POST("/:id/adaptations", middleware.Auth(cfg), middleware.Admin(), handlers.AddAdaptation(db))
		mediaGroup.PUT("/:id/adaptations/:aid", middleware.Auth(cfg), middleware.Admin(), handlers.UpdateAdaptation(db))
		mediaGroup.DELETE("/:id/adaptations/:aid", middleware.Auth(cfg), middleware.Admin(), handlers.RemoveAdaptation(db))
		mediaGroup.GET("/:id/reviews", middleware.OptionalAuth(cfg), handlers.ListReviews(db))
		mediaGroup.POST("/:id/reviews", middleware.Auth(cfg), handlers.CreateReview(db))
	}

	reviewsGroup := api.Group("/reviews")
	{
		reviewsGroup.GET("/:id", middleware.OptionalAuth(cfg), handlers.GetReview(db))
		reviewsGroup.PUT("/:id", middleware.Auth(cfg), handlers.UpdateReview(db))
		reviewsGroup.DELETE("/:id", middleware.Auth(cfg), handlers.DeleteReview(db))
		reviewsGroup.POST("/:id/like", middleware.Auth(cfg), handlers.LikeReview(db))
		reviewsGroup.DELETE("/:id/like", middleware.Auth(cfg), handlers.UnlikeReview(db))
	}

	usersGroup := api.Group("/users")
	{
		usersGroup.PUT("/me", middleware.Auth(cfg), handlers.UpdateMe(db))
		usersGroup.POST("/me/avatar", middleware.Auth(cfg), handlers.UploadAvatar(db))
		usersGroup.GET("/me/reviews/export", middleware.Auth(cfg), handlers.ExportReviews(db))
		usersGroup.GET("/:id", middleware.OptionalAuth(cfg), handlers.GetUser(db))
		usersGroup.GET("/:id/reviews", middleware.OptionalAuth(cfg), handlers.GetUserReviews(db))
		usersGroup.POST("/:id/follow", middleware.Auth(cfg), handlers.Follow(db))
		usersGroup.DELETE("/:id/follow", middleware.Auth(cfg), handlers.Unfollow(db))
		usersGroup.GET("/:id/followers", handlers.ListFollowers(db))
		usersGroup.GET("/:id/following", handlers.ListFollowing(db))
	}

	api.GET("/feed", middleware.OptionalAuth(cfg), handlers.Feed(db))

	adminGroup := api.Group("/admin")
	adminGroup.Use(middleware.Auth(cfg), middleware.Admin())
	{
		adminGroup.GET("/users", handlers.AdminListUsers(db))
		adminGroup.PUT("/users/:id", handlers.AdminUpdateUser(db))
		adminGroup.POST("/users/:id/block", handlers.AdminBlockUser(db))
		adminGroup.DELETE("/users/:id/block", handlers.AdminUnblockUser(db))
		adminGroup.GET("/reviews", handlers.AdminListPendingReviews(db))
		adminGroup.PUT("/reviews/:id/moderate", handlers.AdminModerateReview(db))
	}

	port := cfg.Port
	log.Printf("Server starting on :%s", port)
	r.Run(":" + port)
}
