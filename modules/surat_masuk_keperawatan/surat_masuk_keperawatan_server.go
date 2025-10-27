package suratmasukkeperawatan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SuratMasukKeperawatanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewSuratMasukKeperawatanServer creates and returns a new server instance for the nursing admission letter feature.
func NewSuratMasukKeperawatanServer(router *gin.RouterGroup, db *gorm.DB) *SuratMasukKeperawatanServer {
	return &SuratMasukKeperawatanServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers for the nursing admission letter feature.
func (s *SuratMasukKeperawatanServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&SuratMasukKeperawatan{}); err != nil {
			log.Printf("Failed to auto migrate SuratMasukKeperawatan: %v", err)
		}
	}

	// Initialize service and controller
	suratMasukKeperawatanService := NewSuratMasukKeperawatanService(s.db)
	suratMasukKeperawatanController := NewSuratMasukKeperawatanController(suratMasukKeperawatanService)

	// Define API routes
	suratMasukKeperawatanRouter := s.router.Group(s.version + "/surat-masuk-keperawatan")
	{
		suratMasukKeperawatanRouter.POST("/create", suratMasukKeperawatanController.Create)
		suratMasukKeperawatanRouter.PUT("/update", suratMasukKeperawatanController.Update)
		suratMasukKeperawatanRouter.DELETE("/delete/:id", suratMasukKeperawatanController.Delete)
		suratMasukKeperawatanRouter.GET("/get-by-id/:id", suratMasukKeperawatanController.GetByID)
		suratMasukKeperawatanRouter.GET("/get-list", suratMasukKeperawatanController.GetList)
	}
}
