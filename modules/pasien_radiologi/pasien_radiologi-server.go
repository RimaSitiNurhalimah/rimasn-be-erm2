package pasienradiologi

import (
	"be-erm/helper"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadiologiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienRadiologiServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRadiologiServer {
	return &PasienRadiologiServer{
		router:  router,
		db:      db,
		nc:      nc,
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

	pasienRadiologiService := NewPasienRadiologiService(s.db, s.nc)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienRadiologiController := NewPasienRadiologiController(pasienRadiologiService, tindakanService)

	pasienRadiologiRouter := s.router.Group(s.version + "/pasien-radiologi")
	{
		pasienRadiologiRouter.GET("/getlist", pasienRadiologiController.GetList)
		pasienRadiologiRouter.PUT("/update/status/:no_registrasi", pasienRadiologiController.UpdateStatus)
		pasienRadiologiRouter.GET("/getlist/selesai-layanan", pasienRadiologiController.GetListSelesaiLayanan)
		pasienRadiologiRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRadiologiController.GetByNoRegistrasi)
	}
}
