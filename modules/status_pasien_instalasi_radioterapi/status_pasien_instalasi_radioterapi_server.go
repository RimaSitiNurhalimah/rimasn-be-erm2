package StatusPasienInstalasiRadioterapi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StatusPasienInstalasiRadioterapiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewStatusPasienInstalasiRadioterapiServer(router *gin.RouterGroup, db *gorm.DB) *StatusPasienInstalasiRadioterapiServer {
	return &StatusPasienInstalasiRadioterapiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *StatusPasienInstalasiRadioterapiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&StatusPasienInstalasiRadioterapi{}); err != nil {
			log.Printf("Failed to auto migrate StatusPasienInstalasiRadioterapi: %v", err)
		}
	}

	// inisialisasi service dan controller
	// Perubahan ada di sini: menggunakan NewStatusPasienInstalasiRadioterapiService dan NewStatusPasienInstalasiRadioterapiController
	// tanpa mengacu pada package 'services' dan 'controllers'.
	statusService := NewStatusPasienInstalasiRadioterapiService(s.db)
	statusController := NewStatusPasienInstalasiRadioterapiController(statusService)

	// definisi route
	statusRouter := s.router.Group(s.version + "/status-pasien-instalasi-radioterapi")
	statusRouter.POST("/create", statusController.Create)
	statusRouter.PUT("/update", statusController.Update)
	statusRouter.DELETE("/delete/:id", statusController.Delete)
	statusRouter.GET("/get-by-id/:id", statusController.GetByID)
	statusRouter.GET("/get-list", statusController.GetList)
}