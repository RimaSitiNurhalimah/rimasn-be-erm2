package PermintaanPemeriksaanSitologiMcu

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

	if err := db.AutoMigrate(&PermintaanPemeriksaanSitologiMcu{}); err != nil {
		return fmt.Errorf("failed to migrate permintaan pemeriksaan sitologi mcu table: %v", err)
	}

	return nil
}

type PermintaanPemeriksaanSitologiMcuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPermintaanPemeriksaanSitologiMcuServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PermintaanPemeriksaanSitologiMcuServer {
	return &PermintaanPemeriksaanSitologiMcuServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PermintaanPemeriksaanSitologiMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PermintaanPemeriksaanSitologiMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate PermintaanPemeriksaanSitologiMcu: %v", err)
		}
	}

	permintaanPemeriksaanSitologiMcuService := NewPermintaanPemeriksaanSitologiMcuService(s.db, s.nc)
	permintaanPemeriksaanSitologiMcuController := NewPermintaanPemeriksaanSitologiMcuController(permintaanPemeriksaanSitologiMcuService)

	permintaanPemeriksaanSitologiMcuRouter := s.router.Group(s.version + "/permintaan-pemeriksaan-sitologi-mcu")
	{
		permintaanPemeriksaanSitologiMcuRouter.POST("/create", permintaanPemeriksaanSitologiMcuController.Create)
		permintaanPemeriksaanSitologiMcuRouter.GET("/get-by-id/:id", permintaanPemeriksaanSitologiMcuController.GetByID)
		permintaanPemeriksaanSitologiMcuRouter.GET("/get-list", permintaanPemeriksaanSitologiMcuController.GetList)
		permintaanPemeriksaanSitologiMcuRouter.PUT("/update", permintaanPemeriksaanSitologiMcuController.Update)
		permintaanPemeriksaanSitologiMcuRouter.DELETE("/delete/:id", permintaanPemeriksaanSitologiMcuController.Delete)
	}
}