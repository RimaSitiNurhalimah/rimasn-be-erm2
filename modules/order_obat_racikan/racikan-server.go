package orderobatracikan

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatRacikanServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	js        nats.JetStreamContext
	version   string
}

func NewOrderObatRacikanServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderObatRacikanServer {
	return &OrderObatRacikanServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderObatRacikanServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.database.AutoMigrate(&OrderObatRacikan{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}
	service2 := NewOrderObatRacikanService(s.database, s.nc)
	controller := NewOrderObatRacikanController(service2)
	orderObatNonlist := s.apiRoutes.Group("/v1.0/orderobat/racikan")
	{
		orderObatNonlist.POST("/create", controller.Create)
		orderObatNonlist.GET("/getlist", controller.GetList)
		orderObatNonlist.POST("/send/:id", controller.Publish)
		orderObatNonlist.DELETE("/delete/:id", controller.Delete)
		orderObatNonlist.PUT("/update", controller.Update)
		orderObatNonlist.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasiHandler)
	}
}
