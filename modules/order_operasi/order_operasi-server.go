package order_operasi

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderOperasiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	nc        *nats.Conn
	version   string
}

func NewOrderOperasiServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderOperasiServer {
	return &OrderOperasiServer{
		apiRoutes: apiR,
		database:  db,
		nc:        nc,
		version:   ver,
	}
}

func (s *OrderOperasiServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {

		err_1 := s.database.AutoMigrate(&OrderOperasi{})
		if err_1 != nil {
			log.Printf("Failed to auto migrate Order Operasi: %v", err)
		}
	}
	service2 := NewOrderOperasiService(s.database, s.nc)
	controller := NewOrderOperasiController(service2)
	orderRadiologi := s.apiRoutes.Group("/v1.0/order-operasi")
	{
		orderRadiologi.POST("/create-order", controller.CreateOrder)
		orderRadiologi.GET("/getlist-order-by-no-registrasi/:no_registrasi", controller.GetListOrderByNoRegistrasi)
		orderRadiologi.PUT("/update-order", controller.UpdateOrder)
		orderRadiologi.POST("/send-order/:nomor_order", controller.PublishOrder)
		orderRadiologi.DELETE("/delete-order/:nomor_order", controller.DeleteOrder)
	}
}
