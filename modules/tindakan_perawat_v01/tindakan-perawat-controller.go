package tindakan_perawat_v01

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanPerawatController interface {
	GetList(ctx *gin.Context) ListResponse
	GetByID(ctx *gin.Context) (TindakanPerawat, error)
	Create(ctx *gin.Context) (TindakanPerawat, error)
	Update(ctx *gin.Context) (TindakanPerawat, error)
	Delete(ctx *gin.Context) error
	GetByNoRegistrasi(ctx *gin.Context) (ListResponse, error)
}

type tindakanPerawatController struct {
	service TindakanPerawatService
}

func NewTindakanPerawatController(db *gorm.DB, nc *nats.Conn) TindakanPerawatController {
	return &tindakanPerawatController{
		service: NewTindakanPerawatService(db, nc),
	}
}

type ListResponse struct {
	TotalRows int64             `json:"total_row"`
	Data      []TindakanPerawat `json:"data"`
}

func (c *tindakanPerawatController) GetList(ctx *gin.Context) ListResponse {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	sort := ctx.DefaultQuery("sort", "")
	order := ctx.DefaultQuery("order", "")
	search := ctx.DefaultQuery("search", "")
	noRegistrasi := ctx.DefaultQuery("no_registrasi", "")
	noRm := ctx.DefaultQuery("no_rm", "")
	tanggalPeriksa := ctx.DefaultQuery("tanggal_periksa", "")
	jamPeriksa := ctx.DefaultQuery("jam_periksa", "")
	status := ctx.DefaultQuery("status", "")
	data, totalData := c.service.GetList(limit, offset, page, sort, order, search, noRegistrasi, noRm, tanggalPeriksa, jamPeriksa, status)

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}
}

func (c *tindakanPerawatController) GetByID(ctx *gin.Context) (TindakanPerawat, error) {
	id := ctx.Param("id")
	if id == "" {
		return TindakanPerawat{}, errors.New("Parameter id tidak valid")
	}

	result, err := c.service.GetByID(id)
	if err != nil {
		return TindakanPerawat{}, err
	}

	return result, nil
}

func (c *tindakanPerawatController) Create(ctx *gin.Context) (TindakanPerawat, error) {
	var tindakanPerawat TindakanPerawat
	var tindakanPerawatCreate TindakanPerawatCreate

	if err := ctx.ShouldBindJSON(&tindakanPerawatCreate); err != nil {
		return TindakanPerawat{}, errors.New("Format data tidak valid")
	}

	tindakanPerawat.TanggalPeriksa = tindakanPerawatCreate.TanggalPeriksa
	tindakanPerawat.JamPeriksa = tindakanPerawatCreate.JamPeriksa
	tindakanPerawat.TipePendaftaran = tindakanPerawatCreate.TipePendaftaran
	tindakanPerawat.NoRegistrasi = tindakanPerawatCreate.NoRegistrasi
	tindakanPerawat.NoRm = tindakanPerawatCreate.NoRm
	tindakanPerawat.NamaPasien = tindakanPerawatCreate.NamaPasien
	tindakanPerawat.KDPetugasMedis = tindakanPerawatCreate.KDPetugasMedis
	tindakanPerawat.NamaPetugasMedis = tindakanPerawatCreate.NamaPetugasMedis
	tindakanPerawat.TensiDarah = tindakanPerawatCreate.TensiDarah
	tindakanPerawat.SuhuTubuh = tindakanPerawatCreate.SuhuTubuh
	tindakanPerawat.FrekuensiPernapasan = tindakanPerawatCreate.FrekuensiPernapasan
	tindakanPerawat.DenyutJantung = tindakanPerawatCreate.DenyutJantung
	tindakanPerawat.Saturasi = tindakanPerawatCreate.Saturasi
	tindakanPerawat.Status = "draft"

	result, err := c.service.Create(tindakanPerawat)
	if err != nil {
		return TindakanPerawat{}, err
	}

	return result, nil
}

func (c *tindakanPerawatController) Update(ctx *gin.Context) (TindakanPerawat, error) {
	id := ctx.Param("id")
	if id == "" {
		return TindakanPerawat{}, errors.New("ID tidak boleh kosong, silakan periksa input yang diberikan")
	}

	var tindakanPerawatEdit TindakanPerawatEdit
	if err := ctx.ShouldBindJSON(&tindakanPerawatEdit); err != nil {
		return TindakanPerawat{}, errors.New("Format data tidak valid")
	}

	var tindakanPerawat TindakanPerawat
	tindakanPerawat.ID = id
	tindakanPerawat.TanggalPeriksa = tindakanPerawatEdit.TanggalPeriksa
	tindakanPerawat.JamPeriksa = tindakanPerawatEdit.JamPeriksa
	tindakanPerawat.TipePendaftaran = tindakanPerawatEdit.TipePendaftaran
	tindakanPerawat.NoRegistrasi = tindakanPerawatEdit.NoRegistrasi
	tindakanPerawat.NoRm = tindakanPerawatEdit.NoRm
	tindakanPerawat.NamaPasien = tindakanPerawatEdit.NamaPasien
	tindakanPerawat.KDPetugasMedis = tindakanPerawatEdit.KDPetugasMedis
	tindakanPerawat.NamaPetugasMedis = tindakanPerawatEdit.NamaPetugasMedis
	tindakanPerawat.TensiDarah = tindakanPerawatEdit.TensiDarah
	tindakanPerawat.SuhuTubuh = tindakanPerawatEdit.SuhuTubuh
	tindakanPerawat.FrekuensiPernapasan = tindakanPerawatEdit.FrekuensiPernapasan
	tindakanPerawat.DenyutJantung = tindakanPerawatEdit.DenyutJantung
	tindakanPerawat.Saturasi = tindakanPerawatEdit.Saturasi
	tindakanPerawat.Status = tindakanPerawatEdit.Status

	result, err := c.service.Update(tindakanPerawat)
	if err != nil {
		return TindakanPerawat{}, err
	}

	return result, nil
}

func (c *tindakanPerawatController) Delete(ctx *gin.Context) error {
	id := ctx.Param("id")
	if id == "" {
		return errors.New("Parameter id tidak valid, silakan periksa kembali input yang diberikan")
	}

	tindakanPerawat, err := c.service.GetByID(id)
	if err != nil {
		return errors.New("Data tindakan perawat tidak ditemukan, silakan periksa kembali input yang diberikan")
	}

	err = c.service.Delete(tindakanPerawat)
	if err != nil {
		return err
	}

	return nil
}

func (c *tindakanPerawatController) GetByNoRegistrasi(ctx *gin.Context) (ListResponse, error) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		return ListResponse{}, errors.New("Parameter no_registrasi tidak valid")
	}

	data, totalData, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}, nil
}
