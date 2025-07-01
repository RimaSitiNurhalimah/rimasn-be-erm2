package pasienkonsul

import (
	"be-erm/modules/tindakan"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKonsulServer interface {
	Init()
}

type pasienKonsulServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewPasienKonsulServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *pasienKonsulServer {
	return &pasienKonsulServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *pasienKonsulServer) Init() {
	service := NewPasienKonsulService(s.database, s.nc)
	tindakanService := tindakan.NewTindakanService(s.database, s.nc)
	controller := NewPasienKonsulController(service, tindakanService)

	pasienKonsul := s.apiRoutes.Group("/v1.0/pasien-konsul")
	{
		pasienKonsul.POST("/create-konsul", controller.CreatePasienKonsul)
		pasienKonsul.GET("/getlist-dokter-pengirim", controller.GetListPasienKonsulPengirim)
		pasienKonsul.GET("/getlist-dokter-penerima", controller.GetListPasienKonsulPenerima)
		pasienKonsul.GET("/get-by-id/:id", controller.GetPasienKonsulById)
		pasienKonsul.PUT("/update-jawaban-konsul", controller.UpdatePasienKonsulResponse)
		pasienKonsul.PUT("/update-data-konsul", controller.UpdatePasienKonsulPengirim)
		pasienKonsul.PUT("/batalkan-konsul", controller.BatalkanKonsul)
		pasienKonsul.POST("/send/:id", controller.SendPasienKonsul)
		pasienKonsul.DELETE("/delete-pasien-konsul/:id", controller.DeletePasienKonsul)
		pasienKonsul.PUT("/update-status-selesai-layanan/:id", controller.UpdateStatusSelesaiLayanan)
	}
}
