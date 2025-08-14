package resumemedishemodialisa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResumeMedisHemodialisaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewResumeMedisHemodialisaServer(router *gin.RouterGroup, db *gorm.DB) *ResumeMedisHemodialisaServer {
	return &ResumeMedisHemodialisaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *ResumeMedisHemodialisaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&ResumeMedisHemodialisa{})
		if err != nil {
			log.Printf("Failed to auto migrate ResumeMedisHemodialisa: %v", err)
		}
	}

	resumeMedisService := NewResumeMedisHemodialisaService(s.db)
	resumeMedisController := NewResumeMedisHemodialisaController(resumeMedisService)

	resumeMedisRouter := s.router.Group(s.version + "/erm/resume-medis-hemodialisa")
	{
		resumeMedisRouter.POST("/create", resumeMedisController.Create)
		resumeMedisRouter.PUT("/update", resumeMedisController.Update)
		resumeMedisRouter.DELETE("/delete/:id", resumeMedisController.Delete)
		resumeMedisRouter.GET("/getlist", resumeMedisController.GetList)
		resumeMedisRouter.GET("/get-by-no-registrasi/:noRegistrasi", resumeMedisController.GetByNoRegistrasi)
		resumeMedisRouter.GET("/get-by-no-registrasi-verifikator/:noRegistrasi", resumeMedisController.GetByNoRegistrasiVerified)
	}
}
