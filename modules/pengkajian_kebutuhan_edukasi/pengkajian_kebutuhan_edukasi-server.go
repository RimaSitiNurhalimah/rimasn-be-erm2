package pengkajian_kebutuhan_edukasi

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianKebutuhanEdukasiServer struct {
	api *gin.Engine
	db  *gorm.DB
}

func NewPengkajianKebutuhanEdukasiServer(api *gin.Engine, db *gorm.DB) *PengkajianKebutuhanEdukasiServer {
	return &PengkajianKebutuhanEdukasiServer{
		api: api,
		db:  db,
	}
}

func (s *PengkajianKebutuhanEdukasiServer) Init() {
	service := NewPengkajianKebutuhanEdukasiService(s.db)
	controller := NewPengkajianKebutuhanEdukasiController(service)

	// Group routes untuk pengkajian kebutuhan edukasi
	pengkajianGroup := s.api.Group("/v1.0/erm/pengkajian-kebutuhan-edukasi")
	{	
		// CRUD operations
		pengkajianGroup.POST("/create", controller.Create)
		pengkajianGroup.GET("/getlist", controller.GetList)
		pengkajianGroup.GET("/get-by-id/:id", controller.GetByID)
		pengkajianGroup.PUT("/update", controller.Update)
		pengkajianGroup.DELETE("delete/:id", controller.Delete)

		// Additional search endpoints
		pengkajianGroup.GET("/get-by-no-rm/:no_rm", controller.GetByNoRM)
		pengkajianGroup.GET("/get-by-no-registrasi/:no_registrasi", controller.GetByNoRegistrasi)
	}
}
