package thallasemia

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ThallasemiaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewThallasemiaServer(router *gin.RouterGroup, db *gorm.DB) *ThallasemiaServer {
	return &ThallasemiaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *ThallasemiaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Thallasemia{})
		if err != nil {
			log.Printf("Failed to auto migrate Thallasemia: %v", err)
		}
	}

	thallasemiaService := NewThallasemiaService(s.db)
	thallasemiaController := NewThallasemiaController(thallasemiaService)

	thallasemiaRouter := s.router.Group(s.version + "/thallasemia")
	{
		thallasemiaRouter.POST("/create", thallasemiaController.Create)
		thallasemiaRouter.PUT("/update", thallasemiaController.Update)
		thallasemiaRouter.DELETE("/delete/:id", thallasemiaController.Delete)
		thallasemiaRouter.GET("/getlist", thallasemiaController.GetList)
		thallasemiaRouter.GET("/getbyid/:id", thallasemiaController.GetByID)
		thallasemiaRouter.GET("/getbynorm/:no_rm", thallasemiaController.GetByNoRM)
		thallasemiaRouter.GET("/getbynoregistrasi/:no_registrasi", thallasemiaController.GetByNoRegistrasi)
	}
}
