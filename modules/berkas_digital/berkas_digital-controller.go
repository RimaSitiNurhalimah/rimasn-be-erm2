package berkasdigital

import (
	"be-erm/helper"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type BerkasDigitalController interface {
	Create(ctx *gin.Context) (BerkasDigital, error)
	Update(ctx *gin.Context) (BerkasDigital, error)
	GetList(ctx *gin.Context) (ListResponse, error)
	Delete(ctx *gin.Context) error
	GetByNoRM(ctx *gin.Context) (ListResponse, error)
	GetByNoRegistrasi(ctx *gin.Context) (ListResponse, error)
}

type berkasDigitalController struct {
	service BerkasDigitalService
}

func NewBerkasDigitalController(db *gorm.DB) BerkasDigitalController {
	return &berkasDigitalController{
		service: NewBerkasDigitalService(db),
	}
}

type ListResponse struct {
	TotalRows int64           `json:"total_row"`
	Data      []BerkasDigital `json:"data"`
}

func (c *berkasDigitalController) Create(ctx *gin.Context) (BerkasDigital, error) {
	var berkas BerkasDigital
	var createBerkas BerkasDigitalCreate

	if err := ctx.Request.ParseMultipartForm(500 << 20); err != nil {
		return BerkasDigital{}, errors.New("permintaan tidak dapat diproses saat parsing form data")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return BerkasDigital{}, errors.New("data JSON tidak tersedia dalam form-data")
	}

	if err := json.Unmarshal([]byte(jsonData), &createBerkas); err != nil {
		return BerkasDigital{}, err
	}

	file, err := ctx.FormFile("file")
	if err == nil {
		filename, err := helper.UploadToMinio(file, helper.BERKAS_DIGITAL)
		if err != nil {
			return BerkasDigital{}, errors.New("gagal mengupload file" + err.Error())
		}
		berkas.File = filename
	}

	berkas.Judul = createBerkas.Judul
	berkas.Keterangan = createBerkas.Keterangan
	berkas.NoRm = createBerkas.NoRm
	berkas.KdPetugasMedis = createBerkas.KdPetugasMedis
	berkas.NamaPetugasMedis = createBerkas.NamaPetugasMedis
	berkas.TipePetugasMedis = createBerkas.TipePetugasMedis
	berkas.NoRegistrasi = createBerkas.NoRegistrasi
	berkas.KdUnitLayanan = createBerkas.KdUnitLayanan
	berkas.NamaUnitLayanan = createBerkas.NamaUnitLayanan
	berkas.KdInstalasi = createBerkas.KdInstalasi
	berkas.NamaInstalasi = createBerkas.NamaInstalasi

	result, err := c.service.Create(berkas)
	if err != nil {
		return BerkasDigital{}, err
	}

	return result, nil
}

func (c *berkasDigitalController) GetList(ctx *gin.Context) (ListResponse, error) {
	limit, _ := strconv.ParseInt(ctx.DefaultQuery("limit", "10"), 10, 64)
	offset, _ := strconv.ParseInt(ctx.DefaultQuery("offset", "0"), 10, 64)
	page, _ := strconv.ParseInt(ctx.DefaultQuery("page", "1"), 10, 64)
	search := ctx.Query("search")

	data, totalData, err := c.service.GetList(limit, offset, page, search)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{
		TotalRows: totalData,
		Data:      data,
	}, nil
}

func (c *berkasDigitalController) Delete(ctx *gin.Context) error {
	id := ctx.Param("id")
	if id == "" {
		return errors.New("ID tidak boleh kosong")
	}

	err := c.service.Delete(id)
	if err != nil {
		return err
	}

	return nil
}

func (c *berkasDigitalController) Update(ctx *gin.Context) (BerkasDigital, error) {
	var berkas BerkasDigital
	var updateBerkas BerkasDigitalUpdate

	if err := ctx.Request.ParseMultipartForm(500 << 20); err != nil {
		return BerkasDigital{}, errors.New("permintaan tidak dapat diproses saat parsing form data")
	}

	jsonData := ctx.Request.FormValue("data")
	if jsonData == "" {
		return BerkasDigital{}, errors.New("data JSON tidak tersedia dalam form-data")
	}

	if err := json.Unmarshal([]byte(jsonData), &updateBerkas); err != nil {
		return BerkasDigital{}, err
	}

	berkas.ID = updateBerkas.ID

	file, err := ctx.FormFile("file")
	if err == nil {
		filename, err := helper.UploadToMinio(file, helper.BERKAS_DIGITAL)
		if err != nil {
			return BerkasDigital{}, errors.New("gagal mengupload file" + err.Error())
		}
		berkas.File = filename
	}

	berkas.Judul = updateBerkas.Judul
	berkas.Keterangan = updateBerkas.Keterangan
	berkas.KdPetugasMedis = updateBerkas.KdPetugasMedis
	berkas.NamaPetugasMedis = updateBerkas.NamaPetugasMedis
	berkas.TipePetugasMedis = updateBerkas.TipePetugasMedis
	berkas.NoRegistrasi = updateBerkas.NoRegistrasi
	berkas.KdUnitLayanan = updateBerkas.KdUnitLayanan
	berkas.NamaUnitLayanan = updateBerkas.NamaUnitLayanan
	berkas.KdInstalasi = updateBerkas.KdInstalasi
	berkas.NamaInstalasi = updateBerkas.NamaInstalasi

	result, err := c.service.Update(berkas)
	if err != nil {
		return BerkasDigital{}, err
	}

	return result, nil
}

func (c *berkasDigitalController) GetByNoRM(ctx *gin.Context) (ListResponse, error) {
	noRM := ctx.Param("no_rm")
	if noRM == "" {
		return ListResponse{}, errors.New("No RM tidak boleh kosong")
	}

	data, err := c.service.GetByNoRM(noRM)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{
		TotalRows: int64(len(data)),
		Data:      data,
	}, nil
}

func (c *berkasDigitalController) GetByNoRegistrasi(ctx *gin.Context) (ListResponse, error) {
	noRegistrasi := ctx.Param("no_registrasi")
	if noRegistrasi == "" {
		return ListResponse{}, errors.New("No Registrasi tidak boleh kosong")
	}

	data, err := c.service.GetByNoRegistrasi(noRegistrasi)
	if err != nil {
		return ListResponse{}, err
	}

	return ListResponse{
		TotalRows: int64(len(data)),
		Data:      data,
	}, nil
}
