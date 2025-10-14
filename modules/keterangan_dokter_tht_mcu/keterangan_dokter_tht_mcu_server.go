package KeteranganDokterThtMcu

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AutoMigrate
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&KeteranganDokterThtMcu{}); err != nil {
		return fmt.Errorf("failed to migrate keterangan dokter THT MCU table: %v", err)
	}
	return nil
}

// Server struct
type keteranganDokterThtMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

// Constructor
func NewKeteranganDokterThtMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *keteranganDokterThtMcuServer {
	return &keteranganDokterThtMcuServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

// Init routes and migration
func (s *keteranganDokterThtMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&KeteranganDokterThtMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate KeteranganDokterThtMcu: %v", err)
		}
	}

	service := NewKeteranganDokterThtMcuService(s.database, s.nc)
	controller := NewKeteranganDokterThtMcuController(service)

	keteranganDokterThtMcuRouter := s.apiRoutes.Group(s.version + "/keterangan-dokter-tht-mcu")
	{
		keteranganDokterThtMcuRouter.POST("/create", controller.Create)
		keteranganDokterThtMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		keteranganDokterThtMcuRouter.GET("/get-list", controller.GetList)
		keteranganDokterThtMcuRouter.PUT("/update", controller.Update)
		keteranganDokterThtMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
