package catatanedukasiterintegrasipasienkeluarga

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatatanEdukasiTerintegrasiPasienKeluargaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewCatatanEdukasiTerintegrasiPasienKeluargaServer creates and returns a new server instance.
func NewCatatanEdukasiTerintegrasiPasienKeluargaServer(router *gin.RouterGroup, db *gorm.DB) *CatatanEdukasiTerintegrasiPasienKeluargaServer {
	return &CatatanEdukasiTerintegrasiPasienKeluargaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *CatatanEdukasiTerintegrasiPasienKeluargaServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&CatatanEdukasiTerintegrasiPasienKeluarga{}); err != nil {
			log.Printf("Failed to auto migrate CatatanEdukasiTerintegrasiPasienKeluarga: %v", err)
		}
	}

	// Initialize service and controller
	service := NewCatatanEdukasiTerintegrasiPasienKeluargaService(s.db)
	controller := NewCatatanEdukasiTerintegrasiPasienKeluargaController(service)

	// Define API routes
	edukasiRouter := s.router.Group(s.version + "/catatan-edukasi-terintegrasi-pasien-keluarga")
	{
		edukasiRouter.POST("/create", controller.Create)
		edukasiRouter.PUT("/update", controller.Update)
		edukasiRouter.DELETE("/delete/:id", controller.Delete)
		edukasiRouter.GET("/get-by-id/:id", controller.GetByID)
		edukasiRouter.GET("/get-list", controller.GetList)
	}
}
