package asesmen_kefarmasian

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenKefarmasianServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenKefarmasianServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenKefarmasianServer {
	return &AsesmenKefarmasianServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenKefarmasianServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenKefarmasian{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenKefarmasian: %v", err)
		}
	}

	asesmenKefarmasianService := NewAsesmenKefarmasianService(s.db)
	asesmenKefarmasianController := NewAsesmenKefarmasianController(asesmenKefarmasianService)

	asesmenKefarmasianRouter := s.router.Group(s.version + "/erm/asesmen-kefarmasian")
	{
		asesmenKefarmasianRouter.POST("/create", asesmenKefarmasianController.Create)
		asesmenKefarmasianRouter.PUT("/update", asesmenKefarmasianController.Update)
		asesmenKefarmasianRouter.DELETE("/delete/:id", asesmenKefarmasianController.Delete)
		asesmenKefarmasianRouter.GET("/getlist", asesmenKefarmasianController.GetList)
		asesmenKefarmasianRouter.GET("/get-by-id/:id", asesmenKefarmasianController.GetByID)
		asesmenKefarmasianRouter.GET("/get-by-no-rm/:no_rm", asesmenKefarmasianController.GetByNoRM)
		asesmenKefarmasianRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenKefarmasianController.GetByNoRegistrasi)
	}
}
