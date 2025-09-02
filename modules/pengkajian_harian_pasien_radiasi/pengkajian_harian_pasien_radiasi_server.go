package PengkajianHarianPasienRadiasi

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

	if err := db.AutoMigrate(&PengkajianHarianPasienRadiasi{}); err != nil {
		return fmt.Errorf("failed to migrate pengkajian harian pasien radiasi table: %v", err)
	}

	return nil
}

type PengkajianHarianPasienRadiasiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPengkajianHarianPasienRadiasiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PengkajianHarianPasienRadiasiServer {
	return &PengkajianHarianPasienRadiasiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PengkajianHarianPasienRadiasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianHarianPasienRadiasi{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianHarianPasienRadiasi: %v", err)
		}
	}

	service := NewPengkajianHarianPasienRadiasiService(s.db, s.nc)
	controller := NewPengkajianHarianPasienRadiasiController(service)

	router := s.router.Group(s.version + "/pengkajian-harian-pasien-radiasi")
	{
		router.POST("/create", controller.Create)
		router.GET("/get-by-id/:id", controller.GetByID)
		router.GET("/get-list", controller.GetList)
		router.PUT("/update", controller.Update)
		router.DELETE("/delete/:id", controller.Delete)
	}
}
