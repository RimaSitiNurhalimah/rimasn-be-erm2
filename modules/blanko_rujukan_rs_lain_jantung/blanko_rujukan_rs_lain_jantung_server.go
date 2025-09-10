package BlankoRujukanRsLainJantung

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

	if err := db.AutoMigrate(&BlankoRujukanRsLainJantung{}); err != nil {
		return fmt.Errorf("failed to migrate blanko rujukan rs lain jantung table: %v", err)
	}

	return nil
}

type BlankoRujukanRsLainJantungServer struct {
	router *gin.RouterGroup
	db *gorm.DB
	nc *nats.Conn
	version string
}

func NewBlankoRujukanRsLainJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *BlankoRujukanRsLainJantungServer {
	return &BlankoRujukanRsLainJantungServer{
		router: router,
		db: db,
		nc: nc,
		version: "/v1.0",
	}
}

func (s *BlankoRujukanRsLainJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&BlankoRujukanRsLainJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate BlankoRujukanRsLainJantung: %v", err)
		}
	}

	// Service & Controller
	blankoService := NewBlankoRujukanRsLainJantungService(s.db, s.nc)
	blankoController := NewBlankoRujukanRsLainJantungController(blankoService)

	// Routing
	blankoRouter := s.router.Group(s.version + "/blanko-rujukan-rs-lain-jantung")
	{
		blankoRouter.POST("/create", blankoController.Create)
		blankoRouter.GET("/get-by-id/:id", blankoController.GetByID)
		blankoRouter.GET("/get-list", blankoController.GetList)
		blankoRouter.PUT("/update", blankoController.Update)
		blankoRouter.DELETE("/delete/:id", blankoController.Delete)
	}
}