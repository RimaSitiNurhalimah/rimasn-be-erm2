package pasienhemodialisa

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienHemodialisaServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienHemodialisaServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienHemodialisaServer {
	return &PasienHemodialisaServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienHemodialisaServer) Init() {
	envConfig, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config from file:", err)
	}

	apiBaseUrl := envConfig.SimrsBaseUrl
	schema := "erm"
	tipeBaseUrl := "be-erm2"

	configEnv, err := helper.LoadConfigFromAPI(apiBaseUrl, schema, tipeBaseUrl)
	if err != nil {
		log.Printf("Gagal memuat konfigurasi dari API: %v", err)
		// Fallback ke config dari file jika API gagal
		configEnv = envConfig
	} else {
		log.Println("Berhasil memuat konfigurasi dari API")
	}

	// Initialize SIMRS client
	simrsClient := simrs_client.NewClient(configEnv.SimrsBaseUrl, configEnv.Apig, configEnv.Token)

	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PasienHemodialisa{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pasienHemodialisaService := NewPasienHemodialisaService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienHemodialisaController := NewPasienHemodialisaController(pasienHemodialisaService, tindakanService)

	pasienHemodialisaRouter := s.router.Group(s.version + "/pasien-hemodialisa")
	{
		pasienHemodialisaRouter.GET("/getlist", pasienHemodialisaController.GetList)
		pasienHemodialisaRouter.GET("/count", pasienHemodialisaController.GetCount)
		pasienHemodialisaRouter.PUT("/update/status/:no_registrasi", pasienHemodialisaController.UpdateStatus)
		pasienHemodialisaRouter.GET("/getlist/selesai-layanan", pasienHemodialisaController.GetListSelesaiLayanan)
		pasienHemodialisaRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienHemodialisaController.GetByNoRegistrasi)
		pasienHemodialisaRouter.GET("/getlist-all", pasienHemodialisaController.GetListKhususCasemix)
		pasienHemodialisaRouter.PUT("/buka-layanan/:no_registrasi", pasienHemodialisaController.BukaLayanan)
		pasienHemodialisaRouter.PUT("/batal-layanan/:no_registrasi", pasienHemodialisaController.BatalLayanan)
		pasienHemodialisaRouter.PUT("/selesai-layanan/:no_registrasi", pasienHemodialisaController.SelesaiLayanan)
	}
}
