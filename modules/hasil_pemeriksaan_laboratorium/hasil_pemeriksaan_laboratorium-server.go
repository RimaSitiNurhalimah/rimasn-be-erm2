package hasil_pemeriksaan_laboratorium

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HasilPemeriksaanLaboratoriumServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewHasilPemeriksaanLaboratoriumServer(router *gin.RouterGroup, db *gorm.DB) *HasilPemeriksaanLaboratoriumServer {
	return &HasilPemeriksaanLaboratoriumServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *HasilPemeriksaanLaboratoriumServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&HasilPemeriksaanLaboratorium{})
		if err != nil {
			log.Printf("Failed to auto migrate HasilPemeriksaanLaboratorium: %v", err)
		}
	}

	hasilPemeriksaanLaboratoriumService := NewHasilPemeriksaanLaboratoriumService(s.db)
	hasilPemeriksaanLaboratoriumController := NewHasilPemeriksaanLaboratoriumController(hasilPemeriksaanLaboratoriumService)

	hasilPemeriksaanLaboratoriumRouter := s.router.Group(s.version + "/erm/hasil-pemeriksaan-laboratorium")
	{
		hasilPemeriksaanLaboratoriumRouter.POST("/create", hasilPemeriksaanLaboratoriumController.Create)
		hasilPemeriksaanLaboratoriumRouter.PUT("/update", hasilPemeriksaanLaboratoriumController.Update)
		hasilPemeriksaanLaboratoriumRouter.DELETE("/delete/:id", hasilPemeriksaanLaboratoriumController.Delete)
		hasilPemeriksaanLaboratoriumRouter.GET("/getlist", hasilPemeriksaanLaboratoriumController.GetList)
		hasilPemeriksaanLaboratoriumRouter.GET("/get-by-id/:id", hasilPemeriksaanLaboratoriumController.GetByID)
		hasilPemeriksaanLaboratoriumRouter.GET("/get-by-no-rm/:no_rm", hasilPemeriksaanLaboratoriumController.GetByNoRM)
		hasilPemeriksaanLaboratoriumRouter.GET("/get-by-no-registrasi/:no_registrasi", hasilPemeriksaanLaboratoriumController.GetByNoRegistrasi)
		hasilPemeriksaanLaboratoriumRouter.GET("/get-by-no-reg-lab/:no_reg_lab", hasilPemeriksaanLaboratoriumController.GetByNoRegLab)
	}
}
