package order_mcu

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderMCUServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderMCUServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *OrderMCUServer {
	return &OrderMCUServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *OrderMCUServer) Init() {
	service := NewOrderMCUService(s.database, s.nc)

	controller := NewOrderMCUController(service)

	orderMcu := s.apiRoutes.Group("/v1.0/erm/order-mcu")
	{
		orderMcu.GET("/get-list", controller.GetListOrderMCU)
		orderMcu.GET("/get-by-nomor-order/:nomor_order", controller.GetOrderMCUByNomorOrder)
		orderMcu.GET("/get-by-no-registrasi/:no_registrasi", controller.GetOrderMCUByNoRegistrasi)
		orderMcu.GET("/items/get-list", controller.GetListOrderMCUItems)
		orderMcu.GET("/items/get-by-id/:id", controller.GetOrderMCUItemByID)
		orderMcu.PUT("/items/update", controller.UpdateOrderMCUItem)
		orderMcu.PUT("/items/update-kirim-ke-tujuan/:id", controller.UpdateOrderMCUItemKirimKeTujuan)
		orderMcu.GET("/items/get-by-nomor-order/:nomor_order", controller.GetOrderMCUItemsByNomorOrder)
	}
}
