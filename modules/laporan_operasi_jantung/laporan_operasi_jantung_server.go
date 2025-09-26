package LaporanOperasiJantung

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

	if err := db.AutoMigrate(&LaporanOperasiJantung{}); err != nil {
		return fmt.Errorf("failed to migrate laporan operasi jantung table: %v", err)
	}

	return nil
}

type LaporanOperasiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanOperasiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanOperasiJantungServer {
	return &LaporanOperasiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanOperasiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&LaporanOperasiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate LaporanOperasiJantung: %v", err)
		}
	}

	// Service & Controller
	laporanOperasiJantungService := NewLaporanOperasiJantungService(s.db, s.nc)
	laporanOperasiJantungController := NewLaporanOperasiJantungController(laporanOperasiJantungService)

	// Routing
	laporanOperasiJantungRouter := s.router.Group(s.version + "/laporan-operasi-jantung")
	{
		laporanOperasiJantungRouter.POST("/create", laporanOperasiJantungController.Create)
		laporanOperasiJantungRouter.GET("/get-by-id/:id", laporanOperasiJantungController.GetByID)
		laporanOperasiJantungRouter.GET("/get-list", laporanOperasiJantungController.GetList)
		laporanOperasiJantungRouter.PUT("/update", laporanOperasiJantungController.Update)
		laporanOperasiJantungRouter.DELETE("/delete/:id", laporanOperasiJantungController.Delete)
	}
}