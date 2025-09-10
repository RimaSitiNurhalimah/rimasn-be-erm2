package AsesmenDokterPoliTht

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AutoMigrate berfungsi untuk migrasi skema tabel ke database
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&AsesmenDokterPoliTht{}); err != nil {
		return fmt.Errorf("failed to migrate asesmen dokter poli tht table: %v", err)
	}

	return nil
}

type AsesmenDokterPoliThtServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewAsesmenDokterPoliThtServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *AsesmenDokterPoliThtServer {
	return &AsesmenDokterPoliThtServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

// Init berfungsi untuk menginisialisasi service, controller, dan routing
func (s *AsesmenDokterPoliThtServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenDokterPoliTht{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenDokterPoliTht: %v", err)
		}
	}
	
	asesmenService := NewAsesmenDokterPoliThtService(s.db, s.nc)
	asesmenController := NewAsesmenDokterPoliThtController(asesmenService)

	// Routing
	asesmenRouter := s.router.Group(s.version + "/asesmen-dokter-poli-tht")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.GET("/get-by-id/:id", asesmenController.GetByID)
		asesmenRouter.GET("/get-list", asesmenController.GetList)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
	}
}