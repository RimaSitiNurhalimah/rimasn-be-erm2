package cppt

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"

	"gorm.io/gorm"
)

type CpptServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	nc      *nats.Conn
	version string
}

func NewCpptServer(router *gin.RouterGroup, db *gorm.DB, nc *nats.Conn) *CpptServer {
	return &CpptServer{
		router:  router,
		db:      db,
		nc:      nc,
		version: "/v1.0",
	}
}

func (s *CpptServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&Cppt{})
		if err != nil {
			log.Printf("Failed to auto migrate Cppt: %v", err)
		}
		err = s.db.AutoMigrate(&DeskripsiTindakan{})
		if err != nil {
			log.Printf("Failed to auto migrate DeskripsiTindakan: %v", err)
		}
	}
	cpptService := NewCpptService(s.db, s.nc)
	cpptController := NewCpptController(cpptService)

	cpptRouter := s.router.Group(s.version + "/cppt")
	{
		cpptRouter.GET("/get-list-all", cpptController.GetListAll)
		cpptRouter.GET("/get-list-by", cpptController.GetListBy)
		cpptRouter.POST("/create", cpptController.Create)
		cpptRouter.PUT("/update", cpptController.Update)
		cpptRouter.PUT("/update-evaluasi", cpptController.UpdateEvaluasi)
		cpptRouter.PUT("/update-diagnosa-primer", cpptController.UpdateDiagnosaPrimer)
		cpptRouter.DELETE("/deletebyid/:id_cppt", cpptController.Delete)
		cpptRouter.PUT("/sendtormbyid", cpptController.SendToRmById)
		cpptRouter.GET("/riwayat-cppt/:no_registrasi/:no_rm", cpptController.RiwayatCppt)
		cpptRouter.POST("/create-diagnosa-sekunder", cpptController.CreateDiagnosaSekunder)
		cpptRouter.POST("/create-tindakan-dokter", cpptController.CreateTindakanDokter)
		cpptRouter.POST("/create-diagnosa-sekunder-perawat", cpptController.CreateDiagnosaSekunderPerawat)
		cpptRouter.POST("/create-tindakan-perawat", cpptController.CreateTindakanPerawat)
		cpptRouter.DELETE("/delete-diagnosa-sekunder/:id", cpptController.DeleteDiagnosaSekunder)
		cpptRouter.DELETE("/delete-tindakan-dokter/:id", cpptController.DeleteTindakanDokter)
		cpptRouter.DELETE("/delete-diagnosa-sekunder-perawat/:id", cpptController.DeleteDiagnosaSekunderPerawat)
		cpptRouter.DELETE("/delete-tindakan-perawat/:id", cpptController.DeleteTindakanPerawat)
		cpptRouter.GET("/list-diagnosa-tindakan-dokter/:no_registrasi", cpptController.GetListDiagnosaAndTindakanDokter)
		cpptRouter.GET("/list-diagnosa-tindakan-perawat/:no_registrasi", cpptController.GetListDiagnosaAndTindakanPerawat)
		cpptRouter.PUT("/update-diagnosa-sekunder", cpptController.UpdateDiagnosaSekunder)
		cpptRouter.PUT("/update-tindakan-dokter", cpptController.UpdateTindakanDokter)
		cpptRouter.PUT("/update-diagnosa-sekunder-perawat", cpptController.UpdateDiagnosaSekunderPerawat)
		cpptRouter.PUT("/update-tindakan-perawat", cpptController.UpdateTindakanPerawat)
		cpptRouter.POST("/create-diagnosa-sekunder-rekam-medik", cpptController.CreateDiagnosaSekunderRekamMedik)
		cpptRouter.POST("/create-tindakan-dokter-rekam-medik", cpptController.CreateTindakanDokterRekamMedik)
		cpptRouter.PUT("/update-diagnosa-sekunder-rekam-medik", cpptController.UpdateDiagnosaSekunderRekamMedik)
		cpptRouter.PUT("/update-tindakan-dokter-rekam-medik", cpptController.UpdateTindakanDokterRekamMedik)
		cpptRouter.DELETE("/delete-diagnosa-sekunder-rekam-medik/:id", cpptController.DeleteDiagnosaSekunderRekamMedik)
		cpptRouter.DELETE("/delete-tindakan-dokter-rekam-medik/:id", cpptController.DeleteTindakanDokterRekamMedik)
		cpptRouter.GET("/list-diagnosa-tindakan-dokter-rekam-medik/:no_registrasi", cpptController.GetListDiagnosaAndTindakanDokterRekamMedik)
		cpptRouter.PUT("/update-by-order-operasi", cpptController.UpdateCpptByOrderOperasi)
		cpptRouter.GET("/get-icd10-grouped-rekam-medik", cpptController.GetIcd10GroupedByKategoriRekamMedik)

		// CRUD DeskripsiTindakan
		cpptRouter.POST("/deskripsi-tindakan/create", cpptController.CreateDeskripsiTindakan)
		cpptRouter.GET("/deskripsi-tindakan/getlist", cpptController.GetListDeskripsiTindakan)
		cpptRouter.GET("/deskripsi-tindakan/get-by-id/:id", cpptController.GetDeskripsiTindakanByID)
		cpptRouter.PUT("/deskripsi-tindakan/update", cpptController.UpdateDeskripsiTindakan)
		cpptRouter.DELETE("/deskripsi-tindakan/delete/:id", cpptController.DeleteDeskripsiTindakan)
		cpptRouter.GET("/deskripsi-tindakan/get-by-id-tindakan/:id_tindakan", cpptController.GetDeskripsiTindakanByIDTindakan)
	}
}
