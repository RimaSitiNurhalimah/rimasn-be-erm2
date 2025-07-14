package pengkajianawalhemodialisa

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianAwalHemodialisaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianAwalHemodialisaServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianAwalHemodialisaServer {
	return &PengkajianAwalHemodialisaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianAwalHemodialisaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianAwalHemodialisa{})
		if err != nil {
			log.Printf("Failed to auto migrate PengkajianAwalHemodialisa: %v", err)
		}
	}

	pengkajianAwalHemodialisaService := NewPengkajianAwalHemodialisaService(s.db)
	pengkajianAwalHemodialisaController := NewPengkajianAwalHemodialisaController(pengkajianAwalHemodialisaService)

	pengkajianAwalHemodialisaRouter := s.router.Group(s.version + "/pengkajian-awal-hemodialisa")
	{
		pengkajianAwalHemodialisaRouter.POST("/create", pengkajianAwalHemodialisaController.Create)
		pengkajianAwalHemodialisaRouter.PUT("/update", pengkajianAwalHemodialisaController.Update)
		pengkajianAwalHemodialisaRouter.DELETE("/delete/:id", pengkajianAwalHemodialisaController.Delete)
		pengkajianAwalHemodialisaRouter.GET("/getlist", pengkajianAwalHemodialisaController.GetList)
		pengkajianAwalHemodialisaRouter.GET("/getbyid/:id", pengkajianAwalHemodialisaController.GetByID)
		pengkajianAwalHemodialisaRouter.GET("/getbynorm/:no_rm", pengkajianAwalHemodialisaController.GetByNoRM)
		pengkajianAwalHemodialisaRouter.GET("/getbynoregistrasi/:no_registrasi", pengkajianAwalHemodialisaController.GetByNoRegistrasi)
	}
}
