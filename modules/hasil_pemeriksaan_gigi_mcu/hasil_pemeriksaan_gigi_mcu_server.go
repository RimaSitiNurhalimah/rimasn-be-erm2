package HasilPemeriksaanGigiMcu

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

	if err := db.AutoMigrate(&HasilPemeriksaanGigiMcu{}); err != nil {
		return fmt.Errorf("failed to migrate hasil pemeriksaan gigi mcu table: %v", err)
	}
	return nil
}

type hasilPemeriksaanGigiMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewHasilPemeriksaanGigiMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *hasilPemeriksaanGigiMcuServer {
	return &hasilPemeriksaanGigiMcuServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *hasilPemeriksaanGigiMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&HasilPemeriksaanGigiMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanGigiMcu: %v", err)
		}
	}

	service := NewHasilPemeriksaanGigiMcuService(s.database, s.nc)
	controller := NewHasilPemeriksaanGigiMcuController(service)

	hasilPemeriksaanGigiMcuRouter := s.apiRoutes.Group(s.version + "/hasil-pemeriksaan-gigi-mcu")
	{
		hasilPemeriksaanGigiMcuRouter.POST("/create", controller.Create)
		hasilPemeriksaanGigiMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		hasilPemeriksaanGigiMcuRouter.GET("/get-list", controller.GetList)
		hasilPemeriksaanGigiMcuRouter.PUT("/update", controller.Update)
		hasilPemeriksaanGigiMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
