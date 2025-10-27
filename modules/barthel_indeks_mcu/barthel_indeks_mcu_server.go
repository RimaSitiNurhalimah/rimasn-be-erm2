package BarthelIndeksMcu

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AutoMigrate schema + table
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&BarthelIndeksMcu{}); err != nil {
		return fmt.Errorf("failed to migrate barthel indeks mcu table: %v", err)
	}
	return nil
}

type barthelIndeksMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

// Constructor server
func NewBarthelIndeksMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *barthelIndeksMcuServer {
	return &barthelIndeksMcuServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

// Init routes
func (s *barthelIndeksMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Migrate jika diaktifkan
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&BarthelIndeksMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate BarthelIndeksMcu: %v", err)
		}
	}

	// Init service dan controller
	service := NewBarthelIndeksMcuService(s.database, s.nc)
	controller := NewBarthelIndeksMcuController(service)

	// Routing API
	barthelIndeksMcuRouter := s.apiRoutes.Group(s.version + "/barthel-indeks-mcu")
	{
		barthelIndeksMcuRouter.POST("/create", controller.Create)
		barthelIndeksMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		barthelIndeksMcuRouter.GET("/get-list", controller.GetList)
		barthelIndeksMcuRouter.PUT("/update", controller.Update)
		barthelIndeksMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
