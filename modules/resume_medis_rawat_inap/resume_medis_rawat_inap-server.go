package resumemedisrawatinap

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResumeMedisRawatInapServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewResumeMedisRawatInapServer(router *gin.RouterGroup, db *gorm.DB) *ResumeMedisRawatInapServer {
	return &ResumeMedisRawatInapServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *ResumeMedisRawatInapServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&ResumeMedisRawatInap{})
		if err != nil {
			log.Printf("Failed to auto migrate ResumeMedisRawatInap: %v", err)
		}
	}

	resumeMedisService := NewResumeMedisRawatInapService(s.db)
	resumeMedisController := NewResumeMedisRawatInapController(resumeMedisService)

	resumeMedisRouter := s.router.Group(s.version + "/resume-medis-rawat-inap")
	{
		resumeMedisRouter.POST("/create", resumeMedisController.Create)
		resumeMedisRouter.PUT("/update", resumeMedisController.Update)
		resumeMedisRouter.DELETE("/delete/:id", resumeMedisController.Delete)
		resumeMedisRouter.GET("/getlist", resumeMedisController.GetList)
		resumeMedisRouter.PUT("/update-status-verifikator/:noRegistrasi", resumeMedisController.UpdateStatusVerifikator)
		resumeMedisRouter.GET("/get-by-no-registrasi/:noRegistrasi", resumeMedisController.GetByNoRegistrasi)
		resumeMedisRouter.GET("/get-by-no-registrasi-verifikator/:noRegistrasi", resumeMedisController.GetByNoRegistrasiVerified)
	}

	resumeMedisRouter2 := s.router.Group(s.version + "/resume-medis-rawat-inap/pasien")
	{
		resumeMedisRouter2.GET("/cek-verifikator/:noRegistrasi/:kd_instalasi", resumeMedisController.CekVerifikator)
		resumeMedisRouter2.PUT("/update-selesai-verifikator/:noRegistrasi/:kd_instalasi", resumeMedisController.UpdateSelesaiVerifikator)
		resumeMedisRouter2.PUT("/update-khusus-status-verifikator/:noRegistrasi/:kd_instalasi", resumeMedisController.UpdateStatusVerifikatorSaja)
	}

}
