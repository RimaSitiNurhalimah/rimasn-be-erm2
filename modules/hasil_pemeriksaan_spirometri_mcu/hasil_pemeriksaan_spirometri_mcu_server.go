package hasilpemeriksaanspirometrimcu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HasilPemeriksaanSpirometriMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewHasilPemeriksaanSpirometriMCUServer creates and returns a new server instance.
func NewHasilPemeriksaanSpirometriMCUServer(router *gin.RouterGroup, db *gorm.DB) *HasilPemeriksaanSpirometriMCUServer {
	return &HasilPemeriksaanSpirometriMCUServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *HasilPemeriksaanSpirometriMCUServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&HasilPemeriksaanSpirometriMCU{}); err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanSpirometriMCU: %v", err)
		}
	}

	// Initialize service and controller
	service := NewHasilPemeriksaanSpirometriMCUService(s.db)
	controller := NewHasilPemeriksaanSpirometriMCUController(service)

	// Define API routes
	spirometriRouter := s.router.Group(s.version + "/hasil-pemeriksaan-spirometri-mcu")
	{
		spirometriRouter.POST("/create", controller.Create)
		spirometriRouter.PUT("/update", controller.Update)
		spirometriRouter.DELETE("/delete/:id", controller.Delete)
		spirometriRouter.GET("/get-by-id/:id", controller.GetByID)
		spirometriRouter.GET("/get-list", controller.GetList)
	}
}
