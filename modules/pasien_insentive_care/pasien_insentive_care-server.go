package pasieninsentivecare

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienInsentiveCareServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
	config  *helper.Config
}

func NewPasienInsentiveCareServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, config *helper.Config) *PasienInsentiveCareServer {
	return &PasienInsentiveCareServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
		config:  config,
	}
}

func (s *PasienInsentiveCareServer) Init() {
	// Initialize SIMRS client
	simrsClient := simrs_client.NewClient(s.config.SimrsBaseUrl, s.config.Apig, s.config.Token)

	if s.config.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienInsentiveCare{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienInsentiveCare: %v", err)
		}
	}

	pasienInsentiveCareService := NewPasienInsentiveCareService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienInsentiveCareController := NewPasienInsentiveCareController(pasienInsentiveCareService, tindakanService)

	pasienInsentiveCareRouter := s.router.Group(s.version + "/pasien-insentive-care")
	{
		pasienInsentiveCareRouter.GET("/getlist", pasienInsentiveCareController.GetList)
		pasienInsentiveCareRouter.PUT("/update/status/:no_registrasi", pasienInsentiveCareController.UpdateStatus)
		pasienInsentiveCareRouter.GET("/getlist/selesai-layanan", pasienInsentiveCareController.GetListSelesaiLayanan)
		pasienInsentiveCareRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienInsentiveCareController.GetByNoRegistrasi)
	}
}
