package resepkacamata

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ResepKacaMataServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewResepKacaMataServer(router *gin.RouterGroup, db *gorm.DB) *ResepKacaMataServer {
	return &ResepKacaMataServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *ResepKacaMataServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&ResepKacaMata{})
		if err != nil {
			log.Printf("Failed to auto migrate ResepKacaMata: %v", err)
		}
	}

	resepKacaMataService := NewResepKacaMataService(s.db)
	resepKacaMataController := NewResepKacaMataController(resepKacaMataService)

	resepKacaMataRouter := s.router.Group(s.version + "/erm/resep-kaca-mata")
	{
		resepKacaMataRouter.POST("/create", resepKacaMataController.Create)
		resepKacaMataRouter.PUT("/update", resepKacaMataController.Update)
		resepKacaMataRouter.DELETE("/delete/:id", resepKacaMataController.Delete)
		resepKacaMataRouter.GET("/getlist", resepKacaMataController.GetList)
		resepKacaMataRouter.GET("/get-by-id/:id", resepKacaMataController.GetByID)
		resepKacaMataRouter.GET("/get-by-no-rm/:no_rm", resepKacaMataController.GetByNoRM)
		resepKacaMataRouter.GET("/get-by-no-registrasi/:no_registrasi", resepKacaMataController.GetByNoRegistrasi)
	}
}
