package skrining_lanjutan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SkriningLanjutanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewSkriningLanjutanServer(router *gin.RouterGroup, db *gorm.DB) *SkriningLanjutanServer {
	return &SkriningLanjutanServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *SkriningLanjutanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SkriningLanjutan{})
		if err != nil {
			log.Printf("Failed to auto migrate SkriningLanjutan: %v", err)
		}
	}

	skriningLanjutanService := NewSkriningLanjutanService(s.db)
	skriningLanjutanController := NewSkriningLanjutanController(skriningLanjutanService)

	skriningLanjutanRouter := s.router.Group(s.version + "/erm/skrining-lanjutan")
	{
		skriningLanjutanRouter.POST("/create", skriningLanjutanController.Create)
		skriningLanjutanRouter.PUT("/update", skriningLanjutanController.Update)
		skriningLanjutanRouter.DELETE("/delete/:id", skriningLanjutanController.Delete)
		skriningLanjutanRouter.GET("/getlist", skriningLanjutanController.GetList)
		skriningLanjutanRouter.GET("/get-by-id/:id", skriningLanjutanController.GetByID)
		skriningLanjutanRouter.GET("/get-by-no-rm/:no_rm", skriningLanjutanController.GetByNoRM)
		skriningLanjutanRouter.GET("/get-by-no-registrasi/:no_registrasi", skriningLanjutanController.GetByNoRegistrasi)
	}
}
