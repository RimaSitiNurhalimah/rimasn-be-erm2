package order_lab_pk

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

func NewOrderLabPkServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderLabServer {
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

		err_1 := s.database.AutoMigrate(&OrderLabPk{})
		err_2 := s.database.AutoMigrate(&TindakanLabPk{})
		if err_1 != nil || err_2 != nil {
			log.Printf("Failed to auto migrate Order Radiologi: %v", err)
		}
	}
	service2 := NewOrderLabService(s.database, s.nc)
	controller := NewOrderLabController(service2)
	orderObatNonlist := s.apiRoutes.Group("/v1.0/order-lab-pk")
	{
		orderObatNonlist.POST("/create-order", controller.Create)
		orderObatNonlist.POST("/create-order-lab-items", controller.CreateOrderLabPaItems)
		orderObatNonlist.GET("/getlist-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderObatNonlist.GET("/getlist-by-nomor-order/:nomor_order", controller.GetListOrderLabPaItems)
		orderObatNonlist.POST("/send/:nomor_order", controller.Publish)
		orderObatNonlist.DELETE("/delete/:id", controller.DeleteOrderLabPaItems)
		orderObatNonlist.PUT("/update-order", controller.Update)
	}
}
