package rencana_kontrol_pasien_umum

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

	if err := db.AutoMigrate(&RencanaKontrolPasienUmum{}); err != nil {
		return fmt.Errorf("failed to migrate rencana kontrol table: %v", err)
	}

	return nil
}

type RencanaKontrolPasienUmumServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewRencanaKontrolPasienUmumServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *RencanaKontrolPasienUmumServer {
	return &RencanaKontrolPasienUmumServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *RencanaKontrolPasienUmumServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&RencanaKontrolPasienUmum{})
		if err != nil {
			log.Printf("Failed to auto migrate RencanaKontrolPasienUmum: %v", err)
		}
	}
	rencanaKontrolPasienUmumService := NewRencanaKontrolPasienUmumService(s.db, s.nc)
	rencanaKontrolPasienUmumController := NewRencanaKontrolPasienUmumController(rencanaKontrolPasienUmumService)

	rencanaKontrolRouter := s.router.Group(s.version + "/rencana-kontrol-pasien-umum")
	{
		rencanaKontrolRouter.POST("/create", rencanaKontrolPasienUmumController.Create)
		rencanaKontrolRouter.GET("/get-by-no-registrasi/:no_registrasi", rencanaKontrolPasienUmumController.GetByNoRegistrasi)
		rencanaKontrolRouter.GET("/get-by-no-rm/:no_rm", rencanaKontrolPasienUmumController.GetByNoRm)
		rencanaKontrolRouter.GET("/getlist", rencanaKontrolPasienUmumController.GetList)
		rencanaKontrolRouter.PUT("/update", rencanaKontrolPasienUmumController.Update)

	}
}
