package riwayat_kunjungan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type RiwayatKunjunganServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewRiwayatKunjunganServer(router *gin.RouterGroup, db *gorm.DB) *RiwayatKunjunganServer {
	return &RiwayatKunjunganServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *RiwayatKunjunganServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&RiwayatKunjungan{})
		if err != nil {
			log.Printf("Failed to auto migrate RiwayatKunjungan: %v", err)
		}
	}

	riwayatService := NewRiwayatKunjunganService(s.db)
	riwayatController := NewRiwayatKunjunganController(riwayatService)

	riwayatRouter := s.router.Group(s.version + "/erm/riwayat-kunjungan")
	{
		riwayatRouter.POST("/create", riwayatController.Create)
		riwayatRouter.PUT("/update", riwayatController.Update)
		riwayatRouter.DELETE("/delete/:id", riwayatController.Delete)
		riwayatRouter.GET("/getlist", riwayatController.GetList)
		riwayatRouter.GET("/get-by-no-registrasi/:noRegistrasi", riwayatController.GetByNoRegistrasi)
		riwayatRouter.GET("/get-by-no-rm/:noRm", riwayatController.GetByNoRm)
	}
}
