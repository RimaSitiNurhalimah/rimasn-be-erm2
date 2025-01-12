package pasienkemoterapi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienKemoterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienKemoterapiServer(router *gin.RouterGroup, db *gorm.DB) *PasienKemoterapiServer {
	return &PasienKemoterapiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienKemoterapiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.db.AutoMigrate(&PasienKemoterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienKemoterapi: %v", err)
		}
	}

	pasienKemoterapiService := NewPasienKemoterapiService(s.db)
	pasienKemoterapiController := NewPasienKemoterapiController(pasienKemoterapiService)

	pasienKemoterapiRouter := s.router.Group(s.version + "/pasienkemoterapi")
	{
		pasienKemoterapiRouter.GET("/getlist", pasienKemoterapiController.GetList)
		pasienKemoterapiRouter.PUT("/update/status/:no_registrasi", pasienKemoterapiController.UpdateStatus)
	}
}
