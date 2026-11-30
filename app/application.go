package app

import (
	"AuthService/config"
	dbconfig "AuthService/config/db"
	"AuthService/controller"
	repo "AuthService/db/repository"
	"AuthService/router"
	"AuthService/services"
	"fmt"
	"net/http"
	"time"
)

type Application struct {
	Config Config
}

type Config struct {
	Address         string
	JWTSecret       []byte
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

func NewConfig() (*Config, error) {
	secret, err := config.GetJWTSecret()
	if err != nil {
		return nil, err
	}
	port := config.GetString("PORT")
	accessTokenTTL := time.Duration(config.GetInt("ACCESS_TOKEN_TTL_MINUTES")) * time.Minute
	refreshTokenTTL := time.Duration(config.GetInt("REFRESH_TOKEN_TTL_HOURS")) * time.Hour

	return &Config{
		Address:         port,
		JWTSecret:       secret,
		AccessTokenTTL:  accessTokenTTL,
		RefreshTokenTTL: refreshTokenTTL,
	}, nil
}

func NewApplication(cfg Config) *Application {
	return &Application{Config: cfg}
}

func (app *Application) Run() error {
	database, err := dbconfig.CreateDB()
	if err != nil {
		return err
	}
	storage := repo.NewStorage(database)

	userService := services.NewUserService(storage.UserRepository, storage.RefreshTokenRepository, storage.RoleRepository, app.Config.JWTSecret, app.Config.AccessTokenTTL, app.Config.RefreshTokenTTL)
	roleService := services.NewRoleService(storage.RoleRepository)
	permissionService := services.NewPermissionService(storage.PermissionRepository)

	userController := controller.NewUserController(userService)
	roleController := controller.NewRoleController(roleService)
	permissionController := controller.NewPermissionController(permissionService)
	oauthController := controller.NewOAuthController(userService, config.GetGoogleOAuthConfig())

	userRouter := router.NewUserRouter(router.UserRouterConfig{
		Users:             userController,
		PermissionChecker: roleService,
		JWTSecret:         app.Config.JWTSecret,
	})

	authRouter := router.NewAuthRouter(router.AuthRouterConfig{
		Users:     userController,
		OAuth:     oauthController,
		JWTSecret: app.Config.JWTSecret,
	})

	gatewayRouter := router.NewGatewayRouter(router.GatewayRouterConfig{
		JWTSecret:           app.Config.JWTSecret,
		ProxyBaseURL:        "http://localhost:5005",
		HotelProxyBaseURL:   config.GetStringOrDefault("HOTEL_SERVICE_URL", "http://localhost:3000"),
		BookingProxyBaseURL: config.GetStringOrDefault("BOOKING_SERVICE_URL", "http://localhost:5005"),
	})

	permissionRouter := router.NewPermissionRouter(router.PermissionRouterConfig{
		Permissions:       permissionController,
		PermissionChecker: roleService,
		JWTSecret:         app.Config.JWTSecret,
	})

	roleRouter := router.NewRoleRouter(router.RoleRouterConfig{
		Roles:             roleController,
		Permissions:       permissionController,
		PermissionChecker: roleService,
		JWTSecret:         app.Config.JWTSecret,
	})

	server := http.Server{
		Addr:         app.Config.Address,
		Handler:      router.SetupRouter(userRouter, authRouter, gatewayRouter, permissionRouter, roleRouter),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  5 * time.Second,
	}
	fmt.Println("Starting server on", app.Config.Address)
	return server.ListenAndServe()
}
