package FormulirRawatJalanLayananKedokteranFisikMcu

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

// AutoMigrate memastikan schema dan tabel sudah ada
func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")
	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&FormulirRawatJalanLayananKedokteranFisikMcu{}); err != nil {
		return fmt.Errorf("failed to migrate FormulirRawatJalanLayananKedokteranFisikMcu table: %v", err)
	}
	return nil
}

// Struktur utama server
type formulirRawatJalanLayananKedokteranFisikMcuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

// Constructor
func NewFormulirRawatJalanLayananKedokteranFisikMcuServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *formulirRawatJalanLayananKedokteranFisikMcuServer {
	return &formulirRawatJalanLayananKedokteranFisikMcuServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

// Init — mendaftarkan route dan migrasi otomatis
func (s *formulirRawatJalanLayananKedokteranFisikMcuServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}

	if configEnv.IsMigrate == "Y" {
		err := s.database.AutoMigrate(&FormulirRawatJalanLayananKedokteranFisikMcu{})
		if err != nil {
			log.Printf("Failed to auto migrate FormulirRawatJalanLayananKedokteranFisikMcu: %v", err)
		}
	}

	service := NewFormulirRawatJalanLayananKedokteranFisikMcuService(s.database, s.nc)
	controller := NewFormulirRawatJalanLayananKedokteranFisikMcuController(service)

	formulirRawatJalanLayananKedokteranFisikMcuRouter := s.apiRoutes.Group(s.version + "/formulir-rawat-jalan-layanan-kedokteran-fisik-mcu")
	{
		formulirRawatJalanLayananKedokteranFisikMcuRouter.POST("/create", controller.Create)
		formulirRawatJalanLayananKedokteranFisikMcuRouter.GET("/get-by-id/:id", controller.GetByID)
		formulirRawatJalanLayananKedokteranFisikMcuRouter.GET("/get-list", controller.GetList)
		formulirRawatJalanLayananKedokteranFisikMcuRouter.PUT("/update", controller.Update)
		formulirRawatJalanLayananKedokteranFisikMcuRouter.DELETE("/delete/:id", controller.Delete)
	}
}
