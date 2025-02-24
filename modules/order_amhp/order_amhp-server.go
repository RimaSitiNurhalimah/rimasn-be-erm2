package orderamhp

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderAmhpServer interface {
	Init()
}

type orderAmhpServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderAmhpServer(apiR *gin.RouterGroup, db *gorm.DB, nc *nats.Conn, ver string) *orderAmhpServer {
	return &orderAmhpServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *orderAmhpServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err_1 := s.database.AutoMigrate(&OrderAmhp{})
		err_2 := s.database.AutoMigrate(&OrderBarangAmhp{})
		if err_1 != nil || err_2 != nil {
			log.Printf("Failed to auto migrate Order AMHP: %v", err)
		}
	}
	service := NewOrderAmhpService(s.database, s.nc)
	controller := NewOrderAmhpController(service)
	orderAmhp := s.apiRoutes.Group("/v1.0/erm/order-amhp")
	{
		orderAmhp.POST("/create", controller.CreateOrderAmhp)
		orderAmhp.POST("/create-order-barang-amhp", controller.CreateOrderBarangAmhp)
		orderAmhp.GET("/getlist-order-amhp-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderAmhp.GET("/getlist-order-barang-amhp-by-nomor-order/:nomor_order", controller.GetListByNomorOrder)
		orderAmhp.DELETE("/delete-order-amhp-by-id/:id", controller.DeleteOrderBhpById)
		orderAmhp.DELETE("/delete-order-amhp/:nomor_order", controller.DeleteOrderAmhp)
		orderAmhp.PUT("/update-order-barang-amhp", controller.UpdateOrderBarangAmhp)
		orderAmhp.POST("/send-order-amhp/:nomor_order", controller.SendOrderAmhp)
		orderAmhp.POST("/send-billing-amhp/:nomor_order", controller.SendBillingAmhp)
		orderAmhp.GET("/getlist-order-amhp-barang-amhp/:no_registrasi", controller.GetListOrderAmhpBarangAmhpStatus)
	}
}
