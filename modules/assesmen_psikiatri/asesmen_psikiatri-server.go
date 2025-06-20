package assesmen_psikiatri

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AsesmenAwalMedisServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewAsesmenAwalMedisServer(router *gin.RouterGroup, db *gorm.DB) *AsesmenAwalMedisServer {
	return &AsesmenAwalMedisServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *AsesmenAwalMedisServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&AsesmenAwalMedis{})
		if err != nil {
			log.Printf("Failed to auto migrate AsesmenAwalMedis: %v", err)
		}
	}

	asesmenController := NewAsesmenAwalMedisController(s.db)

	asesmenRouter := s.router.Group(s.version + "/asesmen-awal-medis")
	{
		asesmenRouter.POST("/create", func(ctx *gin.Context) {
			result, err := asesmenController.Create(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.PUT("/update", func(ctx *gin.Context) {
			result, err := asesmenController.Update(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.DELETE("/delete/:id", func(ctx *gin.Context) {
			err := asesmenController.Delete(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, gin.H{"message": "Data berhasil dihapus"})
		})

		asesmenRouter.GET("/getlist", func(ctx *gin.Context) {
			result, err := asesmenController.GetList(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.GET("/riwayat/:no_registrasi/:no_rm", func(ctx *gin.Context) {
			result, err := asesmenController.GetList(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.PUT("/update-photos/:id", func(ctx *gin.Context) {
			result, err := asesmenController.UpdatePhotos(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.PUT("/update-step-dua", func(ctx *gin.Context) {
			result, err := asesmenController.UpdateStepDua(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		asesmenRouter.GET("/get-by-id/:id", func(ctx *gin.Context) {
			result, err := asesmenController.GetByID(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})
	}
}
