package formpenandalokasioperasipria

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FormPenandaLokasiOperasiPriaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewFormPenandaLokasiOperasiPriaServer(router *gin.RouterGroup, db *gorm.DB) *FormPenandaLokasiOperasiPriaServer {
	return &FormPenandaLokasiOperasiPriaServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *FormPenandaLokasiOperasiPriaServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// migrate table kalau IsMigrate = "Y"
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&FormPenandaLokasiOperasiPria{}); err != nil {
			log.Printf("Failed to auto migrate FormPenandaLokasiOperasiPria: %v", err)
		}
	}

	// service & controller
	service := NewFormPenandaLokasiOperasiPriaService(s.db)
	controller := NewFormPenandaLokasiOperasiPriaController(service)

	// define API routes
	penandaRouter := s.router.Group(s.version + "/form-penanda-lokasi-operasi-pria")
	{
		penandaRouter.POST("/create", controller.Create)
		penandaRouter.PUT("/update", controller.Update)
		penandaRouter.DELETE("/delete/:id", controller.Delete)
		penandaRouter.GET("/get-by-id/:id", controller.GetByID)
		penandaRouter.GET("/get-list", controller.GetList)
	}
}
