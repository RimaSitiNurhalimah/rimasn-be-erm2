package order_lab

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderLabServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderLabServer {
	return &OrderLabServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderLabServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err := s.database.AutoMigrate(&OrderLab{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienIGD: %v", err)
		}
	}
	service2 := NewOrderLabService(s.database, s.nc)
	controller := NewOrderLabController(service2)
	orderObatNonlist := s.apiRoutes.Group("/v1.0/order-lab")
	{
		orderObatNonlist.POST("/create", controller.Create)
		orderObatNonlist.GET("/getlist", controller.GetList)
		orderObatNonlist.POST("/send/:nomor_order_lab", controller.Publish)
		orderObatNonlist.DELETE("/delete/:nomor_order_lab", controller.Delete)
		orderObatNonlist.PUT("/update", controller.Update)
		orderObatNonlist.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)

	}
}
