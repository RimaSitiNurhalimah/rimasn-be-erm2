package formulirtandaterimaleaflet

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FormulirTandaTerimaLeafletServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewFormulirTandaTerimaLeafletServer(router *gin.RouterGroup, db *gorm.DB) *FormulirTandaTerimaLeafletServer {
	return &FormulirTandaTerimaLeafletServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}


func (s *FormulirTandaTerimaLeafletServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}


	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&FormulirTandaTerimaLeaflet{}); err != nil {
			log.Printf("Failed to auto migrate FormulirTandaTerimaLeaflet: %v", err)
		}
	}

	service := NewFormulirTandaTerimaLeafletService(s.db)
	controller := NewFormulirTandaTerimaLeafletController(service)

	// Define API routes
	formulirRouter := s.router.Group(s.version + "/formulir-tanda-terima-leaflet")
	{
		formulirRouter.POST("/create", controller.Create)
		formulirRouter.PUT("/update", controller.Update)
		formulirRouter.DELETE("/delete/:id", controller.Delete)
		formulirRouter.GET("/get-by-id/:id", controller.GetByID)
		formulirRouter.GET("/get-list", controller.GetList)
	}
}
