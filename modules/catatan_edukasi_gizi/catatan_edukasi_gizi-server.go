package catatan_edukasi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CatatanEdukasiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewCatatanEdukasiServer(router *gin.RouterGroup, db *gorm.DB) *CatatanEdukasiServer {
	return &CatatanEdukasiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *CatatanEdukasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&CatatanEdukasi{})
		if err != nil {
			log.Printf("Failed to auto migrate CatatanEdukasi: %v", err)
		}
	}

	catatanEdukasiService := NewCatatanEdukasiService(s.db)
	catatanEdukasiController := NewCatatanEdukasiController(catatanEdukasiService)

	catatanEdukasiRouter := s.router.Group(s.version + "/erm/catatan-edukasi")
	{
		catatanEdukasiRouter.POST("/create", catatanEdukasiController.Create)
		catatanEdukasiRouter.PUT("/update", catatanEdukasiController.Update)
		catatanEdukasiRouter.DELETE("/delete/:id", catatanEdukasiController.Delete)
		catatanEdukasiRouter.GET("/getlist", catatanEdukasiController.GetList)
		catatanEdukasiRouter.GET("/get-by-id/:id", catatanEdukasiController.GetByID)
		catatanEdukasiRouter.GET("/get-by-edukasi-pasien-id/:edukasi_pasien_id", catatanEdukasiController.GetByEdukasiPasienID)
		catatanEdukasiRouter.GET("/get-by-no-rm/:no_rm", catatanEdukasiController.GetByNoRM)
		catatanEdukasiRouter.GET("/get-by-no-registrasi/:no_registrasi", catatanEdukasiController.GetByNoRegistrasi)
	}
}
