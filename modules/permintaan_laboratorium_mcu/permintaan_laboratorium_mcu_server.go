package PermintaanLaboratoriumMcu

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)


func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&PermintaanLaboratoriumMcu{}); err != nil {
		return fmt.Errorf("failed to migrate permintaan laboratorium mcu table: %v", err)
	}
	return nil
}

// Struktur utama untuk server
type permintaanLaboratoriumMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

// Constructor
func NewPermintaanLaboratoriumMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *permintaanLaboratoriumMcuServer {
	return &permintaanLaboratoriumMcuServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

// Inisialisasi route dan migrasi
func (s *permintaanLaboratoriumMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&PermintaanLaboratoriumMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate PermintaanLaboratoriumMcu: %v", err)
		}
	}

	service := NewPermintaanLaboratoriumMcuService(s.database, s.nc)
	controller := NewPermintaanLaboratoriumMcuController(service)

	permintaanLaboratoriumMcuRouter := s.apiRoutes.Group(s.version + "/permintaan-laboratorium-mcu")
	{
		permintaanLaboratoriumMcuRouter.POST("/create", controller.Create)
		permintaanLaboratoriumMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		permintaanLaboratoriumMcuRouter.GET("/get-list", controller.GetList)
		permintaanLaboratoriumMcuRouter.PUT("/update", controller.Update)
		permintaanLaboratoriumMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
