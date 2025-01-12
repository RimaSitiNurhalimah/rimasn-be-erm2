package pasienradiologi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienRadiologiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienRadiologiServer(router *gin.RouterGroup, db *gorm.DB) *PasienRadiologiServer {
	return &PasienRadiologiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienRadiologiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.db.AutoMigrate(&PasienRadiologi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienRadiologi: %v", err)
		}
	}

	pasienRadiologiService := NewPasienRadiologiService(s.db)
	pasienRadiologiController := NewPasienRadiologiController(pasienRadiologiService)

	pasienRadiologiRouter := s.router.Group(s.version + "/pasienradiologi")
	{
		pasienRadiologiRouter.GET("/getlist", pasienRadiologiController.GetList)
		pasienRadiologiRouter.PUT("/update/status/:no_registrasi", pasienRadiologiController.UpdateStatus)
	}
}
