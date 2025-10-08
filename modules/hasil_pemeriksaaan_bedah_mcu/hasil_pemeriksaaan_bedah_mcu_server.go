package HasilPemeriksaanBedahMcu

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

	if err := db.AutoMigrate(&HasilPemeriksaanBedahMcu{}); err != nil {
		return fmt.Errorf("failed to migrate hasil pemeriksaan bedah mcu table: %v", err)
	}

	return nil
}

type HasilPemeriksaanBedahMcuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewHasilPemeriksaanBedahMcuServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *HasilPemeriksaanBedahMcuServer {
	return &HasilPemeriksaanBedahMcuServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *HasilPemeriksaanBedahMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&HasilPemeriksaanBedahMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanBedahMcu: %v", err)
		}
	}

	// Service & Controller
	hasilPemeriksaanBedahMcuService := NewHasilPemeriksaanBedahMcuService(s.db, s.nc)
	hasilPemeriksaanBedahMcuController := NewHasilPemeriksaanBedahMcuController(hasilPemeriksaanBedahMcuService)

	// Routing
	hasilPemeriksaanBedahMcuRouter := s.router.Group(s.version + "/hasil-pemeriksaan-bedah-mcu")
	{
		hasilPemeriksaanBedahMcuRouter.POST("/create", hasilPemeriksaanBedahMcuController.Create)
		hasilPemeriksaanBedahMcuRouter.GET("/get-by-id/:id", hasilPemeriksaanBedahMcuController.GetByID)
		hasilPemeriksaanBedahMcuRouter.GET("/get-list", hasilPemeriksaanBedahMcuController.GetList)
		hasilPemeriksaanBedahMcuRouter.PUT("/update", hasilPemeriksaanBedahMcuController.Update)
		hasilPemeriksaanBedahMcuRouter.DELETE("/delete/:id", hasilPemeriksaanBedahMcuController.Delete)
	}
}
