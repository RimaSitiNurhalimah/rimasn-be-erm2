package TindakanKeperawatanKolaborasiCPOJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKolaborasiCPOJantungServer interface {
	Init()
}

type tindakanKeperawatanKolaborasiCPOJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewTindakanKeperawatanKolaborasiCPOJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) TindakanKeperawatanKolaborasiCPOJantungServer {
	return &tindakanKeperawatanKolaborasiCPOJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *tindakanKeperawatanKolaborasiCPOJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&TindakanKeperawatanKolaborasiCPOJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate TindakanKeperawatanKolaborasiCPOJantung: %v", err)
		}
	}

	service := NewTindakanKeperawatanKolaborasiCPOJantungService(s.database, s.nc)
	controller := NewTindakanKeperawatanKolaborasiCPOJantungController(service)

	// Routing
	tindakanKeperawatanKolaborasiCPOJantungRouter := s.apiRoutes.Group(s.version + "/tindakan-keperawatan-kolaborasi-cpo-jantung")
	{
		tindakanKeperawatanKolaborasiCPOJantungRouter.POST("/create", controller.Create)
		tindakanKeperawatanKolaborasiCPOJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		tindakanKeperawatanKolaborasiCPOJantungRouter.GET("/get-list", controller.GetList)
		tindakanKeperawatanKolaborasiCPOJantungRouter.PUT("/update", controller.Update)
		tindakanKeperawatanKolaborasiCPOJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
