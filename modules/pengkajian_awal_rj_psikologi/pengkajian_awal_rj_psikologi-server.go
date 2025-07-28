package pengkajian_awal_rj_psikologi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianAwalRJPsiologiServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianAwalRJPsiologiServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianAwalRJPsiologiServer {
	return &PengkajianAwalRJPsiologiServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianAwalRJPsiologiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianAwalRJPsikologi{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianAwalRJPsiologi: %v", err)
		}
	}

	pengkajianAwalRJPsiologiService := NewPengkajianAwalRJPsiologiService(s.db)
	pengkajianAwalRJPsiologiController := NewPengkajianAwalRJPsiologiController(pengkajianAwalRJPsiologiService)

	pengkajianAwalRJPsiologiRouter := s.router.Group(s.version + "/erm/pengkajian-awal-rj-psikologi")
	{
		pengkajianAwalRJPsiologiRouter.POST("/create", pengkajianAwalRJPsiologiController.Create)
		pengkajianAwalRJPsiologiRouter.PUT("/update", pengkajianAwalRJPsiologiController.Update)
		pengkajianAwalRJPsiologiRouter.DELETE("/delete/:id", pengkajianAwalRJPsiologiController.Delete)
		pengkajianAwalRJPsiologiRouter.GET("/getlist", pengkajianAwalRJPsiologiController.GetList)
		pengkajianAwalRJPsiologiRouter.GET("/get-by-id/:id", pengkajianAwalRJPsiologiController.GetByID)
		pengkajianAwalRJPsiologiRouter.GET("/get-by-nama/:nama", pengkajianAwalRJPsiologiController.GetByNama)
		pengkajianAwalRJPsiologiRouter.GET("/get-by-no-rm/:no_rm", pengkajianAwalRJPsiologiController.GetByNoRM)
		pengkajianAwalRJPsiologiRouter.GET("/get-by-no-registrasi/:no_registrasi", pengkajianAwalRJPsiologiController.GetByNoRegistrasi)
	}
}
