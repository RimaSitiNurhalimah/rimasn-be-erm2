package permohonan_laboratorium_tb

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PermohonanLaboratoriumTBServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPermohonanLaboratoriumTBServer(router *gin.RouterGroup, db *gorm.DB) *PermohonanLaboratoriumTBServer {
	return &PermohonanLaboratoriumTBServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PermohonanLaboratoriumTBServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PermohonanLaboratoriumTB{})
		if err != nil {
			log.Printf("Failed to auto migrate PermohonanLaboratoriumTB: %v", err)
		}
	}

	permohonanLaboratoriumTBService := NewPermohonanLaboratoriumTBService(s.db)
	permohonanLaboratoriumTBController := NewPermohonanLaboratoriumTBController(permohonanLaboratoriumTBService)

	permohonanLaboratoriumTBRouter := s.router.Group(s.version + "/erm/permohonan-laboratorium-tb")
	{
		permohonanLaboratoriumTBRouter.POST("/create", permohonanLaboratoriumTBController.Create)
		permohonanLaboratoriumTBRouter.PUT("/update", permohonanLaboratoriumTBController.Update)
		permohonanLaboratoriumTBRouter.DELETE("/delete/:id", permohonanLaboratoriumTBController.Delete)
		permohonanLaboratoriumTBRouter.GET("/getlist", permohonanLaboratoriumTBController.GetList)
		permohonanLaboratoriumTBRouter.GET("/get-by-id/:id", permohonanLaboratoriumTBController.GetByID)
		permohonanLaboratoriumTBRouter.GET("/get-by-no-reg-fasy/:no_reg_fasy", permohonanLaboratoriumTBController.GetByNoRegFasy)
		permohonanLaboratoriumTBRouter.GET("/get-by-no-reg-kab/:no_reg_kab", permohonanLaboratoriumTBController.GetByNoRegKab)
		permohonanLaboratoriumTBRouter.GET("/get-by-no-registrasi/:no_registrasi", permohonanLaboratoriumTBController.GetByNoRegistrasi)
	}
}
