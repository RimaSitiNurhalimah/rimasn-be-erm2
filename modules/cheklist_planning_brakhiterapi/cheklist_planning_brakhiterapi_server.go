package CheklistPlanningBrakhiterapi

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

	if err := db.AutoMigrate(&CheklistPlanningBrakhiterapi{}); err != nil {
		return fmt.Errorf("failed to migrate cheklist planning brakhiterapi table: %v", err)
	}

	return nil
}

type CheklistPlanningBrakhiterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCheklistPlanningBrakhiterapiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CheklistPlanningBrakhiterapiServer {
	return &CheklistPlanningBrakhiterapiServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CheklistPlanningBrakhiterapiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CheklistPlanningBrakhiterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate CheklistPlanningBrakhiterapi: %v", err)
		}
	}

	service := NewCheklistPlanningBrakhiterapiService(s.db, s.nc)
	controller := NewCheklistPlanningBrakhiterapiController(service)

	router := s.router.Group(s.version + "/cheklist-planning-brakhiterapi")
	{
		router.POST("/create", controller.Create)
		router.GET("/get-by-id/:id", controller.GetByID)
		router.GET("/get-list", controller.GetList)
		router.PUT("/update", controller.Update)
		router.DELETE("/delete/:id", controller.Delete)
	}
}
