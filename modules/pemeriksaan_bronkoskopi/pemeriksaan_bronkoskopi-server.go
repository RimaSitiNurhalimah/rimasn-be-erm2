package pemeriksaanbronkoskopi

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PemeriksaanBronkoskopiServer interface {
	Init()
}

type pemeriksaanBronkoskopiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewPemeriksaanBronkoskopiServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *pemeriksaanBronkoskopiServer {
	return &pemeriksaanBronkoskopiServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *pemeriksaanBronkoskopiServer) Init() {
	service := NewPemeriksaanBronkoskopiService(s.database)
	controller := NewPemeriksaanBronkoskopiController(service)

	pemeriksaanBronkoskopi := s.apiRoutes.Group("/v1.0/erm/pemeriksaan-bronkoskopi")
	{
		pemeriksaanBronkoskopi.POST("/create", controller.Create)
		pemeriksaanBronkoskopi.GET("/getlist", controller.GetList)
		pemeriksaanBronkoskopi.GET("/get-by-id/:id", controller.GetByID)
		pemeriksaanBronkoskopi.GET("/get-by-no-rm/:no_rm", controller.GetByNoRM)
		pemeriksaanBronkoskopi.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)
		pemeriksaanBronkoskopi.PUT("/update", controller.Update)
		pemeriksaanBronkoskopi.DELETE("/delete/:id", controller.Delete)
	}
}
