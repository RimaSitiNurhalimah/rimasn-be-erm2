package AsesmenAwalKeperawatanRawatJalan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalKeperawatanRawatJalanServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalKeperawatanRawatJalanServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalKeperawatanRawatJalanServer {
	return &AsesmenAwalKeperawatanRawatJalanServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalKeperawatanRawatJalanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	// auto migrate tabel
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&AsesmenAwalKeperawatanRawatJalan{}); err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalKeperawatanRawatJalan: %v", err)
		}
	}

	// inisialisasi service dan controller
	asesmenService := NewAsesmenAwalKeperawatanRawatJalanService(s.db)
	asesmenController := NewAsesmenAwalKeperawatanRawatJalanController(asesmenService)

	// definisi route
	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-keperawatan-rawat-jalan")
	asesmenRouter.POST("/create", asesmenController.Create)
	asesmenRouter.PUT("/update", asesmenController.Update)
	asesmenRouter.DELETE("/delete/:id", asesmenController.Delete)
	asesmenRouter.GET("/get-by-id/:id", asesmenController.GetByID)
	asesmenRouter.GET("/get-list", asesmenController.GetList)
}
