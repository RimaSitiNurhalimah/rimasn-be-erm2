package pasieninsentivecare

import (
	"be-erm/helper"
	"be-erm/modules/simrs_client"
	"be-erm/modules/tindakan"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienInsentiveCareServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewPasienInsentiveCareServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *PasienInsentiveCareServer {
	return &PasienInsentiveCareServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *PasienInsentiveCareServer) Init() {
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
		err := s.db.AutoMigrate(&PasienInsentiveCare{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienInsentiveCare: %v", err)
		}
	}

	pasienInsentiveCareService := NewPasienInsentiveCareService(s.db, s.nc, simrsClient)
	tindakanService := tindakan.NewTindakanService(s.db, s.nc)
	pasienInsentiveCareController := NewPasienInsentiveCareController(pasienInsentiveCareService, tindakanService)

	pasienInsentiveCareRouter := s.router.Group(s.version + "/pasien-insentive-care")
	{
		pasienInsentiveCareRouter.GET("/getlist", pasienInsentiveCareController.GetList)
		pasienInsentiveCareRouter.PUT("/update/status/:no_registrasi", pasienInsentiveCareController.UpdateStatus)
		pasienInsentiveCareRouter.GET("/getlist/selesai-layanan", pasienInsentiveCareController.GetListSelesaiLayanan)
		pasienInsentiveCareRouter.GET("/getlist/by-no-registrasi/:no_registrasi", pasienInsentiveCareController.GetByNoRegistrasi)
	}
}
