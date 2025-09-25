package pasienigd

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienIGDServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
	config  *helper.Config
}

func NewPasienIGDServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, config *helper.Config) *PasienIGDServer {
	return &PasienIGDServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
		config:  config,
	}
}

func (s *PasienIGDServer) Init() {
	simrsClient := simrs_client.NewClient(s.config.SimrsBaseUrl, s.config.Apig, s.config.Token)

	if s.config.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienIgd{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}

	pasienIGDService := NewPasienIGDService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienIGDController := NewPasienIGDController(pasienIGDService, tindakanService)

	pasienIGDRouter := s.router.Group(s.version + "/pasienigd")
	{
		pasienIGDRouter.GET("/getlist/pasienigd", pasienIGDController.GetList)
		pasienIGDRouter.GET("/count", pasienIGDController.GetCount)
		pasienIGDRouter.GET("/getlist/pasienselesai", pasienIGDController.GetListPasienSelesai)
		pasienIGDRouter.PUT("/update/status/:no_registrasi", pasienIGDController.UpdateStatus)
		pasienIGDRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienIGDController.GetPasienByNoRegistrasiHandler)
		pasienIGDRouter.PUT("/update-status-spri/:no_sep", pasienIGDController.UpdateStatusSpri)
		pasienIGDRouter.GET("/getlist-all", pasienIGDController.GetListKhususCasemix)
		pasienIGDRouter.PUT("/buka-layanan/:no_registrasi", pasienIGDController.BukaLayanan)
		pasienIGDRouter.PUT("/batal-layanan/:no_registrasi", pasienIGDController.BatalLayanan)
		pasienIGDRouter.PUT("/selesai-layanan/:no_registrasi", pasienIGDController.SelesaiLayanan)
	}
}
