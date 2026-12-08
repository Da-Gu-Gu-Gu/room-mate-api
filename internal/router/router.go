package router

import (
	"context"
	"log"
	"net/http"

	_ "room-mate-api/docs"
	"room-mate-api/internal/apiresponse"

	"room-mate-api/internal/config"
	"room-mate-api/internal/handler"
	"room-mate-api/internal/middleware"
	"room-mate-api/internal/repository"
	"room-mate-api/internal/service"
	"room-mate-api/internal/storage"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.Use(gin.Logger(), gin.CustomRecovery(func(c *gin.Context, recovered any) {
		apiresponse.Error(c, apiresponse.CodeInternalFailure)
	}))
	router.NoRoute(func(c *gin.Context) {
		apiresponse.Error(c, apiresponse.CodeRouteNotFound)
	})
	router.NoMethod(func(c *gin.Context) {
		apiresponse.Error(c, apiresponse.CodeMethodNotAllowed)
	})

	registerSwagger(router)

	themeRepository := repository.NewThemeRepository(db)
	themeService := service.NewThemeService(themeRepository)
	themeHandler := handler.NewThemeHandler(themeService)

	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository)
	userHandler := handler.NewUserHandler(userService)

	roomRepository := repository.NewRoomRepository(db)
	roomService := service.NewRoomService(roomRepository)
	roomHandler := handler.NewRoomHandler(roomService)

	roomMemberRepository := repository.NewRoomMemberRepository(db)
	roomMemberService := service.NewRoomMemberService(roomMemberRepository)
	roomMemberHandler := handler.NewRoomMemberHandler(roomMemberService)

	googleAuth, err := service.NewGoogleAuthService(cfg.GoogleClientId)
	if err != nil {
		log.Fatal(err)
	}
	appleAuth, err := service.NewAppleAuthService(cfg.AppleClientId)
	if err != nil {
		log.Fatal(err)
	}
	authIdentityRepo := repository.NewAuthRepo(db)
	authService := service.NewAuthService(googleAuth, appleAuth, authIdentityRepo, cfg.JWTSecret, db)
	authHandler := handler.NewAuthHandler(authService)

	billRepository := repository.NewBillRepository(db)
	billService := service.NewBillService(billRepository)
	billHandler := handler.NewBillHandler(billService)

	var imageStorage service.ImageObjectStorage
	var roomBillStorage service.RoomBillObjectStorage
	if cfg.AWSRegion != "" && cfg.AWSS3Bucket != "" {
		s3Storage, err := storage.NewS3Storage(context.Background(), cfg.AWSRegion, cfg.AWSS3Bucket)
		if err != nil {
			log.Fatal(err)
		}
		imageStorage = s3Storage
		roomBillStorage = s3Storage
	}

	taskHandler := handler.NewTaskHandler(service.NewTaskService(repository.NewTaskRepository(db)))

	roomBillRepository := repository.NewRoomBillRepository(db)
	roomBillService := service.NewRoomBillService(roomBillRepository, roomBillStorage)
	roomBillHandler := handler.NewRoomBillHandler(roomBillService)
	uploadService := service.NewUploadService(imageStorage)
	uploadHandler := handler.NewUploadHandler(uploadService)

	registerRoutes(router, db, cfg.JWTSecret, routeHandlers{
		themeHandler:      themeHandler,
		userHandler:       userHandler,
		roomHandler:       roomHandler,
		roomMemberHandler: roomMemberHandler,
		authHandler:       authHandler,
		billHandler:       billHandler,
		taskHandler:       taskHandler,
		roomBillHandler:   roomBillHandler,
		uploadHandler:     uploadHandler,
	})
	return router
}

type routeHandlers struct {
	themeHandler      *handler.ThemeHandler
	userHandler       *handler.UserHandler
	roomHandler       *handler.RoomHandler
	roomMemberHandler *handler.RoomMember
	authHandler       *handler.AuthHandler
	billHandler       *handler.BillHandler
	taskHandler       *handler.TaskHandler
	roomBillHandler   *handler.RoomBillHandler
	uploadHandler     *handler.UploadHandler
}

