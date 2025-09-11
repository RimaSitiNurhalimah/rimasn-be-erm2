package CatatanEdukasiTerintegrasiPasien

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type CatatanEdukasiServer interface {
	Init()
}

type catatanEdukasiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewCatatanEdukasiTerintegrasiPasienServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *catatanEdukasiServer {
	return &catatanEdukasiServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *catatanEdukasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err1 := s.database.AutoMigrate(&CatatanEdukasiTerintegrasiPasien{})
		err2 := s.database.AutoMigrate(&TopikEdukasi{})
		if err1 != nil || err2 != nil {
			log.Printf("Failed to auto migrate Catatan Edukasi: %v", err)
		}
	}

	service := NewCatatanEdukasiService(s.database)
	controller := NewCatatanEdukasiController(service)

	catatanEdukasi := s.apiRoutes.Group("/v1.0/erm/catatan-edukasi-terintegrasi-pasien")
	{
		catatanEdukasi.POST("/create", controller.CreateCatatanEdukasi)
		catatanEdukasi.PUT("/update", controller.UpdateCatatanEdukasi)
		catatanEdukasi.DELETE("/delete/:id", controller.DeleteCatatanEdukasi)
		catatanEdukasi.GET("/get-by-id/:id", controller.GetCatatanEdukasiByID)
		catatanEdukasi.GET("/get-list", controller.GetListCatatanEdukasi)
		catatanEdukasi.POST("/topik-edukasi/create", controller.CreateTopikEdukasi)
		catatanEdukasi.PUT("/topik-edukasi/update", controller.UpdateTopikEdukasi)
		catatanEdukasi.DELETE("/topik-edukasi/delete/:id", controller.DeleteTopikEdukasi)
		catatanEdukasi.GET("/topik-edukasi/get-with/", controller.GetCatatanEdukasiWithTopik)
	}
}
