package CeklistKeselamatanPasienJantung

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

	if err := db.AutoMigrate(&CeklistKeselamatanPasienJantung{}); err != nil {
		return fmt.Errorf("failed to migrate ceklist keselamatan pasien jantung table: %v", err)
	}

	return nil
}

type CeklistKeselamatanPasienJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCeklistKeselamatanPasienJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CeklistKeselamatanPasienJantungServer {
	return &CeklistKeselamatanPasienJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CeklistKeselamatanPasienJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CeklistKeselamatanPasienJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate CeklistKeselamatanPasienJantung: %v", err)
		}
	}

	// Service & Controller
	ceklistKeselamatanPasienJantungService := NewCeklistKeselamatanPasienJantungService(s.db, s.nc)
	ceklistKeselamatanPasienJantungController := NewCeklistKeselamatanPasienJantungController(ceklistKeselamatanPasienJantungService)

	// Routing
	ceklistKeselamatanPasienJantungRouter := s.router.Group(s.version + "/ceklist-keselamatan-pasien-jantung")
	{
		ceklistKeselamatanPasienJantungRouter.POST("/create", ceklistKeselamatanPasienJantungController.Create)
		ceklistKeselamatanPasienJantungRouter.GET("/get-by-id/:id", ceklistKeselamatanPasienJantungController.GetByID)
		ceklistKeselamatanPasienJantungRouter.GET("/get-list", ceklistKeselamatanPasienJantungController.GetList)
		ceklistKeselamatanPasienJantungRouter.PUT("/update", ceklistKeselamatanPasienJantungController.Update)
		ceklistKeselamatanPasienJantungRouter.DELETE("/delete/:id", ceklistKeselamatanPasienJantungController.Delete)
	}
}
