package TindakanKeperawatanKebutuhanDasarManusiaJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKebutuhanDasarManusiaJantungServer interface {
	Init()
}

type tindakanKeperawatanKebutuhanDasarManusiaJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewTindakanKeperawatanKebutuhanDasarManusiaJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) TindakanKeperawatanKebutuhanDasarManusiaJantungServer {
	return &tindakanKeperawatanKebutuhanDasarManusiaJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *tindakanKeperawatanKebutuhanDasarManusiaJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&TindakanKeperawatanKebutuhanDasarManusiaJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate TindakanKeperawatanKebutuhanDasarManusiaJantung: %v", err)
		}
	}

	service := NewTindakanKeperawatanKebutuhanDasarManusiaJantungService(s.database, s.nc)
	controller := NewTindakanKeperawatanKebutuhanDasarManusiaJantungController(service)

	// Routing
	tindakanKeperawatanKebutuhanDasarManusiaJantungRouter := s.apiRoutes.Group(s.version + "/tindakan-keperawatan-kebutuhan-dasar-manusia-jantung")
	{
		tindakanKeperawatanKebutuhanDasarManusiaJantungRouter.POST("/create", controller.Create)
		tindakanKeperawatanKebutuhanDasarManusiaJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		tindakanKeperawatanKebutuhanDasarManusiaJantungRouter.GET("/get-list", controller.GetList)
		tindakanKeperawatanKebutuhanDasarManusiaJantungRouter.PUT("/update", controller.Update)
		tindakanKeperawatanKebutuhanDasarManusiaJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
