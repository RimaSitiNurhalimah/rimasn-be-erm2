package DokterPenanggungJawabPelayananDpjpJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type DokterPenanggungJawabPelayananDpjpJantungServer interface {
	Init()
}

type dokterPenanggungJawabPelayananDpjpJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewDokterPenanggungJawabPelayananDpjpJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) DokterPenanggungJawabPelayananDpjpJantungServer {
	return &dokterPenanggungJawabPelayananDpjpJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *dokterPenanggungJawabPelayananDpjpJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&DokterPenanggungJawabPelayananDpjpJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate DokterPenanggungJawabPelayananDpjpJantung: %v", err)
		}
	}

	service := NewDokterPenanggungJawabPelayananDpjpJantungService(s.database, s.nc)
	controller := NewDokterPenanggungJawabPelayananDpjpJantungController(service)

	dokterPenanggungJawabPelayananDpjpJantungRouter := s.apiRoutes.Group("/v1.0/erm/dokter-penanggung-jawab-pelayanan-dpjp-jantung")
	{
		dokterPenanggungJawabPelayananDpjpJantungRouter.POST("/create", controller.Create)
		dokterPenanggungJawabPelayananDpjpJantungRouter.GET("/get-by-id/:id", controller.GetByID)
		dokterPenanggungJawabPelayananDpjpJantungRouter.GET("/get-list", controller.GetList)
		dokterPenanggungJawabPelayananDpjpJantungRouter.PUT("/update", controller.Update)
		dokterPenanggungJawabPelayananDpjpJantungRouter.DELETE("/delete/:id", controller.Delete)
	}
}
