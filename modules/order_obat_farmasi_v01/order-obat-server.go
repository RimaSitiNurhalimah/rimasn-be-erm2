package order_obat_farmasi_v01

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderRadiologiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderRadiologiServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderRadiologiServer {
	return &OrderRadiologiServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderRadiologiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.database.AutoMigrate(&OrderRadiologi{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}
	service2 := NewOrderRadiologiService(s.database, s.nc)
	controller := NewOrderRadiologiController(service2)
	orderObatNonlist := s.apiRoutes.Group("/v1.0/order-radiologi")
	{
		orderObatNonlist.POST("/create", controller.Create)
		orderObatNonlist.GET("/getlist", controller.GetList)
		orderObatNonlist.POST("/send/:nomor_order_radiologi", controller.Publish)
		orderObatNonlist.DELETE("/delete/:nomor_order_radiologi", controller.Delete)
		orderObatNonlist.PUT("/update", controller.Update)
		orderObatNonlist.GET("/get-by-no-registrasi/:no_registrasi", controller.GetOrderRadiologiByNoRegistrasi)
	}
}
