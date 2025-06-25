package suratkontrol

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type SuratKontrolServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewSuratKontrolServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *SuratKontrolServer {
	return &SuratKontrolServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *SuratKontrolServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&SuratKontrol{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	suratKontrolService := NewSuratKontrolService(s.db, s.nc)
	suratKontrolController := NewSuratKontrolController(suratKontrolService)

	suratKontrolRouter := s.router.Group(s.version + "/suratkontrol")
	{
		suratKontrolRouter.POST("/create", suratKontrolController.Create)
		suratKontrolRouter.GET("/getbynosuratkontrol/:no_suratkontrol", suratKontrolController.GetByNoSuratKontrol)
		suratKontrolRouter.GET("/getlist", suratKontrolController.GetList)
		suratKontrolRouter.DELETE("/delete/:no_suratkontrol", suratKontrolController.Delete)
	}
}