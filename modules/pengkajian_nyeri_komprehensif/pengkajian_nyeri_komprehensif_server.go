package pengkajiannyerikomprehensif

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianNyeriKomprehensifServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianNyeriKomprehensifServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianNyeriKomprehensifServer {
	return &PengkajianNyeriKomprehensifServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianNyeriKomprehensifServer) Init() {
	// load config
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate kalau config mengizinkan
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PengkajianNyeriKomprehensif{}); err != nil {
			log.Printf("Failed to auto migrate PengkajianNyeriKomprehensif: %v", err)
		}
	}

	// init service & controller
	pengkajianNyeriKomprehensifService := NewPengkajianNyeriKomprehensifService(s.db)
	pengkajianNyeriKomprehensifController := NewPengkajianNyeriKomprehensifController(pengkajianNyeriKomprehensifService)

	// definisi route
	pengkajianNyeriKomprehensifRouter := s.router.Group(s.version + "/pengkajian-nyeri-komprehensif")
	{
		pengkajianNyeriKomprehensifRouter.POST("/create", pengkajianNyeriKomprehensifController.Create)
		pengkajianNyeriKomprehensifRouter.PUT("/update", pengkajianNyeriKomprehensifController.Update)
		pengkajianNyeriKomprehensifRouter.DELETE("/delete/:id", pengkajianNyeriKomprehensifController.Delete)
		pengkajianNyeriKomprehensifRouter.GET("/get-by-id/:id", pengkajianNyeriKomprehensifController.GetByID)
		pengkajianNyeriKomprehensifRouter.GET("/get-list", pengkajianNyeriKomprehensifController.GetList)
	}
}
