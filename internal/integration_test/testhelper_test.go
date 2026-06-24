package integration_test

import (
	"fmt"
	"go-customer-svc/database"
	"go-customer-svc/internal/handler"
	"go-customer-svc/internal/repository"
	"go-customer-svc/internal/service"
	"log"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var testRouter *gin.Engine
var testDB *gorm.DB

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	err := godotenv.Load("../../.env.test")

	if err != nil {
		log.Fatalf("cannot load .env.test or .env.test does not exists %v", err)
		return
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to test database: %v", err)
	}

	database.NewMigrate(db).Run()

	testDB = db
	testRouter = buildRouter(db)

	os.Exit(m.Run())
}

func buildRouter(db *gorm.DB) *gin.Engine {
	engine := gin.New()
	customerRepo := repository.NewCustomerRepository(db)
	customerSvc := service.NewCustomerService(customerRepo)
	customerHdl := handler.NewCustomerHandler(customerSvc)
	customerHdl.RegisterRoute(engine)
	return engine
}

func TruncateAll(t *testing.T, tables ...string) {
	t.Helper()
	for _, table := range tables {
		if err := testDB.Exec(fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table)).Error; err != nil {
			t.Fatalf("failed to truncate %s: %v", table, err)
		}
	}
}
