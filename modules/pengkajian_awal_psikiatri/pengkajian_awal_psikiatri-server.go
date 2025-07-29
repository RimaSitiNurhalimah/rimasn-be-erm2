package pengkajianawalpsikiatri

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianAwalPsikiatriServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianAwalPsikiatriServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianAwalPsikiatriServer {
	return &PengkajianAwalPsikiatriServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianAwalPsikiatriServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianAwalPsikiatri{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianAwalPsikiatri: %v", err)
		}
	}

	pengkajianAwalPsikiatriService := NewPengkajianAwalPsikiatriService(s.db)
	pengkajianAwalPsikiatriController := NewPengkajianAwalPsikiatriController(pengkajianAwalPsikiatriService)

	pengkajianAwalPsikiatriRouter := s.router.Group(s.version + "/erm/pengkajian-awal-psikiatri")
	{
		pengkajianAwalPsikiatriRouter.POST("/create", pengkajianAwalPsikiatriController.Create)
		pengkajianAwalPsikiatriRouter.PUT("/update", pengkajianAwalPsikiatriController.Update)
		pengkajianAwalPsikiatriRouter.DELETE("/delete/:id", pengkajianAwalPsikiatriController.Delete)
		pengkajianAwalPsikiatriRouter.GET("/getlist", pengkajianAwalPsikiatriController.GetList)
		pengkajianAwalPsikiatriRouter.GET("/get-by-id/:id", pengkajianAwalPsikiatriController.GetByID)
		pengkajianAwalPsikiatriRouter.GET("/get-by-no-rm/:no_rm", pengkajianAwalPsikiatriController.GetByNoRM)
		pengkajianAwalPsikiatriRouter.GET("/get-by-no-registrasi/:no_registrasi", pengkajianAwalPsikiatriController.GetByNoRegistrasi)
	}
}
