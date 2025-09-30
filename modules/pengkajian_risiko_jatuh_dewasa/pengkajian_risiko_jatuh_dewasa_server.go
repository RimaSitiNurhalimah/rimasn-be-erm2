package pengkajianrisikojatuhdewasa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianRisikoJatuhDewasaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewPengkajianRisikoJatuhDewasaServer creates and returns a new server instance for the fall risk assessment feature.
func NewPengkajianRisikoJatuhDewasaServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianRisikoJatuhDewasaServer {
	return &PengkajianRisikoJatuhDewasaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers for the fall risk assessment feature.
func (s *PengkajianRisikoJatuhDewasaServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// Perform auto migration if enabled in the config
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PengkajianRisikoJatuhDewasa{}); err != nil {
			log.Printf("Failed to auto migrate PengkajianRisikoJatuhDewasa: %v", err)
		}
	}

	// Initialize service and controller
	pengkajianRisikoJatuhDewasaService := NewPengkajianRisikoJatuhDewasaService(s.db)
	pengkajianRisikoJatuhDewasaController := NewPengkajianRisikoJatuhDewasaController(pengkajianRisikoJatuhDewasaService)

	// Define API routes
	pengkajianRisikoJatuhDewasaRouter := s.router.Group(s.version + "/pengkajian-risiko-jatuh-dewasa")
	{
		pengkajianRisikoJatuhDewasaRouter.POST("/create", pengkajianRisikoJatuhDewasaController.Create)
		pengkajianRisikoJatuhDewasaRouter.PUT("/update", pengkajianRisikoJatuhDewasaController.Update)
		pengkajianRisikoJatuhDewasaRouter.DELETE("/delete/:id", pengkajianRisikoJatuhDewasaController.Delete)
		pengkajianRisikoJatuhDewasaRouter.GET("/get-by-id/:id", pengkajianRisikoJatuhDewasaController.GetByID)
		pengkajianRisikoJatuhDewasaRouter.GET("/get-list", pengkajianRisikoJatuhDewasaController.GetList)
	}
}