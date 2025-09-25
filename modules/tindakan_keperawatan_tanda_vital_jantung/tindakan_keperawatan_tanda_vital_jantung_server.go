package TindakanKeperawatanTandaVitalJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanTandaVitalJantungServer interface {
	Init()
}

type tindakanKeperawatanTandaVitalJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewTindakanKeperawatanTandaVitalJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) TindakanKeperawatanTandaVitalJantungServer {
	return &tindakanKeperawatanTandaVitalJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *tindakanKeperawatanTandaVitalJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&TindakanKeperawatanTandaVitalJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate TindakanKeperawatanTandaVitalJantung: %v", err)
		}
	}

	service := NewTindakanKeperawatanTandaVitalJantungService(s.database, s.nc)
	controller := NewTindakanKeperawatanTandaVitalJantungController(service)

	// Routing
	tindakanKeperawatanTandaVitalJantungRouter := s.apiRoutes.Group(s.version + "/tindakan-keperawatan-tanda-vital-jantung")
	{
		tindakanKeperawatanTandaVitalJantungRouter.POST("/create", controller.Create)
		tindakanKeperawatanTandaVitalJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		tindakanKeperawatanTandaVitalJantungRouter.GET("/get-list", controller.GetList)
		tindakanKeperawatanTandaVitalJantungRouter.PUT("/update", controller.Update)
		tindakanKeperawatanTandaVitalJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
