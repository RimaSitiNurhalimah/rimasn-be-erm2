package PengkajianRawatJalanMata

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

	if err := db.AutoMigrate(&PengkajianRawatJalanMata{}); err != nil {
		return fmt.Errorf("failed to migrate pengkajian rawat jalan mata table: %v", err)
	}

	return nil
}

type PengkajianRawatJalanMataServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPengkajianRawatJalanMataServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PengkajianRawatJalanMataServer {
	return &PengkajianRawatJalanMataServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PengkajianRawatJalanMataServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianRawatJalanMata{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianRawatJalanMata: %v", err)
		}
	}

	// Service & Controller
	pengkajianService := NewPengkajianRawatJalanMataService(s.db, s.nc)
	pengkajianController := NewPengkajianRawatJalanMataController(pengkajianService)

	// Routing
	pengkajianRouter := s.router.Group(s.version + "/pengkajian-rawat-jalan-mata")
	{
		pengkajianRouter.POST("/create", pengkajianController.Create)
		pengkajianRouter.GET("/get-by-id/:id", pengkajianController.GetByID)
		pengkajianRouter.GET("/get-list", pengkajianController.GetList)
		pengkajianRouter.PUT("/update", pengkajianController.Update)
		pengkajianRouter.DELETE("/delete/:id", pengkajianController.Delete)
	}
}
