package InformedConsent

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type InformedConsentServer interface {
	Init()
}

type informedConsentServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewInformedConsentServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *informedConsentServer {
	return &informedConsentServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *informedConsentServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err1 := s.database.AutoMigrate(&InformedConsent{})
		err2 := s.database.AutoMigrate(&JenisInformasi{})
		if err1 != nil || err2 != nil {
			log.Printf("Failed to auto migrate Informed Consent: %v", err)
		}
	}

	service := NewInformedConsentService(s.database)
	controller := NewInformedConsentController(service)

	informedConsent := s.apiRoutes.Group("/v1.0/erm/informed-consent")
	{
		// master informed consent
		informedConsent.POST("/create", controller.CreateInformedConsent)
		informedConsent.PUT("/update", controller.UpdateInformedConsent)
		informedConsent.DELETE("/delete/:id", controller.DeleteInformedConsent)
		informedConsent.GET("/get-by-id/:id", controller.GetInformedConsentByID)
		informedConsent.GET("/get-list", controller.GetListInformedConsent)

		// detail jenis informasi
		informedConsent.POST("/create-jenis-informasi", controller.CreateJenisInformasi)
		informedConsent.PUT("/update-jenis-informasi", controller.UpdateJenisInformasi)
		informedConsent.DELETE("/delete-jenis-informasi/:id", controller.DeleteJenisInformasi)
		// master + detail (gabungan)
		informedConsent.GET("/get-with-detail", controller.GetInformedConsentWithJenisInformasi)
	}
}