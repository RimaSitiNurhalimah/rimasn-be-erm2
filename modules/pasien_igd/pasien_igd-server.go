package pasienigd

import (
	"be-erm/helper"
	"log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PasienIGDServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPasienIGDServer(router *gin.RouterGroup, db *gorm.DB) *PasienIGDServer {
	return &PasienIGDServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PasienIGDServer) Init() {

	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.db.AutoMigrate(&PasienIgd{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}
	pasienIGDService := NewPasienIGDService(s.db)
	pasienIGDController := NewPasienIGDController(pasienIGDService)

	pasienIGDRouter := s.router.Group(s.version + "/pasienigd")
	{
		pasienIGDRouter.GET("/getlist/pasienigd", pasienIGDController.GetList)
		pasienIGDRouter.GET("/getlist/pasienselesai", pasienIGDController.GetListPasienSelesai)
		pasienIGDRouter.PUT("/update/status/:no_registrasi", pasienIGDController.UpdateStatus)
		pasienIGDRouter.GET("/getlist/by-no-registrasi/:no_registrasi",pasienIGDController.GetPasienByNoRegistrasiHandler)
	}
}
