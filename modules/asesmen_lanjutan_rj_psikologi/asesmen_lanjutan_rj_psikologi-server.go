package asesmen_lanjutan_rj_psikologi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenLanjutanRJPsikologiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenLanjutanRJPsikologiServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenLanjutanRJPsikologiServer {
	return &AsesmenLanjutanRJPsikologiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenLanjutanRJPsikologiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenLanjutanRJPsikologi{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenLanjutanRJPsikologi: %v", err)
		}
	}

	asesmenLanjutanRJPsikologiService := NewAsesmenLanjutanRJPsikologiService(s.db)
	asesmenLanjutanRJPsikologiController := NewAsesmenLanjutanRJPsikologiController(asesmenLanjutanRJPsikologiService)

	asesmenLanjutanRJPsikologiRouter := s.router.Group(s.version + "/erm/asesmen-lanjutan-rj-psikologi")
	{
		asesmenLanjutanRJPsikologiRouter.POST("/create", asesmenLanjutanRJPsikologiController.Create)
		asesmenLanjutanRJPsikologiRouter.PUT("/update", asesmenLanjutanRJPsikologiController.Update)
		asesmenLanjutanRJPsikologiRouter.DELETE("/delete/:id", asesmenLanjutanRJPsikologiController.Delete)
		asesmenLanjutanRJPsikologiRouter.GET("/getlist", asesmenLanjutanRJPsikologiController.GetList)
		asesmenLanjutanRJPsikologiRouter.GET("/get-by-id/:id", asesmenLanjutanRJPsikologiController.GetByID)
		asesmenLanjutanRJPsikologiRouter.GET("/get-by-no-rm/:no_rm", asesmenLanjutanRJPsikologiController.GetByNoRM)
		asesmenLanjutanRJPsikologiRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenLanjutanRJPsikologiController.GetByNoRegistrasi)
		asesmenLanjutanRJPsikologiRouter.GET("/get-by-id-pengkajian-awal-asesmen/:id_pengkajian_awal_asesmen", asesmenLanjutanRJPsikologiController.GetByIDPengkajianAwalAsesmen)
	}
}
