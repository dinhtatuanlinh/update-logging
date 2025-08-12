package restful

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
	"logging/config"
	"logging/infrastructure/redis"
	"logging/internal/delivery/restful/middleware"
	"logging/internal/delivery/restful/validation"
	"logging/internal/usecase"
	"logging/token"
	"net/http"
	"time"
)

type Server struct {
	Router     *gin.Engine
	TokenMaker token.Maker
	UseCase    usecase.UseCase
	RedisStore redis.RedisClienter
	config     config.Config
}

func NewServer(tokenMaker token.Maker, usecase usecase.UseCase, redisStore redis.RedisClienter, config config.Config) (*Server, error) {

	server := &Server{
		TokenMaker: tokenMaker,
		UseCase:    usecase,
		RedisStore: redisStore,
		config:     config,
	}

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		err := v.RegisterValidation("phoneNumberValidator", validation.PhoneNumberValidator)
		if err != nil {
			return nil, err
		}
		err = v.RegisterValidation("passwordValidator", validation.PasswordValidator)
		if err != nil {
			return nil, err
		}
		err = v.RegisterValidation("fullNameValidator", validation.FullNameValidator)
		if err != nil {
			return nil, err
		}

	}

	server.setupRouter()
	return server, nil
}

func (server *Server) setupRouter() {
	router := gin.Default()
	//router.Use(cors.Default())

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{server.config.DashboardFrontendAddress, server.config.UserFrontendAddress, "http://dashboard:3000", "http://fes:3001", "http://localhost:3000", "http://localhost:3001", "https://fes.noteatext.com"}, // ✅ specific origin only
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "x-request-id"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true, // ✅ you're sending credentials
		MaxAge:           12 * time.Hour,
	}))

	router.Use(middleware.HttpLogger())
	// Bff000000
	router.GET("/ping", func(gctx *gin.Context) {
		log.Info().Str(config.Api, "Bff000000").Caller().Msg("CreateAdmin called")
		gctx.JSON(http.StatusOK, gin.H{"message": "pong"})
	})
	// Bff000001
	router.POST("/admin", server.CreateAdminHandler)

	//authRoutes := router.Group("/").Use(middleware.AuthMiddleware(server.TokenMaker, server.RedisStore))
	server.Router = router
}

func (server *Server) Start(address string) error {
	return server.Router.Run(address)
}
