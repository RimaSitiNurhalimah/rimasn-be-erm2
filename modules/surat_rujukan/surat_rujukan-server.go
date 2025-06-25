package surat_rujukan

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

	if err := db.AutoMigrate(&SuratRujukan{}); err != nil {
		return fmt.Errorf("failed to migrate surat rujukan table: %v", err)
	}

	return nil
}

type SuratRujukanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewSuratRujukanServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *SuratRujukanServer {
	return &SuratRujukanServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *SuratRujukanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SuratRujukan{})
		if err != nil {
			log.Printf("Failed to auto migrate SuratRujukan: %v", err)
		}
	}
	suratRujukanService := NewSuratRujukanService(s.db, s.nc)
	suratRujukanController := NewSuratRujukanController(suratRujukanService)

	suratRujukanRouter := s.router.Group(s.version + "/surat-rujukan")
	{
		suratRujukanRouter.POST("/create", suratRujukanController.Create)
		suratRujukanRouter.GET("/get-by-no-registrasi/:no_registrasi", suratRujukanController.GetByNoRegistrasi)
		suratRujukanRouter.GET("/get-by-no-rm/:no_rm", suratRujukanController.GetByNoRm)
		suratRujukanRouter.GET("/getlist", suratRujukanController.GetList)
		suratRujukanRouter.PUT("/update", suratRujukanController.Update)
		suratRujukanRouter.DELETE("/delete/:no_registrasi", suratRujukanController.Delete)
	}
}
