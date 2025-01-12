package pasienrawatinap

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatInapServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienRawatInapServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienRawatInapServer {
	return &PasienRawatInapServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienRawatInapServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienRawatInap{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	pasienRawatInapService := NewPasienRawatInapService(s.db, s.nc)
	pasienRawatJalanController := NewPasienRawatInapController(pasienRawatInapService)

	pasienRawatJalanRouter := s.router.Group(s.version + "/pasienrawatinap")
	{
		pasienRawatJalanRouter.GET("/getlist", pasienRawatJalanController.GetList)
		pasienRawatJalanRouter.PUT("/update/status/:no_registrasi", pasienRawatJalanController.UpdateStatus)
	}
}
