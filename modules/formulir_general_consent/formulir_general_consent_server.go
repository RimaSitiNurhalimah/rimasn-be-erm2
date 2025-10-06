package formulirgeneralconsent

import (
	"be-erm/helper"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// FormulirGeneralConsentServer manages the routes, services, and controllers for the general consent feature.
type FormulirGeneralConsentServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

// NewFormulirGeneralConsentServer creates and returns a new server instance.
func NewFormulirGeneralConsentServer(router *gin.RouterGroup, db *gorm.DB) *FormulirGeneralConsentServer {
	return &FormulirGeneralConsentServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

// Init initializes the routes, services, and controllers.
func (s *FormulirGeneralConsentServer) Init() {
  // Load environment configuration
  configEnv, err := helper.LoadConfig(".")
  if err != nil {
    log.Fatal("Cannot load config:", err)
  }

  // Perform auto migration if enabled in the config
  if configEnv.IsMigrate == "Y" {
    if err := s.db.AutoMigrate(&FormulirGeneralConsent{}); err != nil {
      log.Printf("Failed to auto migrate FormulirGeneralConsent: %v", err)
    }
  }

  // Initialize service and controller
  formulirGeneralConsentService := NewFormulirGeneralConsentService(s.db)
  formulirGeneralConsentController := NewFormulirGeneralConsentController(formulirGeneralConsentService)

  // Define API routes
  formulirGeneralConsentRouter := s.router.Group(s.version + "/formulir-general-consent")
  {
    formulirGeneralConsentRouter.POST("/create", formulirGeneralConsentController.Create)
    formulirGeneralConsentRouter.PUT("/update", formulirGeneralConsentController.Update)
    formulirGeneralConsentRouter.DELETE("/delete/:id", formulirGeneralConsentController.Delete)
    formulirGeneralConsentRouter.GET("/get-by-id/:id", formulirGeneralConsentController.GetByID)

    s.router.GET("/"+s.version+"/formulir-general-consent/get-list", func(ctx *gin.Context) {
      result := formulirGeneralConsentController.GetList(ctx)
      ctx.JSON(http.StatusOK, result)
    })
  }

}
