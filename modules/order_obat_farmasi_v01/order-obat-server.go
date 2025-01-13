package order_obat_farmasi_v01

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatFarmasiServer interface {
	Init()
}

type orderObatFarmasiServer struct {
	apiRoutes *gin.RouterGroup
	database  *gorm.DB
	version   string
	nc        *nats.Conn
}

func NewOrderObatFarmasiServer(apiR *gin.RouterGroup, db *gorm.DB, ver string, nc *nats.Conn) *orderObatFarmasiServer {
	return &orderObatFarmasiServer{
		apiRoutes: apiR,
		database:  db,
		version:   ver,
		nc:        nc,
	}
}

func (s *orderObatFarmasiServer) Init() {
	basePath := "/" + s.version + "/erm/order-obat-farmasi"

	orderObatFarmasiControl := NewOrderFarmasiController(s.database, s.nc)

	s.apiRoutes.GET(basePath+"/getlist", func(ctx *gin.Context) {
		result := orderObatFarmasiControl.GetList(ctx)
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.POST(basePath+"/create", func(ctx *gin.Context) {
		result, err := orderObatFarmasiControl.Create(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.PUT(basePath+"/update", func(ctx *gin.Context) {
		result, err := orderObatFarmasiControl.Update(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})


	s.apiRoutes.GET(basePath+"/get-by-no-registrasi/:no_registrasi", func(ctx *gin.Context) {
		result, err := orderObatFarmasiControl.GetByNoRegistrasi(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.DELETE(basePath+"/delete-by-id/:nomor_resep", func(ctx *gin.Context) {
		err := orderObatFarmasiControl.Delete(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
	})

	s.apiRoutes.GET(basePath+"/get-by-nomor-resep/:nomor_resep", func(ctx *gin.Context) {
		result, err := orderObatFarmasiControl.GetById(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	
		ctx.JSON(http.StatusOK, result)
	})

	s.apiRoutes.POST(basePath+"/sendto/:nomor_resep", func(ctx *gin.Context) {
		result, err := orderObatFarmasiControl.SendToErm(ctx)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if result.NomorResep == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Gagal mengirim data rawat Jalan2"})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "Data rawat jalan berhasil dikirim",
			"data":    result,
		})
	})
	
}
