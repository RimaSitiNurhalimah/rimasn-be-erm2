package cheklistkeselamatanpasien

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CheklistKeselamatanPasienServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewCheklistKeselamatanPasienServer creates and returns a new server instance.
func NewCheklistKeselamatanPasienServer(router *gin.RouterGroup, db *gorm.DB) *CheklistKeselamatanPasienServer {
	return &CheklistKeselamatanPasienServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *CheklistKeselamatanPasienServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&CheklistKeselamatanPasien{}); err != nil {
			log.Printf("Failed to auto migrate CheklistKeselamatanPasien: %v", err)
		}
	}

	// Initialize service and controller
	service := NewCheklistKeselamatanPasienService(s.db)
	controller := NewCheklistKeselamatanPasienController(service)

	// Define API routes
	cheklistRouter := s.router.Group(s.version + "/cheklist-keselamatan-pasien")
	{
		cheklistRouter.POST("/create", controller.Create)
		cheklistRouter.PUT("/update", controller.Update)
		cheklistRouter.DELETE("/delete/:id", controller.Delete)
		cheklistRouter.GET("/get-by-id/:id", controller.GetByID)
		cheklistRouter.GET("/get-list", controller.GetList)
	}
}
