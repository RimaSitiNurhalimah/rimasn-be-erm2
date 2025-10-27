package FormRekonsiliasiObatJantung

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type FormRekonsiliasiObatJantungServer interface {
	Init()
}

type formRekonsiliasiObatJantungServerImpl struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewFormRekonsiliasiObatJantungServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) FormRekonsiliasiObatJantungServer {
	return &formRekonsiliasiObatJantungServerImpl{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *formRekonsiliasiObatJantungServerImpl) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err1 := s.database.AutoMigrate(&FormRekonsiliasiObatJantung{})
		err2 := s.database.AutoMigrate(&RekonsiliasiObatTransfer{})
		if err1 != nil || err2 != nil {
			log.Printf("Failed to auto migrate Form Rekonsiliasi Obat Jantung: %v", err)
		}
	}

	service := NewFormRekonsiliasiObatJantungService(s.database)
	controller := NewFormRekonsiliasiObatJantungController(service)

	formRekonsiliasiObatJantung := s.apiRoutes.Group("/v1.0/erm/form-rekonsiliasi-obat-jantung")
	{
		// master
		formRekonsiliasiObatJantung.POST("/create", controller.CreateForm)
		formRekonsiliasiObatJantung.PUT("/update", controller.UpdateForm)
		formRekonsiliasiObatJantung.DELETE("/delete/:id", controller.DeleteForm)
		formRekonsiliasiObatJantung.GET("/get-by-id/:id", controller.GetFormByID)
		formRekonsiliasiObatJantung.GET("/get-list", controller.GetListForm)

		// detail
		formRekonsiliasiObatJantung.POST("/rekonsiliasi-obat-transfer/create", controller.CreateObatTransfer)
		formRekonsiliasiObatJantung.PUT("/rekonsiliasi-obat-transfer/update", controller.UpdateObatTransfer)
		formRekonsiliasiObatJantung.DELETE("/rekonsiliasi-obat-transfer/delete/:id", controller.DeleteObatTransfer)
		// master + detail
		formRekonsiliasiObatJantung.GET("/rekonsiliasi-obat-transfer/get-with", controller.GetFormWithObatTransfer)
	}
}