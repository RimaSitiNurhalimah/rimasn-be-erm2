package formulir_rj_fisik_rehab

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LayananKedokteranFisikDanRehabilitasiMcuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewLayananKedokteranFisikDanRehabilitasiMcuServer creates and returns a new server instance.
func NewLayananKedokteranFisikDanRehabilitasiMcuServer(router *gin.RouterGroup, db *gorm.DB) *LayananKedokteranFisikDanRehabilitasiMcuServer {
	return &LayananKedokteranFisikDanRehabilitasiMcuServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *LayananKedokteranFisikDanRehabilitasiMcuServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&LayananKedokteranFisikDanRehabilitasiMcu{}); err != nil {
			log.Printf("Failed to auto migrate LayananKedokteranFisikDanRehabilitasiMcu: %v", err)
		}
	}

	// Initialize service and controller
	layananKedokteranFisikDanRehabilitasiMcuService := NewLayananKedokteranFisikDanRehabilitasiMcuService(s.db)
	layananKedokteranFisikDanRehabilitasiMcuController := NewLayananKedokteranFisikDanRehabilitasiMcuController(layananKedokteranFisikDanRehabilitasiMcuService)

	// Define API routes
	layananKedokteranFisikDanRehabilitasiMcuRouter := s.router.Group(s.version + "/layanan-kedokteran-fisik-dan-rehabilitasi-mcu")
	{
		layananKedokteranFisikDanRehabilitasiMcuRouter.POST("/create", layananKedokteranFisikDanRehabilitasiMcuController.Create)
		layananKedokteranFisikDanRehabilitasiMcuRouter.PUT("/update", layananKedokteranFisikDanRehabilitasiMcuController.Update)
		layananKedokteranFisikDanRehabilitasiMcuRouter.DELETE("/delete/:id", layananKedokteranFisikDanRehabilitasiMcuController.Delete)
		layananKedokteranFisikDanRehabilitasiMcuRouter.GET("/get-by-id/:id", layananKedokteranFisikDanRehabilitasiMcuController.GetByID)
		layananKedokteranFisikDanRehabilitasiMcuRouter.GET("/get-list", layananKedokteranFisikDanRehabilitasiMcuController.GetList)
	}
}
