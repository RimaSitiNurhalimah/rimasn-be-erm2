package StatusAnestesiJantung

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

	if err := db.AutoMigrate(&StatusAnestesiJantung{}); err != nil {
		return fmt.Errorf("failed to migrate status anestesi jantung table: %v", err)
	}

	return nil
}

type StatusAnestesiJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewStatusAnestesiJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *StatusAnestesiJantungServer {
	return &StatusAnestesiJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *StatusAnestesiJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&StatusAnestesiJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate StatusAnestesiJantung: %v", err)
		}
	}

	// Service & Controller
	statusAnestesiService := NewStatusAnestesiJantungService(s.db, s.nc)
	statusAnestesiController := NewStatusAnestesiJantungController(statusAnestesiService)

	// Routing
	statusAnestesiRouter := s.router.Group(s.version + "/status-anestesi-jantung")
	{
		statusAnestesiRouter.POST("/create", statusAnestesiController.Create)
		statusAnestesiRouter.GET("/get-by-id/:id", statusAnestesiController.GetByID)
		statusAnestesiRouter.GET("/get-list", statusAnestesiController.GetList)
		statusAnestesiRouter.PUT("/update", statusAnestesiController.Update)
		statusAnestesiRouter.DELETE("/delete/:id", statusAnestesiController.Delete)
	}
}
