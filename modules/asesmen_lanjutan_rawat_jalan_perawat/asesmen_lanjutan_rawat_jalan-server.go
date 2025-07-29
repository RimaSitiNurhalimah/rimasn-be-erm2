package asesmenlanjutanrawatjalanperawat

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenLanjutanRawatJalanPerawatServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenLanjutanRawatJalanPerawatServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenLanjutanRawatJalanPerawatServer {
	return &AsesmenLanjutanRawatJalanPerawatServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenLanjutanRawatJalanPerawatServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenLanjutanRawatJalanPerawat{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenLanjutanRawatJalanPerawat: %v", err)
		}
	}

	asesmenLanjutanRawatJalanPerawatService := NewAsesmenLanjutanRawatJalanPerawatService(s.db)
	asesmenLanjutanRawatJalanPerawatController := NewAsesmenLanjutanRawatJalanPerawatController(asesmenLanjutanRawatJalanPerawatService)

	asesmenLanjutanRawatJalanPerawatRouter := s.router.Group(s.version + "/erm/asesmen-lanjutan-rawat-jalan-perawat")
	{
		asesmenLanjutanRawatJalanPerawatRouter.POST("/create", asesmenLanjutanRawatJalanPerawatController.Create)
		asesmenLanjutanRawatJalanPerawatRouter.PUT("/update", asesmenLanjutanRawatJalanPerawatController.Update)
		asesmenLanjutanRawatJalanPerawatRouter.DELETE("/delete/:id", asesmenLanjutanRawatJalanPerawatController.Delete)
		asesmenLanjutanRawatJalanPerawatRouter.GET("/getlist", asesmenLanjutanRawatJalanPerawatController.GetList)
		asesmenLanjutanRawatJalanPerawatRouter.GET("/get-by-id/:id", asesmenLanjutanRawatJalanPerawatController.GetByID)
		asesmenLanjutanRawatJalanPerawatRouter.GET("/get-by-id-asesmen-lanjutan-dokter/:id_asesmen_lanjutan_dokter", asesmenLanjutanRawatJalanPerawatController.GetByIDAsesmenLanjutanDokter)
		asesmenLanjutanRawatJalanPerawatRouter.GET("/get-by-no-rm/:no_rm", asesmenLanjutanRawatJalanPerawatController.GetByNoRM)
		asesmenLanjutanRawatJalanPerawatRouter.GET("/get-by-no-registrasi/:no_registrasi", asesmenLanjutanRawatJalanPerawatController.GetByNoRegistrasi)
	}
}
