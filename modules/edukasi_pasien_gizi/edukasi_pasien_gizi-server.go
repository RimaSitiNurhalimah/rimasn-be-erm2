package edukasi_pasien

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type EdukasiPasienServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewEdukasiPasienServer(router *gin.RouterGroup, db *gorm.DB) *EdukasiPasienServer {
	return &EdukasiPasienServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *EdukasiPasienServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&EdukasiPasien{})
		if err != nil {
			log.Printf("Failed to auto migrate EdukasiPasien: %v", err)
		}
	}

	edukasiPasienService := NewEdukasiPasienService(s.db)
	edukasiPasienController := NewEdukasiPasienController(edukasiPasienService)

	edukasiPasienRouter := s.router.Group(s.version + "/erm/edukasi-pasien")
	{
		edukasiPasienRouter.POST("/create", edukasiPasienController.Create)
		edukasiPasienRouter.PUT("/update", edukasiPasienController.Update)
		edukasiPasienRouter.DELETE("/delete/:id", edukasiPasienController.Delete)
		edukasiPasienRouter.GET("/getlist", edukasiPasienController.GetList)
		edukasiPasienRouter.GET("/get-by-id/:id", edukasiPasienController.GetByID)
		edukasiPasienRouter.GET("/get-by-no-rm/:no_rm", edukasiPasienController.GetByNoRM)
		edukasiPasienRouter.GET("/get-by-no-registrasi/:no_registrasi", edukasiPasienController.GetByNoRegistrasi)
	}
}
