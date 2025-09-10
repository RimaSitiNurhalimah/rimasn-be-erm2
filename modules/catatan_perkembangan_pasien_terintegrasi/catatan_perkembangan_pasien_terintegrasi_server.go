package CatatanPerkembanganPasienTerintegrasi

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

	if err := db.AutoMigrate(&CatatanPerkembanganPasienTerintegrasi{}); err != nil {
		return fmt.Errorf("failed to migrate catatan_perkembangan_pasien_terintegrasi table: %v", err)
	}

	return nil
}

type CatatanPerkembanganPasienTerintegrasiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCatatanPerkembanganPasienTerintegrasiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CatatanPerkembanganPasienTerintegrasiServer {
	return &CatatanPerkembanganPasienTerintegrasiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CatatanPerkembanganPasienTerintegrasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CatatanPerkembanganPasienTerintegrasi{})
		if err != nil {
			log.Printf("Failed to auto migrate CatatanPerkembanganPasienTerintegrasi: %v", err)
		}
	}

	
	service := NewCatatanPerkembanganPasienTerintegrasiService(s.db, s.nc)
	controller := NewCatatanPerkembanganPasienTerintegrasiController(service)

	route := s.router.Group(s.version + "/catatan-perkembangan-pasien-terintegrasi")
	{
		route.POST("/create", controller.Create)
		route.GET("/get-by-id/:id", controller.GetByID)
		route.GET("/get-list", controller.GetList)
		route.PUT("/update", controller.Update)
		route.DELETE("/delete/:id", controller.Delete)
	}
}
