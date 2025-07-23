package asesmenlanjutanrawatjalanperawat

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenLanjutanRawatJalanDokterServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenLanjutanRawatJalanDokterServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenLanjutanRawatJalanDokterServer {
	return &AsesmenLanjutanRawatJalanDokterServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenLanjutanRawatJalanDokterServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenLanjutanRawatJalanDokter{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenLanjutanRawatJalanDokter: %v", err)
		}
	}

	asesmenLanjutanRawatJalanDokterService := NewAsesmenLanjutanRawatJalanDokterService(s.db)
	asesmenLanjutanRawatJalanDokterController := NewAsesmenLanjutanRawatJalanDokterController(asesmenLanjutanRawatJalanDokterService)

	asesmenLanjutanRawatJalanDokterRouter := s.router.Group(s.version + "/erm/asesmen-lanjutan-rawat-jalan-dokter")
	{
		asesmenLanjutanRawatJalanDokterRouter.POST("/create", asesmenLanjutanRawatJalanDokterController.Create)
		asesmenLanjutanRawatJalanDokterRouter.PUT("/update", asesmenLanjutanRawatJalanDokterController.Update)
		asesmenLanjutanRawatJalanDokterRouter.DELETE("/delete/:id", asesmenLanjutanRawatJalanDokterController.Delete)
		asesmenLanjutanRawatJalanDokterRouter.GET("/getlist", asesmenLanjutanRawatJalanDokterController.GetList)
		asesmenLanjutanRawatJalanDokterRouter.GET("/get-by-id/:id", asesmenLanjutanRawatJalanDokterController.GetByID)
		asesmenLanjutanRawatJalanDokterRouter.GET("/get-by-no-rm/:no_rm", asesmenLanjutanRawatJalanDokterController.GetByNoRM)
		asesmenLanjutanRawatJalanDokterRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenLanjutanRawatJalanDokterController.GetByNoRegistrasi)
	}
}
