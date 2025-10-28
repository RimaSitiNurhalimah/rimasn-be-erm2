package pasienmcu

import (
	"be-erm/helper"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienMCUServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienMCUServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienMCUServer {
	return &PasienMCUServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienMCUServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienMCU{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienMCU: %v", err)
		}
	}

	pasienMCUService := NewPasienMCUService(s.db, s.nc)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienMCUController := NewPasienMCUController(pasienMCUService, tindakanService)

	pasienMCURouter := s.router.Group(s.version + "/pasien-mcu")
	{
		pasienMCURouter.GET("/getlist", pasienMCUController.GetList)
		pasienMCURouter.PUT("/update/status/:no_registrasi", pasienMCUController.UpdateStatus)
		pasienMCURouter.PUT("/update/status-khusus/:no_registrasi/:kd_unit_layanan", pasienMCUController.UpdateStatusKhusus)
		pasienMCURouter.GET("/getlist/by-no-registrasi-khusus/:no_registrasi/:kd_unit_layanan", pasienMCUController.GetByNoRegistrasiKhusus)
		pasienMCURouter.GET("/getlist/selesai-layanan", pasienMCUController.GetListSelesaiLayanan)
		pasienMCURouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienMCUController.GetByNoRegistrasiWithOrderLab)
	}
}
