package PemeriksaanLabMkMcu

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

	if err := db.AutoMigrate(&PemeriksaanLabMkMcu{}); err != nil {
		return fmt.Errorf("failed to migrate pemeriksaan lab mk mcu table: %v", err)
	}

	return nil
}

type PemeriksaanLabMkMcuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPemeriksaanLabMkMcuServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PemeriksaanLabMkMcuServer {
	return &PemeriksaanLabMkMcuServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PemeriksaanLabMkMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PemeriksaanLabMkMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate PemeriksaanLabMkMcu: %v", err)
		}
	}

	// Service & Controller
	pemeriksaanLabMkMcuService := NewPemeriksaanLabMkMcuService(s.db, s.nc)
	pemeriksaanLabMkMcuController := NewPemeriksaanLabMkMcuController(pemeriksaanLabMkMcuService)

	// Routing
	pemeriksaanLabMkMcuRouter := s.router.Group(s.version + "/pemeriksaan-lab-mk-mcu")
	{
		pemeriksaanLabMkMcuRouter.POST("/create", pemeriksaanLabMkMcuController.Create)
		pemeriksaanLabMkMcuRouter.GET("/get-by-id/:id", pemeriksaanLabMkMcuController.GetByID)
		pemeriksaanLabMkMcuRouter.GET("/get-list", pemeriksaanLabMkMcuController.GetList)
		pemeriksaanLabMkMcuRouter.PUT("/update", pemeriksaanLabMkMcuController.Update)
		pemeriksaanLabMkMcuRouter.DELETE("/delete/:id", pemeriksaanLabMkMcuController.Delete)
	}
}