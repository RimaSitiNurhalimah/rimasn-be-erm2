package parusitologi

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PemeriksaanParuSitologiServer interface {
	Init()
}

type pemeriksaanParuSitologiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewPemeriksaanParuSitologiServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *pemeriksaanParuSitologiServer {
	return &pemeriksaanParuSitologiServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *pemeriksaanParuSitologiServer) Init() {
	service := NewPemeriksaanParuSitologiService(s.database)
	controller := NewPemeriksaanParuSitologiController(service)

	pemeriksaanParuSitologi := s.apiRoutes.Group("/v1.0/erm/pemeriksaan-sitologi-paru")
	{
		pemeriksaanParuSitologi.POST("/create", controller.Create)
		pemeriksaanParuSitologi.GET("/getlist", controller.GetList)
		pemeriksaanParuSitologi.GET("/get-by-id/:id", controller.GetByID)
		pemeriksaanParuSitologi.GET("/get-by-no-rm/:no_rm", controller.GetByNoRM)
		pemeriksaanParuSitologi.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)
		pemeriksaanParuSitologi.PUT("/update", controller.Update)
		pemeriksaanParuSitologi.DELETE("/delete/:id", controller.Delete)
	}
}
