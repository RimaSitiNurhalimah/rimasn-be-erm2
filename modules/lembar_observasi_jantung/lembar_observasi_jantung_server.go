package LembarObservasiJantung

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AutoMigrate untuk LembarObservasiJantung
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&LembarObservasiJantung{}); err != nil {
		return fmt.Errorf("failed to migrate lembar observasi jantung table: %v", err)
	}

	return nil
}

type LembarObservasiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

// ✅ Perbaikan: tambahkan version ke constructor
func NewLembarObservasiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, version string) *LembarObservasiJantungServer {
	return &LembarObservasiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: version,
	}
}

func (s *LembarObservasiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&LembarObservasiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate LembarObservasiJantung: %v", err)
		}
	}

	// Service & Controller
	lembarObservasiJantungService := NewLembarObservasiJantungService(s.db, s.nc)
	lembarObservasiJantungController := NewLembarObservasiJantungController(lembarObservasiJantungService)

	// Routing
	lembarObservasiJantungRouter := s.router.Group(s.version + "/lembar-observasi-jantung")
	{
		lembarObservasiJantungRouter.POST("/create", lembarObservasiJantungController.Create)
		lembarObservasiJantungRouter.GET("/get-by-id/:id", lembarObservasiJantungController.GetByID)
		lembarObservasiJantungRouter.GET("/get-list", lembarObservasiJantungController.GetList)
		lembarObservasiJantungRouter.PUT("/update", lembarObservasiJantungController.Update)
		lembarObservasiJantungRouter.DELETE("/delete/:id", lembarObservasiJantungController.Delete)
	}
}
