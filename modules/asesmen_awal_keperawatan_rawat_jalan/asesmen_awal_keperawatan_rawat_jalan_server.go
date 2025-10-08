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

	// Auto migrate entity
	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&AsesmenAwalKeperawatanRawatJalan{}); err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalKeperawatanRawatJalan: %v", err)
		}
	}

	// init service dan controller
	service := NewAsesmenAwalKeperawatanRawatJalanService(s.db)
	controller := NewAsesmenAwalKeperawatanRawatJalanController(service)

	// define API routes
	asesmenRoute := s.router.Group(s.version + "/asesmen-awal-keperawatan-rawat-jalan")
	{
		asesmenRoute.POST("/create", controller.Create)
		asesmenRoute.PUT("/update", controller.Update)
		asesmenRoute.DELETE("/delete/:id", controller.Delete)
		asesmenRoute.GET("/get-by-id/:id", controller.GetByID)
		asesmenRoute.GET("/get-list", controller.GetList)
	}
}
