package asesmen_keperawatan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalKeperawatanGawatDaruratServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalKeperawatanGawatDaruratServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalKeperawatanGawatDaruratServer {
	return &AsesmenAwalKeperawatanGawatDaruratServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalKeperawatanGawatDaruratServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalKeperawatanGawatDarurat{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalKeperawatanGawatDarurat: %v", err)
		}
	}

	asesmenService := NewAsesmenAwalKeperawatanGawatDaruratService(s.db)
	asesmenController := NewAsesmenAwalKeperawatanGawatDaruratController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-keperawatan-gawat-darurat")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/getlist", asesmenController.GetList)
	}
}
