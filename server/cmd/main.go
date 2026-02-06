package main

import (
	"log"

	"mini-app/config"
	"mini-app/internal/handler"
	"mini-app/internal/middleware"
	"mini-app/internal/model"
	"mini-app/internal/ws"
	"mini-app/pkg/database"
	"mini-app/pkg/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Printf("Warning: Could not load config file, using defaults: %v", err)
		cfg, _ = config.LoadConfig("")
	}

	// Initialize database
	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate
	if err := db.AutoMigrate(
		&model.Admin{},
		&model.Member{},
		&model.Announcement{},
		&model.FriendRequest{},
		&model.Friendship{},
		&model.Message{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Create default admin if not exists
	createDefaultAdmin(db)

	// Initialize WebSocket hub
	hub := ws.NewHub()
	go hub.Run()

	// Setup Gin
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()
	r.Use(middleware.Cors())

	// Initialize handlers
	adminHandler := handler.NewAdminHandler()
	memberHandler := handler.NewMemberHandler()
	announcementHandler := handler.NewAnnouncementHandler()
	friendHandler := handler.NewFriendHandler()
	messageHandler := handler.NewMessageHandler()

	// API routes
	api := r.Group("/api")

	// Admin routes
	admin := api.Group("/admin")
	{
		// Auth
		admin.POST("/auth/login", adminHandler.Login)

		// Protected routes
		protected := admin.Group("")
		protected.Use(middleware.AdminAuth())
		{
			protected.POST("/auth/logout", adminHandler.Logout)
			protected.GET("/auth/profile", adminHandler.GetProfile)

			// Members
			protected.GET("/members", memberHandler.List)
			protected.GET("/members/stats", memberHandler.GetStats)
			protected.GET("/members/:id", memberHandler.Get)
			protected.POST("/members", memberHandler.Create)
			protected.PUT("/members/:id", memberHandler.Update)
			protected.DELETE("/members/:id", memberHandler.Delete)
			protected.GET("/members/:id/friends", friendHandler.GetMemberFriends)

			// Announcements
			protected.GET("/announcements", announcementHandler.List)
			protected.GET("/announcements/:id", announcementHandler.Get)
			protected.POST("/announcements", announcementHandler.Create)
			protected.PUT("/announcements/:id", announcementHandler.Update)
			protected.DELETE("/announcements/:id", announcementHandler.Delete)
			protected.PUT("/announcements/:id/publish", announcementHandler.Publish)

			// Friend relations
			protected.GET("/friend-requests", friendHandler.ListRequests)
			protected.GET("/friendships", friendHandler.ListFriendships)

			// Messages
			protected.GET("/messages", messageHandler.List)
			protected.GET("/messages/stats", messageHandler.GetStats)
		}
	}

	// Member routes
	member := api.Group("/member")
	{
		// Auth
		member.POST("/auth/login", memberHandler.Login)

		// Protected routes
		protected := member.Group("")
		protected.Use(middleware.MemberAuth())
		{
			// Profile
			protected.GET("/profile", memberHandler.GetProfile)
			protected.PUT("/profile", memberHandler.UpdateProfile)

			// Recommendations
			protected.GET("/recommendations", memberHandler.GetRecommendations)

			// Like & Friend Request
			protected.POST("/like/:id", friendHandler.SendLike)
			protected.POST("/friend-request/:id", friendHandler.SendFriendRequest)

			// Friends
			protected.GET("/friend-requests", friendHandler.GetReceivedRequests)
			protected.PUT("/friend-requests/:id", friendHandler.HandleRequest)
			protected.GET("/friends", friendHandler.GetFriends)
			protected.DELETE("/friends/:id", friendHandler.RemoveFriend)

			// Messages
			protected.GET("/conversations", messageHandler.GetConversations)
			protected.GET("/messages/:friend_id", messageHandler.GetMessages)
			protected.POST("/messages/:friend_id", messageHandler.SendMessage)
			protected.PUT("/messages/read/:friend_id", messageHandler.MarkAsRead)

			// Announcements
			protected.GET("/announcements", announcementHandler.GetPublished)
		}

		// WebSocket
		member.GET("/ws", ws.HandleWebSocket)
	}

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func createDefaultAdmin(db interface{ Create(interface{}) interface{ Error() error } }) {
	adminRepo := database.GetDB()
	var count int64
	adminRepo.Model(&model.Admin{}).Count(&count)
	if count == 0 {
		hash, _ := utils.HashPassword("admin123")
		admin := &model.Admin{
			Username:     "admin",
			PasswordHash: hash,
			Name:         "Administrator",
			Role:         "admin",
		}
		adminRepo.Create(admin)
		log.Println("Default admin created: admin / admin123")
	}
}
