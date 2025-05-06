package assesmenawalrehabmedis

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalRehabMedisServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalRehabMedisServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalRehabMedisServer {
	return &AsesmenAwalRehabMedisServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalRehabMedisServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalRehabMedis{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalRehabMedis: %v", err)
		}
	}

	asesmenAwalRehabMedisService := NewAsesmenAwalRehabMedisService(s.db)
	asesmenAwalRehabMedisController := NewAsesmenAwalRehabMedisController(asesmenAwalRehabMedisService)

	asesmenAwalRehabMedisRouter := s.router.Group(s.version + "/rehab-medis")
	{
		asesmenAwalRehabMedisRouter.POST("/create-asesmen-awal", asesmenAwalRehabMedisController.Create)
		asesmenAwalRehabMedisRouter.PUT("/update-asesmen-awal", asesmenAwalRehabMedisController.Update)
		asesmenAwalRehabMedisRouter.GET("/getlist-asesmen-awal", asesmenAwalRehabMedisController.GetList)
		asesmenAwalRehabMedisRouter.DELETE("/delete-asesmen-awal/:nomor_order", asesmenAwalRehabMedisController.Delete)
		asesmenAwalRehabMedisRouter.PUT("/update-status-program-terapi/:nomor_order", asesmenAwalRehabMedisController.UpdateStatusProgramTerapi)
		asesmenAwalRehabMedisRouter.GET("/get-asesmen-awal-by-no-rm/:no_rm", asesmenAwalRehabMedisController.GetByNoRm)
		asesmenAwalRehabMedisRouter.POST("/create-terapi-pasien", asesmenAwalRehabMedisController.CreateTerapiPasienRehabMedis)
		asesmenAwalRehabMedisRouter.DELETE("/delete-terapi-pasien/:id", asesmenAwalRehabMedisController.DeleteTerapiPasienRehabMedis)
		asesmenAwalRehabMedisRouter.GET("/get-terapi-pasien-by-nomor-order/:nomor_order", asesmenAwalRehabMedisController.GetTerapiPasienRehabMedisByNomorOrder)
		asesmenAwalRehabMedisRouter.PUT("/update-hasil-terapi-pasien", asesmenAwalRehabMedisController.UpdateHasilTerapiPasienRehabMedis)
		asesmenAwalRehabMedisRouter.PUT("/update-terapi-pasien", asesmenAwalRehabMedisController.UpdateTerapiPasienRehabMedis)
	}
}
