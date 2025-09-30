package lembarkonsultasi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LembarKonsultasiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewLembarKonsultasiServer creates and returns a new server instance for the consultation sheet feature.
func NewLembarKonsultasiServer(router *gin.RouterGroup, db *gorm.DB) *LembarKonsultasiServer {
	return &LembarKonsultasiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers for the consultation sheet feature.
func (s *LembarKonsultasiServer) Init() {
	// Load environment configuration
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&LembarKonsultasi{}); err != nil {
			log.Printf("Failed to auto migrate LembarKonsultasi: %v", err)
		}
	}


	lembarKonsultasiService := NewLembarKonsultasiService(s.db)
	lembarKonsultasiController := NewLembarKonsultasiController(lembarKonsultasiService)


	lembarKonsultasiRouter := s.router.Group(s.version + "/lembar-konsultasi")
	{
		lembarKonsultasiRouter.POST("/create", lembarKonsultasiController.Create)
		lembarKonsultasiRouter.PUT("/update", lembarKonsultasiController.Update)
		lembarKonsultasiRouter.DELETE("/delete/:id", lembarKonsultasiController.Delete)
		lembarKonsultasiRouter.GET("/get-by-id/:id", lembarKonsultasiController.GetByID)
		lembarKonsultasiRouter.GET("/get-list", lembarKonsultasiController.GetList)
	}
}
