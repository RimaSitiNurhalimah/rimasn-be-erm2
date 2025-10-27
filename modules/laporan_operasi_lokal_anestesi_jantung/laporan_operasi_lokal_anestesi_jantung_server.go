package LaporanOperasiLokalAnestesiJantung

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

	if err := db.AutoMigrate(&LaporanOperasiLokalAnestesiJantung{}); err != nil {
		return fmt.Errorf("failed to migrate laporan operasi lokal anestesi jantung table: %v", err)
	}

	return nil
}

type LaporanOperasiLokalAnestesiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewLaporanOperasiLokalAnestesiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *LaporanOperasiLokalAnestesiJantungServer {
	return &LaporanOperasiLokalAnestesiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *LaporanOperasiLokalAnestesiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&LaporanOperasiLokalAnestesiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate LaporanOperasiLokalAnestesiJantung: %v", err)
		}
	}

	// Service & Controller
	laporanOperasiLokalAnestesiJantungService := NewLaporanOperasiLokalAnestesiJantungService(s.db, s.nc)
	laporanOperasiLokalAnestesiJantungController := NewLaporanOperasiLokalAnestesiJantungController(laporanOperasiLokalAnestesiJantungService)

	// Routing
	laporanOperasiLokalAnestesiJantungRouter := s.router.Group(s.version + "/laporan-operasi-lokal-anestesi-jantung")
	{
		laporanOperasiLokalAnestesiJantungRouter.POST("/create", laporanOperasiLokalAnestesiJantungController.Create)
		laporanOperasiLokalAnestesiJantungRouter.GET("/get-by-id/:id", laporanOperasiLokalAnestesiJantungController.GetByID)
		laporanOperasiLokalAnestesiJantungRouter.GET("/get-list", laporanOperasiLokalAnestesiJantungController.GetList)
		laporanOperasiLokalAnestesiJantungRouter.PUT("/update", laporanOperasiLokalAnestesiJantungController.Update)
		laporanOperasiLokalAnestesiJantungRouter.DELETE("/delete/:id", laporanOperasiLokalAnestesiJantungController.Delete)
	}
}
