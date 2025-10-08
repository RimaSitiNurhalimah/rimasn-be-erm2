package permintaanlaboratorium

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// PermintaanLaboratoriumServer manages the routes, services, and controllers for the laboratory request feature.
type PermintaanLaboratoriumServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewPermintaanLaboratoriumServer creates and returns a new server instance.
func NewPermintaanLaboratoriumServer(router *gin.RouterGroup, db *gorm.DB) *PermintaanLaboratoriumServer {
	return &PermintaanLaboratoriumServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PermintaanLaboratoriumServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		if err := s.db.AutoMigrate(&PermintaanLaboratorium{}); err != nil {
			log.Printf("Failed to auto migrate PermintaanLaboratorium: %v", err)
		}
	}

	permintaanLaboratoriumService := NewPermintaanLaboratoriumService(s.db)
	permintaanLaboratoriumController := NewPermintaanLaboratoriumController(permintaanLaboratoriumService)

	// routes
	permintaanRouter := s.router.Group(s.version + "/permintaan-laboratorium")
	{
		permintaanRouter.POST("/create", permintaanLaboratoriumController.Create)
		permintaanRouter.PUT("/update", permintaanLaboratoriumController.Update)
		permintaanRouter.DELETE("/delete/:id", permintaanLaboratoriumController.Delete)
		permintaanRouter.GET("/get-by-id/:id", permintaanLaboratoriumController.GetByID)
		permintaanRouter.GET("/get-list", permintaanLaboratoriumController.GetList)
	}
}
