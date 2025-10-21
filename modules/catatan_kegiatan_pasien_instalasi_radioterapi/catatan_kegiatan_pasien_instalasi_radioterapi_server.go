package CatatanKegiatanPasienInstalasiRadioterapi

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

	if err := db.AutoMigrate(&CatatanKegiatanPasienInstalasiRadioterapi{}); err != nil {
		return fmt.Errorf("failed to migrate catatan kegiatan pasien radioterapi table: %v", err)
	}
	return nil
}

type CatatanKegiatanPasienInstalasiRadioterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCatatanKegiatanPasienInstalasiRadioterapiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CatatanKegiatanPasienInstalasiRadioterapiServer {
	return &CatatanKegiatanPasienInstalasiRadioterapiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CatatanKegiatanPasienInstalasiRadioterapiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CatatanKegiatanPasienInstalasiRadioterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate CatatanKegiatanPasienInstalasiRadioterapi: %v", err)
		}
	}

	service := NewCatatanKegiatanPasienInstalasiRadioterapiService(s.db, s.nc)
	controller := NewCatatanKegiatanPasienInstalasiRadioterapiController(service)

	router := s.router.Group(s.version + "/catatan-kegiatan-pasien-instalasi-radioterapi")
	{
		router.POST("/create", controller.Create)
		router.GET("/get-by-id/:id", controller.GetByID)
		router.GET("/get-list", controller.GetList)
		router.PUT("/update", controller.Update)
		router.DELETE("/delete/:id", controller.Delete)
	}
}
