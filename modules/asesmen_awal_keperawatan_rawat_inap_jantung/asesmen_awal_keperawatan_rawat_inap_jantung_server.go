package AsesmenAwalKeperawatanRawatInapJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type AsesmenAwalKeperawatanRawatInapJantungServer interface {
	Init()
}

type asesmenAwalKeperawatanRawatInapJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewAsesmenAwalKeperawatanRawatInapJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) AsesmenAwalKeperawatanRawatInapJantungServer {
	return &asesmenAwalKeperawatanRawatInapJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *asesmenAwalKeperawatanRawatInapJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&AsesmenAwalKeperawatanRawatInapJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalKeperawatanRawatInapJantung: %v", err)
		}
	}

	service := NewAsesmenAwalKeperawatanRawatInapJantungService(s.database, s.nc)
	controller := NewAsesmenAwalKeperawatanRawatInapJantungController(service)

	// Perubahan pada endpoint group
	asesmenAwalKeperawatanRawatInapJantungRouter := s.apiRoutes.Group("/v1.0/erm/asesmen-awal-keperawatan-rawat-inap-jantung")
	{
		asesmenAwalKeperawatanRawatInapJantungRouter.POST("/create", controller.Create)
		asesmenAwalKeperawatanRawatInapJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		asesmenAwalKeperawatanRawatInapJantungRouter.GET("/get-list", controller.GetList)
		asesmenAwalKeperawatanRawatInapJantungRouter.PUT("/update", controller.Update)
		asesmenAwalKeperawatanRawatInapJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}