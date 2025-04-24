package asesmen_awal_medis_kebidanan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalMedisKebidananServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalMedisKebidananServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalMedisKebidananServer {
	return &AsesmenAwalMedisKebidananServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalMedisKebidananServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalMedisKebidanan{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalMedisKebidanan: %v", err)
		}
	}

	asesmenService := NewAsesmenAwalMedisKebidananService(s.db)
	asesmenController := NewAsesmenAwalMedisKebidananController(asesmenService)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-medis-kebidanan")
	{
		asesmenRouter.POST("/create", asesmenController.Create)
		asesmenRouter.PUT("/update", asesmenController.Update)
		asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
		asesmenRouter.GET("/getlist", asesmenController.GetList)
		asesmenRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenController.GetListKebidanan)
	}
}
