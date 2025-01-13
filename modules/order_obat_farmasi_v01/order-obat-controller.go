package order_obat_farmasi_v01

import (
	"errors"
	"strconv"
	"time"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderFarmasiController interface {
	GetList(ctx *gin.Context) ListResponse
	Create(ctx *gin.Context) (OrderFarmasi, error)
	Update(ctx *gin.Context) (OrderFarmasi, error)
	Delete(ctx *gin.Context) error
	GetById(ctx *gin.Context) (OrderFarmasi, error)
	SendToErm(ctx *gin.Context) (OrderFarmasi, error) 
	GetByNoRegistrasi(ctx *gin.Context) (OrderFarmasi, error)
}

type orderFarmasiController struct {
	service OrderFarmasiService
}

func NewOrderFarmasiController(db *gorm.DB, nc *nats.Conn) OrderFarmasiController {
	return &orderFarmasiController{
		service: NewOrderFarmasiService(db, nc),
	}
}

type ListResponse struct {
	TotalRows int64          `json:"total_row"`
	Data      []OrderFarmasi `json:"data"`
}

func (c *orderFarmasiController) GetList(ctx *gin.Context) ListResponse {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	search := ctx.DefaultQuery("search", "")

	data, totalData := c.service.GetList(limit, offset, page, sort, order, search)

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}
}

func (c *orderFarmasiController) GetByNoRegistrasi(ctx *gin.Context) (OrderFarmasi, error) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		return OrderFarmasi{}, errors.New("Parameter no_registrasi tidak valid")
	}

	result := c.service.GetByNoRegistrasi(noRegistrasi)
	if result.NoRegistrasi == "" {
		return OrderFarmasi{}, errors.New("Data order  farmasi tidak ditemukan")
	}

	return result, nil
}

func (c *orderFarmasiController) GetById(ctx *gin.Context) (OrderFarmasi, error) {
	id := ctx.Param("nomor_resep")
	if id == "" {
		return OrderFarmasi{}, errors.New("Parameter id tidak valid, silakan periksa kembali input yang diberikan")
	}

	order := c.service.GetById(id)
	if order.NomorResep != "" {
		return OrderFarmasi{}, errors.New("Data unit layanan tidak ditemukan, silakan periksa kembali input yang diberikan")
	}

	return order, nil
}

func (c *orderFarmasiController) Create(ctx *gin.Context) (OrderFarmasi, error) {
	var orderFarmasi OrderFarmasi
	var orderFarmasiCreate OrderFarmasiCreate

	// Validasi input JSON
	if err := ctx.ShouldBindJSON(&orderFarmasiCreate); err != nil {
		return OrderFarmasi{}, errors.New("format data tidak valid, silakan periksa kembali input yang diberikan")
	}
	now := time.Now()

	orderFarmasi = OrderFarmasi{
		Draf:             now.Format("02-01-2006 15:04:05"),
		NoRegistrasi:     orderFarmasiCreate.NoRegistrasi,
		NoRm:             orderFarmasiCreate.NoRm,
		KdInstalasi:      orderFarmasiCreate.KdInstalasi,
		NmInstalasi:      orderFarmasiCreate.NmInstalasi,
		KdUnitLayanan:    orderFarmasiCreate.KdUnitLayanan,
		NmUnitLayanan:    orderFarmasiCreate.NmUnitLayanan,
		TipePetugasMedis: orderFarmasiCreate.TipePetugasMedis,
		KdPetugasMedis:   orderFarmasiCreate.KdPetugasMedis,
		NmPetugasMedis:   orderFarmasiCreate.NmPetugasMedis,
		TanggalResep:     orderFarmasiCreate.TanggalResep,
		IDNonRacikan:     orderFarmasiCreate.IDNonRacikan,
		IDRacikan:        orderFarmasiCreate.IDRacikan,
		IDNonList:        orderFarmasiCreate.IDNonList,
	}

	// Simpan data ke service
	result, err := c.service.Create(orderFarmasi)
	if err != nil {
		return OrderFarmasi{}, err
	}

	return result, nil
}

func (c *orderFarmasiController) Update(ctx *gin.Context) (OrderFarmasi, error) {
	var orderFarmasi OrderFarmasi
	var orderFarmasiEdit OrderFarmasiEdit

	// Validasi input JSON
	if err := ctx.ShouldBindJSON(&orderFarmasiEdit); err != nil {
		return OrderFarmasi{}, errors.New("format data tidak valid, silakan periksa kembali input yang diberikan")
	}

	existingData := c.service.GetById(orderFarmasiEdit.NomorResep)
	if existingData.NomorResep != "" {
		return OrderFarmasi{}, errors.New("data tidak ditemukan, silakan periksa kembali input yang diberikan")
	}

	// Perbarui data dengan field dari payload
	orderFarmasi = existingData
	orderFarmasi.NomorResep = orderFarmasiEdit.NomorResep
	orderFarmasi.NoRegistrasi = orderFarmasiEdit.NoRegistrasi
	orderFarmasi.NoRm = orderFarmasiEdit.NoRm
	orderFarmasi.KdInstalasi = orderFarmasiEdit.KdInstalasi
	orderFarmasi.NmInstalasi = orderFarmasiEdit.NmInstalasi
	orderFarmasi.KdUnitLayanan = orderFarmasiEdit.KdUnitLayanan
	orderFarmasi.NmUnitLayanan = orderFarmasiEdit.NmUnitLayanan
	orderFarmasi.TipePetugasMedis = orderFarmasiEdit.TipePetugasMedis
	orderFarmasi.KdPetugasMedis = orderFarmasiEdit.KdPetugasMedis
	orderFarmasi.NmPetugasMedis = orderFarmasiEdit.NmPetugasMedis
	orderFarmasi.TanggalResep = orderFarmasiEdit.TanggalResep
	orderFarmasi.IDNonRacikan = orderFarmasiEdit.IDNonRacikan
	orderFarmasi.IDRacikan = orderFarmasiEdit.IDRacikan
	orderFarmasi.IDNonList = orderFarmasiEdit.IDNonList

	// Simpan data yang diperbarui
	result, err := c.service.Update(orderFarmasi)
	if err != nil {
		return OrderFarmasi{}, err
	}

	return result, nil
}

func (c *orderFarmasiController) Delete(ctx *gin.Context) error {
	kdStr := ctx.Param("nomor_resep")
	if kdStr == "" {
		return errors.New("Parameter id tidak valid, silakan periksa kembali input yang diberikan")
	}

	order := c.service.GetById(kdStr)
	if order.NomorResep != "" {
		return errors.New("Data unit layanan tidak ditemukan, silakan periksa kembali input yang diberikan")
	}

	err := c.service.Delete(order)
	if err != nil {
		return err
	}
	return nil
}

func (c *orderFarmasiController) SendToErm(ctx *gin.Context) (OrderFarmasi, error) {
	nomorResep := ctx.Param("nomor_resep")

	log.Printf("Attempting to send farmasi with nomor: %s", nomorResep)

	if nomorResep == "" {
		return OrderFarmasi{}, errors.New("nomor_resep tidak boleh kosong")
	}

	result, err := c.service.SendToErm(nomorResep)
	if err != nil {
		log.Printf("Error sending farmasi: %v", err)
		return OrderFarmasi{}, err
	}

	log.Printf("Successfully sent farmasi with nomor: %s", nomorResep)
	return *result, nil
}