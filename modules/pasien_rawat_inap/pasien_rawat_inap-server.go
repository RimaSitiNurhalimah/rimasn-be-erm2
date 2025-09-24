package pasienrawatinap

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatInapServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
	config  *helper.Config
}

func NewPasienRawatInapServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, config *helper.Config) *PasienRawatInapServer {
	return &PasienRawatInapServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
		config:  config,
	}
}

func (s *PasienRawatInapServer) Init() {
	// Inisialisasi SIMRS client
	simrsClient := simrs_client.NewClient(s.config.SimrsBaseUrl, s.config.Apig, s.config.Token)

	if s.config.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienRawatInap{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienRawatInap: %v", err)
		}
	}

	tindakanService := tindakan.NewTindakanService(s.db, s.nc)

	// Inject simrsClient ke service
	pasienRawatInapService := NewPasienRawatInapService(s.db, s.nc, simrsClient)
	pasienRawatInapController := NewPasienRawatInapController(pasienRawatInapService, tindakanService)

	pasienRawatInapRouter := s.router.Group(s.version + "/pasien-rawat-inap")
	{
		pasienRawatInapRouter.GET("/getlist", pasienRawatInapController.GetList)
		pasienRawatInapRouter.GET("/count", pasienRawatInapController.GetCount)
		pasienRawatInapRouter.PUT("/update/status/:no_registrasi", pasienRawatInapController.UpdateStatus)
		pasienRawatInapRouter.GET("/getlist/selesai-layanan", pasienRawatInapController.GetListSelesaiLayanan)
		pasienRawatInapRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienRawatInapController.GetByNoRegistrasi)
		pasienRawatInapRouter.GET("/getlist-all", pasienRawatInapController.GetListKhususCasemix)
		pasienRawatInapRouter.GET("/get-by-no-referensi/:no_referensi", pasienRawatInapController.GetByNoReferensi)
		pasienRawatInapRouter.PUT("/buka-layanan/:no_registrasi", pasienRawatInapController.BukaLayanan)
		pasienRawatInapRouter.PUT("/batal-layanan/:no_registrasi", pasienRawatInapController.BatalLayanan)
		pasienRawatInapRouter.PUT("/selesai-layanan/:no_registrasi", pasienRawatInapController.SelesaiLayanan)
	}
}
