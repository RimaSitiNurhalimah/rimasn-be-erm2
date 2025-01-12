package pengkajian_non_bedah

import (
	"be-erm/helper"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PengkajianNonBedahServer struct {
    router  *gin.RouterGroup
    db      *gorm.DB
    version string
}

func NewPengkajianNonBedahServer(router *gin.RouterGroup, db *gorm.DB) *PengkajianNonBedahServer {
    return &PengkajianNonBedahServer{
        router:  router,
        db:      db,
        version: "/v1.0",
    }
}

func (s *PengkajianNonBedahServer) Init() {
    configEnv, err := helper.LoadConfig(".")
	if err != nil {
		log.Fatal("Cannot load config:", err)
	}
	if configEnv.IsMigrate == "Y" {
		err := s.db.AutoMigrate(&PengkajianNonBedah{})
		if err != nil {
			log.Printf("Failed to auto migrate PasienHemodialisa: %v", err)
		}
	}

    pengkajianNonBedahController := NewPengkajianNonBedahController(s.db)

    pengkajianNonBedahRouter := s.router.Group(s.version + "/pengkajiannonbedah")
    {
        pengkajianNonBedahRouter.POST("/create", func(ctx *gin.Context) {
            result, err := pengkajianNonBedahController.Create(ctx)
            if err != nil {
                ctx.JSON(400, gin.H{"error": err.Error()})
                return
            }
            ctx.JSON(200, result)
        })
        pengkajianNonBedahRouter.GET("/getlist", func(ctx *gin.Context) {
            result, err := pengkajianNonBedahController.GetList(ctx)
            if err != nil {
                ctx.JSON(400, gin.H{"error": err.Error()})
                return
            }
            ctx.JSON(200, result)
        })    
        pengkajianNonBedahRouter.DELETE("/delete/:id", func(ctx *gin.Context) {
            err := pengkajianNonBedahController.Delete(ctx)
            if err != nil {
                ctx.JSON(400, gin.H{"error": err.Error()})
                return
            }
            ctx.JSON(200, gin.H{"message": "Data berhasil dihapus"})
        })
        pengkajianNonBedahRouter.PUT("/update", func(ctx *gin.Context) {
            result, err := pengkajianNonBedahController.Update(ctx)
            if err != nil {
                ctx.JSON(400, gin.H{"error": err.Error()})
                return
            }
            ctx.JSON(200, result)
        })
    }
}
