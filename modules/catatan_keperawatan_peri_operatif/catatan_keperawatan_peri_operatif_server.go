package catatankeperawatanperioperatif

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatatanKeperawatanPeriOperatifServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewCatatanKeperawatanPeriOperatifServer creates and returns a new server instance.
func NewCatatanKeperawatanPeriOperatifServer(router *gin.RouterGroup, db *gorm.DB) *CatatanKeperawatanPeriOperatifServer {
	return &CatatanKeperawatanPeriOperatifServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *CatatanKeperawatanPeriOperatifServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&CatatanKeperawatanPeriOperatif{}); err != nil {
			log.Printf("Failed to auto migrate CatatanKeperawatanPeriOperatif: %v", err)
		}
	}

	// Initialize service and controller
	service := NewCatatanKeperawatanPeriOperatifService(s.db)
	controller := NewCatatanKeperawatanPeriOperatifController(service)

	// Define API routes
	ckpoRouter := s.router.Group(s.version + "/catatan-keperawatan-peri-operatif")
	{
		ckpoRouter.POST("/create", controller.Create)
		ckpoRouter.PUT("/update", controller.Update)
		ckpoRouter.DELETE("/delete/:id", controller.Delete)
		ckpoRouter.GET("/get-by-id/:id", controller.GetByID)
		ckpoRouter.GET("/get-list", controller.GetList)
	}
}
