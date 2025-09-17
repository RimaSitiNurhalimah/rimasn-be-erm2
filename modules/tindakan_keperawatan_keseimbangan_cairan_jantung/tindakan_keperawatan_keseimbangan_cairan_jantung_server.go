package TindakanKeperawatanKeseimbanganCairanJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanKeperawatanKeseimbanganCairanJantungServer interface {
	Init()
}

type tindakanKeperawatanKeseimbanganCairanJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewTindakanKeperawatanKeseimbanganCairanJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) TindakanKeperawatanKeseimbanganCairanJantungServer {
	return &tindakanKeperawatanKeseimbanganCairanJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *tindakanKeperawatanKeseimbanganCairanJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&TindakanKeperawatanKeseimbanganCairanJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate TindakanKeperawatanKeseimbanganCairanJantung: %v", err)
		}
	}

	service := NewTindakanKeperawatanKeseimbanganCairanJantungService(s.database, s.nc)
	controller := NewTindakanKeperawatanKeseimbanganCairanJantungController(service)

	// Routing
	tindakanKeperawatanKeseimbanganCairanJantungRouter := s.apiRoutes.Group(s.version + "/tindakan-keperawatan-keseimbangan-cairan-jantung")
	{
		tindakanKeperawatanKeseimbanganCairanJantungRouter.POST("/create", controller.Create)
		tindakanKeperawatanKeseimbanganCairanJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		tindakanKeperawatanKeseimbanganCairanJantungRouter.GET("/get-list", controller.GetList)
		tindakanKeperawatanKeseimbanganCairanJantungRouter.PUT("/update", controller.Update)
		tindakanKeperawatanKeseimbanganCairanJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
