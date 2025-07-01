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
		err := s.database.AutoMigrate(&OrderLab{}, &OrderLabItems{}, &TindakanBersamaLab{})
		if err != nil {
			log.Printf("Failed to auto migrate Order Lab: %v", err)
		}
	}

	service := NewOrderLabService(s.database, s.nc)
	controller := NewOrderLabController(service)

	orderLab := s.apiRoutes.Group("/v1.0/order-lab")
	{
		orderLab.POST("/create-order", controller.Create)
		orderLab.POST("/create-order-lab-items", controller.CreateOrderLabItems)
		orderLab.PUT("/buka-status-order/:nomor_order", controller.BukaStatusOrder)
		orderLab.GET("/getlist-by-no-registrasi/:no_registrasi", controller.GetListByNoRegistrasi)
		orderLab.GET("/getlist-by-nomor-order/:nomor_order", controller.GetListOrderLabItems)
		orderLab.POST("/send/:nomor_order", controller.Publish)
		orderLab.DELETE("/delete/:id", controller.DeleteOrderLabItems)
		orderLab.PUT("/update-order", controller.Update)
		orderLab.GET("/get-items-by-id/:id", controller.GetOrderLabItemByID)
		orderLab.POST("/create-tindakan-lab", controller.CreateTindakanLab)
		orderLab.DELETE("/delete-tindakan-lab/:id", controller.DeleteTindakanLab)
		orderLab.GET("/get-list-tindakan-lab/:nomor_order", controller.GetListTindakanLab)
		orderLab.POST("/send-billing-lab/:nomor_order", controller.SendToLab)
		orderLab.DELETE("/delete-order/:nomor_order", controller.DeleteOrderLab)
		orderLab.POST("/create-sample", controller.CreateSample)
		orderLab.DELETE("/delete-sample/:id", controller.DeleteSample)
		orderLab.GET("/get-list-sample/:nomor_order", controller.GetListSample)
		orderLab.POST("/create-tindakan-bersama-lab", controller.CreateTindakanBersamaLab)
		orderLab.DELETE("/delete-tindakan-bersama-lab/:id", controller.DeleteTindakanBersamaLab)
		orderLab.GET("/get-list-tindakan-bersama-lab/:nomor_order", controller.GetListTindakanBersamaLab)
		orderLab.POST("/create-sub-items", controller.CreateOrderLabSubItems)
		orderLab.DELETE("/delete-sub-items/:id", controller.DeleteOrderLabSubItems)
		orderLab.GET("/get-list-sub-items/:nomor_order", controller.GetListOrderLabSubItems)
	}
}
