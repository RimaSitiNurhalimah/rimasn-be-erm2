package HasilPemeriksaanObgynMcu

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

	if err := db.AutoMigrate(&HasilPemeriksaanObgynMcu{}); err != nil {
		return fmt.Errorf("failed to migrate hasil pemeriksaan obgyn mcu table: %v", err)
	}

	return nil
}

type HasilPemeriksaanObgynMcuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewHasilPemeriksaanObgynMcuServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *HasilPemeriksaanObgynMcuServer {
	return &HasilPemeriksaanObgynMcuServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *HasilPemeriksaanObgynMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&HasilPemeriksaanObgynMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanObgynMcu: %v", err)
		}
	}

	// Service & Controller
	hasilPemeriksaanObgynMcuService := NewHasilPemeriksaanObgynMcuService(s.db, s.nc)
	hasilPemeriksaanObgynMcuController := NewHasilPemeriksaanObgynMcuController(hasilPemeriksaanObgynMcuService)

	// Routing
	hasilPemeriksaanObgynMcuRouter := s.router.Group(s.version + "/hasil-pemeriksaan-obgyn-mcu")
	{
		hasilPemeriksaanObgynMcuRouter.POST("/create", hasilPemeriksaanObgynMcuController.Create)
		hasilPemeriksaanObgynMcuRouter.GET("/get-by-id/:id", hasilPemeriksaanObgynMcuController.GetByID)
		hasilPemeriksaanObgynMcuRouter.GET("/get-list", hasilPemeriksaanObgynMcuController.GetList)
		hasilPemeriksaanObgynMcuRouter.PUT("/update", hasilPemeriksaanObgynMcuController.Update)
		hasilPemeriksaanObgynMcuRouter.DELETE("/delete/:id", hasilPemeriksaanObgynMcuController.Delete)
	}
}
