package pengkajianbedah

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianBedahServer struct {
	router  *gin.RouterGroup
	db      *gorm.DB
	version string
}

func NewPengkajianBedahServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianBedahServer {
	return &PengkajianBedahServer{
		router:  router,
		db:      db,
		version: "/v1.0",
	}
}

func (s *PengkajianBedahServer) Init() {
	configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianBedah{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

	pengkajianBedahController := NewPengkajianBedahController(s.db)

	pengkajianBedahRouter := s.router.Group(s.version + "/pengkajianbedah")
	{
		pengkajianBedahRouter.POST("/create", func(ctx *gin.Context) {
			result, err := pengkajianBedahController.Create(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		pengkajianBedahRouter.GET("/getlist", func(ctx *gin.Context) {
			result, err := pengkajianBedahController.GetList(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		pengkajianBedahRouter.PUT("/update", func(ctx *gin.Context) {
			result, err := pengkajianBedahController.Update(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, result)
		})

		pengkajianBedahRouter.DELETE("/delete/:id", func(ctx *gin.Context) {
			err := pengkajianBedahController.Delete(ctx)
			if err != nil {
				ctx.JSON(400, gin.H{"error": err.Error()})
				return
			}
			ctx.JSON(200, gin.H{"message": "Data berhasil dihapus"})
		})
	}
}