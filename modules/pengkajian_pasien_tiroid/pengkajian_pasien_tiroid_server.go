package PengkajianPasienTiroid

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

	if err := db.AutoMigrate(&PengkajianPasienTiroid{}); err != nil {
		return fmt.Errorf("failed to migrate pengkajian pasien tiroid table: %v", err)
	}

	return nil
}

type PengkajianPasienTiroidServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPengkajianPasienTiroidServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PengkajianPasienTiroidServer {
	return &PengkajianPasienTiroidServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PengkajianPasienTiroidServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianPasienTiroid{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianPasienTiroid: %v", err)
		}
	}

	// Inisialisasi service dan controller
	pengkajianService := NewPengkajianPasienTiroidService(s.db, s.nc)
	pengkajianController := NewPengkajianPasienTiroidController(pengkajianService)

	// Inisialisasi endpoint API
	pengkajianRouter := s.router.Group(s.version + "/pengkajian-pasien-tiroid")
	{
		pengkajianRouter.POST("/create", pengkajianController.Create)
		pengkajianRouter.GET("/get-by-id/:id", pengkajianController.GetByID)
		pengkajianRouter.GET("/get-list", pengkajianController.GetList)
		pengkajianRouter.PUT("/update", pengkajianController.Update)
		pengkajianRouter.DELETE("/delete/:id", pengkajianController.Delete)
	}
}