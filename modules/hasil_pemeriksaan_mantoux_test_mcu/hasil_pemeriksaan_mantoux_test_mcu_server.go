package HasilPemeriksaanMantouxTestMcu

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

	if err := db.AutoMigrate(&HasilPemeriksaanMantouxTestMcu{}); err != nil {
		return fmt.Errorf("failed to migrate hasil pemeriksaan mantoux test mcu table: %v", err)
	}
	return nil
}

type hasilPemeriksaanMantouxTestMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewHasilPemeriksaanMantouxTestMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *hasilPemeriksaanMantouxTestMcuServer {
	return &hasilPemeriksaanMantouxTestMcuServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *hasilPemeriksaanMantouxTestMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&HasilPemeriksaanMantouxTestMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanMantouxTestMcu: %v", err)
		}
	}

	service := NewHasilPemeriksaanMantouxTestMcuService(s.database, s.nc)
	controller := NewHasilPemeriksaanMantouxTestMcuController(service)

	hasilPemeriksaanMantouxTestMcuRouter := s.apiRoutes.Group(s.version + "/hasil-pemeriksaan-mantoux-test-mcu")
	{
		hasilPemeriksaanMantouxTestMcuRouter.POST("/create", controller.Create)
		hasilPemeriksaanMantouxTestMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		hasilPemeriksaanMantouxTestMcuRouter.GET("/get-list", controller.GetList)
		hasilPemeriksaanMantouxTestMcuRouter.PUT("/update", controller.Update)
		hasilPemeriksaanMantouxTestMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
