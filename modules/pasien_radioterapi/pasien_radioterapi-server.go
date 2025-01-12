package pasienradioterapi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienRadioterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienRadioterapiServer(router *gin.RouterGroup, db *gorm.DB) *PasienRadioterapiServer {
	return &PasienRadioterapiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienRadioterapiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.db.AutoMigrate(&PasienRadioterapi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienRadiologi: %v", err)
		}
	}

	pasienRadioterapiService := NewPasienRadioterapiService(s.db)
	pasienRadioterapiController := NewPasienRadioterapiController(pasienRadioterapiService)

	pasienRadioterapiRouter := s.router.Group(s.version + "/pasienradioterapi")
	{
		pasienRadioterapiRouter.GET("/getlist", pasienRadioterapiController.GetList)
		pasienRadioterapiRouter.PUT("/update/status/:no_registrasi", pasienRadioterapiController.UpdateStatus)
	}
}