func registerRoutes(router *gin.Engine, db *gorm.DB, jwtSecret string, h routeHandlers) {
	router.GET("/health/live", handler.Liveness)
	router.GET("/health/ready", handler.Readiness(db))

	api := router.Group("/api/v1")
	api.POST("/auth/google", h.authHandler.GoogleLogin)
	api.POST("/auth/apple", h.authHandler.LoginWithApple)

	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(jwtSecret))
	{
		protected.GET("/me", h.userHandler.GetAboutMe)

		user := protected.Group("/users")
		{
			user.PUT("", h.userHandler.UpdateUser)
			user.GET("/:id", h.userHandler.GetUserById)
			user.DELETE("", h.userHandler.DeleteUser)
			user.POST("/theme", h.userHandler.CreateUserTheme)
			user.GET("/theme", h.userHandler.GetUserTheme)
		}

		theme := protected.Group("/themes")
		theme.GET("", h.themeHandler.GetThemes)

		protected.POST("/uploads/images", h.uploadHandler.UploadImage)

		room := protected.Group("/rooms")
		{
			room.POST("", h.roomHandler.CreateRoom)
			room.PUT("/:id", h.roomHandler.UpdateRoom)
			room.GET("/:id", h.roomHandler.GetRoomById)
			room.DELETE("/:id", h.roomHandler.DeleteRoom)
			room.GET("/:id/members", h.roomMemberHandler.GetRoomDetail)
			room.POST("/:id/invitations", h.roomMemberHandler.Invite)
			room.POST("/:id/transfer-ownership", h.roomMemberHandler.TransferOwnership)
			room.POST("/:id/leave", h.roomMemberHandler.LeaveRoom)

			// Tasks
			room.POST("/:id/tasks", h.taskHandler.Create)
			room.GET("/:id/tasks", h.taskHandler.List)
			room.GET("/:id/tasks/:taskId", h.taskHandler.Get)
			room.GET("/:id/tasks/:taskId/occurrences", h.taskHandler.Occurrences)
			room.POST("/:id/tasks/:taskId/occurrences/:occurrenceId/complete", h.taskHandler.Complete)
			room.PATCH("/:id/tasks/:taskId/status", h.taskHandler.Status)
			room.PUT("/:id/tasks/:taskId/members", h.taskHandler.Members)

			// Bills
			room.POST("/:id/bills", h.roomBillHandler.CreateRoomBill)
			room.GET("/:id/bills", h.roomBillHandler.GetRoomBills)
			room.GET("/:id/bills/:billId", h.roomBillHandler.GetRoomBillByID)
			room.POST("/:id/bills/:billId/shares", h.roomBillHandler.CreateRoomBillShares)
			room.GET("/:id/bills/:billId/shares", h.roomBillHandler.GetRoomBillShares)
			room.POST("/:id/bills/:billId/payments", h.roomBillHandler.CreateRoomBillPayment)
			room.POST("/:id/bills/:billId/payments/:paymentId/approve", h.roomBillHandler.ApproveRoomBillPayment)
			room.POST("/:id/bills/:billId/payments/:paymentId/reject", h.roomBillHandler.RejectRoomBillPayment)

		}

		protected.GET("/invitations", h.roomMemberHandler.GetMyInvitations)
		protected.POST("/invitations/:invitationId/accept", h.roomMemberHandler.AcceptInvitation)
		protected.POST("/invitations/:invitationId/decline", h.roomMemberHandler.DeclineInvitation)

		protected.GET("/bill-categories", h.billHandler.GetBillCategories)
	}

	router.GET("/hello", handler.Hello)
}

func SampleRouteHandler(c *gin.Context) {
	apiresponse.Error(c, apiresponse.CodeNotImplemented)
}

func registerSwagger(router *gin.Engine) {
	router.GET("/docs", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/docs/index.html") })
	ui := ginSwagger.WrapHandler(swaggerFiles.Handler)
	router.GET("/docs/*any", func(c *gin.Context) {
		if c.Param("any") == "/" {
			c.Redirect(http.StatusTemporaryRedirect, "/docs/index.html")
			return
		}
		ui(c)
	})
}
