package pasienhemodialisa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienHemodialisaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienHemodialisaServer(router *gin.RouterGroup, db *gorm.DB) *PasienHemodialisaServer {
	return &PasienHemodialisaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienHemodialisaServer) Init() {

	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienHemodialisa{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pasienHemodialisaService := NewPasienHemodialisaService(s.db)
	pasienHemodialisaController := NewPasienHemodialisaController(pasienHemodialisaService)

	pasienHemodialisaRouter := s.router.Group(s.version + "/pasienhemodialisa")
	{
		pasienHemodialisaRouter.GET("/getlist", pasienHemodialisaController.GetList)
		pasienHemodialisaRouter.PUT("/update/status/:no_registrasi", pasienHemodialisaController.UpdateStatus)
	}
}
