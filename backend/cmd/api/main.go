package main

import (
	"log"
	"sociomile-backend/internal/config"
	handler "sociomile-backend/internal/delivery/http"
	"sociomile-backend/internal/entity"
	"sociomile-backend/internal/repository/mysql"
	"sociomile-backend/internal/usecase"
	"sociomile-backend/pkg/auth"
	"sociomile-backend/pkg/database"
	myMiddleware "sociomile-backend/pkg/middleware"

	_ "sociomile-backend/docs" // required for swaggo

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"gorm.io/gorm"
)

// @title           Sociomile API
// @version         1.0
// @description     API documentation for Sociomile Backend.
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.url     http://www.swagger.io/support
// @contact.email   support@swagger.io

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	cfg := config.LoadConfig()

	db, err := database.NewMySQLConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(
		&entity.Tenant{},
		&entity.User{},
		&entity.Customer{},
		&entity.Conversation{},
		&entity.Message{},
		&entity.Ticket{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	seedData(db)

	userRepo := mysql.NewUserRepository(db)
	convRepo := mysql.NewConversationRepository(db)
	msgRepo := mysql.NewMessageRepository(db)
	custRepo := mysql.NewCustomerRepository(db)
	ticketRepo := mysql.NewTicketRepository(db)
	analyticsRepo := mysql.NewAnalyticsRepository(db)

	authUseCase := usecase.NewAuthUseCase(userRepo, cfg)
	convUseCase := usecase.NewConversationUseCase(convRepo, msgRepo, custRepo)
	ticketUseCase := usecase.NewTicketUseCase(ticketRepo, convRepo)
	analyticsUseCase := usecase.NewAnalyticsUseCase(analyticsRepo)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	jwtMiddleware := myMiddleware.JWTAuth(cfg)

	protected := e.Group("")
	protected.Use(jwtMiddleware)

	handler.NewAuthHandler(e, authUseCase)
	handler.NewConversationHandler(e, protected, convUseCase)
	handler.NewTicketHandler(protected, ticketUseCase)
	handler.NewAnalyticsHandler(protected, analyticsUseCase)

	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Routes
	e.GET("/", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"message": "Sociomile Backend"})
	})

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}

func seedData(db *gorm.DB) {
	var count int64
	db.Model(&entity.Tenant{}).Count(&count)
	if count == 0 {
		tenantID := uuid.New().String()
		tenant := entity.Tenant{
			ID:   tenantID,
			Name: "Demo Corp",
		}
		db.Create(&tenant)

		hashedPassword, _ := auth.HashPassword("password123")
		agent := entity.User{
			ID:       uuid.New().String(),
			TenantID: tenantID,
			Email:    "agent@demo.com",
			Password: hashedPassword,
			Name:     "Agent Smith",
			Role:     "agent",
		}
		db.Create(&agent)

		admin := entity.User{
			ID:       uuid.New().String(),
			TenantID: tenantID,
			Email:    "admin@demo.com",
			Password: hashedPassword,
			Name:     "Admin User",
			Role:     "admin",
		}
		db.Create(&admin)

		log.Println("Seeded default tenant and users")
	}
}
