package formulirpembatalanoperasi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FormulirPembatalanOperasiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewFormulirPembatalanOperasiServer creates and returns a new server instance.
func NewFormulirPembatalanOperasiServer(router *gin.RouterGroup, db *gorm.DB) *FormulirPembatalanOperasiServer {
	return &FormulirPembatalanOperasiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *FormulirPembatalanOperasiServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&FormulirPembatalanOperasi{}); err != nil {
			log.Printf("Failed to auto migrate FormulirPembatalanOperasi: %v", err)
		}
	}

	// Initialize service and controller
	service := NewFormulirPembatalanOperasiService(s.db)
	controller := NewFormulirPembatalanOperasiController(service)

	// Define API routes
	pembatalanRouter := s.router.Group(s.version + "/formulir-pembatalan-operasi")
	{
		pembatalanRouter.POST("/create", controller.Create)
		pembatalanRouter.PUT("/update", controller.Update)
		pembatalanRouter.DELETE("/delete/:id", controller.Delete)
		pembatalanRouter.GET("/get-by-id/:id", controller.GetByID)
		pembatalanRouter.GET("/get-list", controller.GetList)
	}
}
