package spri

import (
	"be-erm/helper"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	db.Exec("CREATE SCHEMA IF NOT EXISTS erm")

	db.Exec("SET search_path TO erm")

	if err := db.AutoMigrate(&Spri{}); err != nil {
		return fmt.Errorf("failed to migrate spri table: %v", err)
	}

	return nil
}

type SpriServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewSpriServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *SpriServer {
	return &SpriServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *SpriServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Spri{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}
	spriService := NewSpriService(s.db, s.nc)
	spriController := NewSpriController(spriService)

	spriRouter := s.router.Group(s.version + "/spri")
	{
		spriRouter.POST("/create", spriController.Create)
		spriRouter.GET("/get-by-no-spri/:no_spri", spriController.GetByNoSpri)
		spriRouter.GET("/get-by-no-rm/:no_rm", spriController.GetByNoRm)
		spriRouter.GET("/getlist", spriController.GetList)
		spriRouter.PUT("/update", spriController.Update)
		spriRouter.GET("/get-by-no-registrasi/:no_registrasi", spriController.GetByNoRegistrasi)
		spriRouter.DELETE("/delete/:no_spri", spriController.Delete)
	}
}
