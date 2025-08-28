package pemeriksaanfungsi_faal_paru

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PemeriksaanFungsiFaalParuServer interface {
	Init()
}

type pemeriksaanFungsiFaalParuServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewPemeriksaanFungsiFaalParuServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *pemeriksaanFungsiFaalParuServer {
	return &pemeriksaanFungsiFaalParuServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *pemeriksaanFungsiFaalParuServer) Init() {
	service := NewPemeriksaanFungsiFaalParuService(s.database)
	controller := NewPemeriksaanFungsiFaalParuController(service)

	pemeriksaanFungsiFaalParu := s.apiRoutes.Group("/v1.0/erm/pemeriksaan-fungsi-faal-paru")
	{
		pemeriksaanFungsiFaalParu.POST("/create", controller.Create)
		pemeriksaanFungsiFaalParu.GET("/getlist", controller.GetList)
		pemeriksaanFungsiFaalParu.GET("/get-by-id/:id", controller.GetByID)
		pemeriksaanFungsiFaalParu.GET("/get-by-no-rm/:no_rm", controller.GetByNoRM)
		pemeriksaanFungsiFaalParu.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)
		pemeriksaanFungsiFaalParu.PUT("/update", controller.Update)
		pemeriksaanFungsiFaalParu.DELETE("/delete/:id", controller.Delete)
	}
}
