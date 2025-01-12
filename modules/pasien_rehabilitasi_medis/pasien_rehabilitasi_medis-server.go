package pasienrehabilitasimedis

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienRehabilitasiMedisServer(router *gin.RouterGroup, db *gorm.DB) *PasienRehabilitasiMedisServer {
	return &PasienRehabilitasiMedisServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienRehabilitasiMedisServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienRehabilitasiMedis{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pasienRehabilitasiMedisService := NewPasienRehabilitasiMedisService(s.db)
	pasienRehabilitasiMedisController := NewPasienRehabilitasiMedisController(pasienRehabilitasiMedisService)

	pasienRehabilitasiMedisRouter := s.router.Group(s.version + "/pasienrehabilitasimedis")
	{
		pasienRehabilitasiMedisRouter.GET("/getlist", pasienRehabilitasiMedisController.GetList)
		pasienRehabilitasiMedisRouter.PUT("/update/status/:no_registrasi", pasienRehabilitasiMedisController.UpdateStatus)
	}
}
