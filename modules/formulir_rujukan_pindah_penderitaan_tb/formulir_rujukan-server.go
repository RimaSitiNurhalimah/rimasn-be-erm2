package formulir_rujukan_pindah_penderitaan_tb

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FormulirRujukanPindahPenderitaanTBServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewFormulirRujukanPindahPenderitaanTBServer(router *gin.RouterGroup, db *gorm.DB) *FormulirRujukanPindahPenderitaanTBServer {
	return &FormulirRujukanPindahPenderitaanTBServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *FormulirRujukanPindahPenderitaanTBServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&FormulirRujukanPindahPenderitaanTB{})
		if err != nil {
			log.Printf("Failed to auto migrate FormulirRujukanPindahPenderitaanTB: %v", err)
		}
	}

	formulirRujukanPindahPenderitaanTBService := NewFormulirRujukanPindahPenderitaanTBService(s.db)
	formulirRujukanPindahPenderitaanTBController := NewFormulirRujukanPindahPenderitaanTBController(formulirRujukanPindahPenderitaanTBService)

	formulirRujukanPindahPenderitaanTBRouter := s.router.Group(s.version + "/erm/formulir-rujukan-pindah-penderitaan-tb")
	{
		formulirRujukanPindahPenderitaanTBRouter.POST("/create", formulirRujukanPindahPenderitaanTBController.Create)
		formulirRujukanPindahPenderitaanTBRouter.PUT("/update", formulirRujukanPindahPenderitaanTBController.Update)
		formulirRujukanPindahPenderitaanTBRouter.DELETE("/delete/:id", formulirRujukanPindahPenderitaanTBController.Delete)
		formulirRujukanPindahPenderitaanTBRouter.GET("/getlist", formulirRujukanPindahPenderitaanTBController.GetList)
		formulirRujukanPindahPenderitaanTBRouter.GET("/get-by-id/:id", formulirRujukanPindahPenderitaanTBController.GetByID)
		formulirRujukanPindahPenderitaanTBRouter.GET("/get-by-no-rm/:no_rm", formulirRujukanPindahPenderitaanTBController.GetByNoRM)
		formulirRujukanPindahPenderitaanTBRouter.GET("/get-by-no-registrasi/:no_registrasi", formulirRujukanPindahPenderitaanTBController.GetByNoRegistrasi)
	}
}
