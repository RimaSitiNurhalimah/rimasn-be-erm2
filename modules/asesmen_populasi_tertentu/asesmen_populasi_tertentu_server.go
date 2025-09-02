package asesmenpopulasitertentu

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenPopulasiTertentuServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenPopulasiTertentuServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenPopulasiTertentuServer {
	return &AsesmenPopulasiTertentuServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenPopulasiTertentuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenPopulasiTertentu{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenPopulasiTertentu: %v", err)
		}
	}
	
	asesmenService := NewAsesmenPopulasiTertentuService(s.db)
	asesmenController := NewAsesmenPopulasiTertentuController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-populasi-tertentu")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/get-by-id/:id", asesmenController.GetByID)
		asesmenRouter.GET("/get-list", asesmenController.GetList)
	}
}