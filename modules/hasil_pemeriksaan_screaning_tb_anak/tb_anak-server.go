package screeningtbanak

import (
	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type ScreeningTbAnakServer interface {
	Init()
}

type screeningTbAnakServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewScreeningTbAnakServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *screeningTbAnakServer {
	return &screeningTbAnakServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *screeningTbAnakServer) Init() {
	service := NewScreeningTbAnakService(s.database)
	controller := NewScreeningTbAnakController(service)

	screeningTbAnak := s.apiRoutes.Group("/v1.0/erm/screening-tb-anak")
	{
		screeningTbAnak.POST("/create", controller.Create)
		screeningTbAnak.GET("/getlist", controller.GetList)
		screeningTbAnak.GET("/get-by-id/:id", controller.GetByID)
		screeningTbAnak.GET("/get-by-no-rm/:no_rm", controller.GetByNoRM)
		screeningTbAnak.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)
		screeningTbAnak.PUT("/update", controller.Update)
		screeningTbAnak.DELETE("/delete/:id", controller.Delete)
	}
}
