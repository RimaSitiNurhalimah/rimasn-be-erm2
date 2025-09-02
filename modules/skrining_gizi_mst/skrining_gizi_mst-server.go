package skrining_gizi_mst

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SkriningGiziMSTServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewSkriningGiziMSTServer(router *gin.RouterGroup, db *gorm.DB) *SkriningGiziMSTServer {
	return &SkriningGiziMSTServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *SkriningGiziMSTServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SkriningGiziMST{})
		if err != nil {
			log.Printf("Failed to auto migrate SkriningGiziMST: %v", err)
		}
	}

	// komen

	skriningGiziMSTService := NewSkriningGiziMSTService(s.db)
	skriningGiziMSTController := NewSkriningGiziMSTController(skriningGiziMSTService)

	skriningGiziMSTRouter := s.router.Group(s.version + "/erm/skrining-gizi-mst")
	{
		skriningGiziMSTRouter.POST("/create", skriningGiziMSTController.Create)
		skriningGiziMSTRouter.PUT("/update", skriningGiziMSTController.Update)
		skriningGiziMSTRouter.DELETE("/delete/:id", skriningGiziMSTController.Delete)
		skriningGiziMSTRouter.GET("/getlist", skriningGiziMSTController.GetList)
		skriningGiziMSTRouter.GET("/get-by-id/:id", skriningGiziMSTController.GetByID)
		skriningGiziMSTRouter.GET("/get-by-no-rm/:no_rm", skriningGiziMSTController.GetByNoRM)
		skriningGiziMSTRouter.GET("/get-by-no-registrasi/:no_registrasi", skriningGiziMSTController.GetByNoRegistrasi)
	}
}
