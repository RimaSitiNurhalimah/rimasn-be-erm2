package pasienrawatbersama

import (
	"be-erm/modules/tindakan"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKonsulServer interface {
	Init()
}

type pasienRawatBersamaServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewPasienRawatBersamaServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *pasienRawatBersamaServer {
	return &pasienRawatBersamaServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *pasienRawatBersamaServer) Init() {
	// err := s.database.AutoMigrate(&PasienRawatBersama{})
	// if err != nil {
	// 	log.Printf("Failed to auto migrate Pasien Rawat Bersama: %v", err)
	// }

	service := NewPasienRawatBersamaService(s.database, s.nc)
	tindakanService := tindakan.NewTindakanService(s.database, s.nc)
	controller := NewPasienRawatBersamaController(service, tindakanService)

	pasienRawatBersama := s.apiRoutes.Group("/v1.0/pasien-rawat-bersama")
	{
		pasienRawatBersama.POST("/create", controller.CreatePasienRawatBersama)
		pasienRawatBersama.GET("/getlist-dokter-pengirim", controller.GetListPasienRawatBersamaPengirim)
		pasienRawatBersama.GET("/getlist-dokter-penerima", controller.GetListPasienRawatBersamaPenerima)
		pasienRawatBersama.GET("/get-by-id/:id", controller.GetPasienRawatBersamaById)
		pasienRawatBersama.PUT("/kirim-pasien-rawat-bersama", controller.UpdatePasienRawatBersamaResponse)
		pasienRawatBersama.PUT("/update-data-rawat-bersama", controller.UpdatePasienRawatBersamaPengirim)
		pasienRawatBersama.POST("/send/:id", controller.SendPasienRawatBersama)
		pasienRawatBersama.DELETE("/delete-pasien-rawat-bersama/:id", controller.DeletePasienRawatBersama)
		pasienRawatBersama.PUT("/update-status-selesai-layanan/:id", controller.UpdateStatusSelesaiLayanan)
	}
}
