package FormulirPembatalanOperasiInstalasiBedahSentralJantung

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&FormulirPembatalanOperasiInstalasiBedahSentralJantung{}); err != nil {
		return fmt.Errorf("failed to migrate formulir operasi instalasi bedah sentral jantung table: %v", err)
	}

	return nil
}

type FormulirPembatalanOperasiInstalasiBedahSentralJantungServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewFormulirPembatalanOperasiInstalasiBedahSentralJantungServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *FormulirPembatalanOperasiInstalasiBedahSentralJantungServer {
	return &FormulirPembatalanOperasiInstalasiBedahSentralJantungServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *FormulirPembatalanOperasiInstalasiBedahSentralJantungServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&FormulirPembatalanOperasiInstalasiBedahSentralJantung{})
		if err != nil {
			log.Printf("Failed to auto migrate FormulirPembatalanOperasiInstalasiBedahSentralJantung: %v", err)
		}
	}

	// Service & Controller
	formulirPembatalanOperasiInstalasiBedahSentralJantungService := NewFormulirPembatalanOperasiInstalasiBedahSentralJantungService(s.db, s.nc)
	formulirPembatalanOperasiInstalasiBedahSentralJantungController := NewFormulirPembatalanOperasiInstalasiBedahSentralJantungController(formulirPembatalanOperasiInstalasiBedahSentralJantungService)

	// Routing
	formulirPembatalanOperasiInstalasiBedahSentralJantungRouter := s.router.Group(s.version + "/formulir-operasi-instalasi-bedah-sentral-jantung")
	{
		formulirPembatalanOperasiInstalasiBedahSentralJantungRouter.POST("/create", formulirPembatalanOperasiInstalasiBedahSentralJantungController.Create)
		formulirPembatalanOperasiInstalasiBedahSentralJantungRouter.GET("/get-by-id/:id", formulirPembatalanOperasiInstalasiBedahSentralJantungController.GetByID)
		formulirPembatalanOperasiInstalasiBedahSentralJantungRouter.GET("/get-list", formulirPembatalanOperasiInstalasiBedahSentralJantungController.GetList)
		formulirPembatalanOperasiInstalasiBedahSentralJantungRouter.PUT("/update", formulirPembatalanOperasiInstalasiBedahSentralJantungController.Update)
		formulirPembatalanOperasiInstalasiBedahSentralJantungRouter.DELETE("/delete/:id", formulirPembatalanOperasiInstalasiBedahSentralJantungController.Delete)
	}
}
