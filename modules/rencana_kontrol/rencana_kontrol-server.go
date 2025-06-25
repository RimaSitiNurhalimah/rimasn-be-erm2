package rencana_kontrol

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

	if err := db.AutoMigrate(&RencanaKontrol{}); err != nil {
		return fmt.Errorf("failed to migrate rencana kontrol table: %v", err)
	}

	return nil
}

type RencanaKontrolServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewRencanaKontrolServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *RencanaKontrolServer {
	return &RencanaKontrolServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *RencanaKontrolServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&RencanaKontrol{})
		if err != nil {
			log.Printf("Failed to auto migrate RencanaKontrol: %v", err)
		}
	}
	rencanaKontrolService := NewRencanaKontrolService(s.db, s.nc)
	rencanaKontrolController := NewRencanaKontrolController(rencanaKontrolService)

	rencanaKontrolRouter := s.router.Group(s.version + "/rencana-kontrol")
	{
		rencanaKontrolRouter.POST("/create", rencanaKontrolController.Create)
		rencanaKontrolRouter.GET("/get-by-no-registrasi/:no_registrasi", rencanaKontrolController.GetByNoRegistrasi)
		rencanaKontrolRouter.GET("/get-by-no-rm/:no_rm", rencanaKontrolController.GetByNoRm)
		rencanaKontrolRouter.GET("/getlist", rencanaKontrolController.GetList)
		rencanaKontrolRouter.PUT("/update", rencanaKontrolController.Update)
		rencanaKontrolRouter.GET("/get-by-no-kontrol/:no_kontrol", rencanaKontrolController.GetByNoKontrol)
		rencanaKontrolRouter.DELETE("/delete/:no_kontrol", rencanaKontrolController.Delete)
	}
}
