package orderbhp

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderBhpServer interface {
	Init()
}

type orderBhpServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderBhpServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *orderBhpServer {
	return &orderBhpServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *orderBhpServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err_1 := s.database.AutoMigrate(&OrderBhp{})
		err_2 := s.database.AutoMigrate(&OrderBarangBhp{})
		if err_1 != nil || err_2 != nil {
			log.Printf("Failed to auto migrate Order BHP: %v", err)
		}
	}
	service := NewOrderBhpService(s.database, s.nc)
	controller := NewOrderBhpController(service)
	orderBhp := s.apiRoutes.Group("/v1.0/erm/order-bhp")
	{
		orderBhp.POST("/create", controller.CreateOrderBhp)
		orderBhp.POST("/create-order-barang-bhp", controller.CreateOrderBarangBhp)
		orderBhp.GET("/getlist-order-bhp-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderBhp.GET("/getlist-order-barang-bhp-by-nomor-order/:nomor_order", controller.GetListByNomorOrder)
		orderBhp.DELETE("/delete-order-bhp-by-id/:id", controller.DeleteOrderBhpById)
		orderBhp.DELETE("/delete-order-bhp/:nomor_order", controller.DeleteOrderBhp)
		orderBhp.POST("/send-order-bhp/:nomor_order", controller.SendOrderBhp)
		orderBhp.GET("/getlist-order-bhp-barang-bhp/:no_registrasi", controller.GetListOrderBhpBarangBhpStatus)
		orderBhp.PUT("/update-order-barang-bhp", controller.UpdateOrderBarangBhp)
		orderBhp.POST("/send-billing-bhp/:nomor_order", controller.SendBillingBhp)
	}
}
