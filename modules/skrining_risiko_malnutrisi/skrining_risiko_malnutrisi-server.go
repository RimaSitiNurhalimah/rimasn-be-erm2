package skrining_risiko_malnutrisi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SkriningRisikoMalnutrisiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewSkriningRisikoMalnutrisiServer(router *gin.RouterGroup, db *gorm.DB) *SkriningRisikoMalnutrisiServer {
	return &SkriningRisikoMalnutrisiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *SkriningRisikoMalnutrisiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SkriningRisikoMalnutrisi{})
		if err != nil {
			log.Printf("Failed to auto migrate SkriningRisikoMalnutrisi: %v", err)
		}
	}

	skriningRisikoMalnutrisiService := NewSkriningRisikoMalnutrisiService(s.db)
	skriningRisikoMalnutrisiController := NewSkriningRisikoMalnutrisiController(skriningRisikoMalnutrisiService)

	skriningRisikoMalnutrisiRouter := s.router.Group(s.version + "/erm/skrining-risiko-malnutrisi")
	{
		skriningRisikoMalnutrisiRouter.POST("/create", skriningRisikoMalnutrisiController.Create)
		skriningRisikoMalnutrisiRouter.PUT("/update", skriningRisikoMalnutrisiController.Update)
		skriningRisikoMalnutrisiRouter.DELETE("/delete/:id", skriningRisikoMalnutrisiController.Delete)
		skriningRisikoMalnutrisiRouter.GET("/getlist", skriningRisikoMalnutrisiController.GetList)
		skriningRisikoMalnutrisiRouter.GET("/get-by-id/:id", skriningRisikoMalnutrisiController.GetByID)
		skriningRisikoMalnutrisiRouter.GET("/get-by-no-rm/:no_rm", skriningRisikoMalnutrisiController.GetByNoRM)
		skriningRisikoMalnutrisiRouter.GET("/get-by-no-registrasi/:no_registrasi", skriningRisikoMalnutrisiController.GetByNoRegistrasi)
	}
}
