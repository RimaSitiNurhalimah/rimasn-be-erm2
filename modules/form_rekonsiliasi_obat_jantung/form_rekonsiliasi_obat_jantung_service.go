package FormRekonsiliasiObatJantung

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type FormRekonsiliasiObatJantungService interface {
	CreateForm(input *FormRekonsiliasiObatJantungCreate) (*FormRekonsiliasiObatJantung, error)
	UpdateForm(input *FormRekonsiliasiObatJantungUpdate) (*FormRekonsiliasiObatJantung, error)
	DeleteForm(id string) error
	GetFormByID(id string) (*FormRekonsiliasiObatJantung, error)
	GetListForm(noRm string, limit, offset, page int, search string, noRegistrasi, nama, tanggal string) ([]FormRekonsiliasiObatJantung, int64, error)

	CreateObatTransfer(input *RekonsiliasiObatTransferCreate) (*RekonsiliasiObatTransfer, error)
	UpdateObatTransfer(input *RekonsiliasiObatTransferUpdate) (*RekonsiliasiObatTransfer, error)
	DeleteObatTransfer(id string) error
	GetFormWithObatTransfer(noRm string, limit, offset, page int, search string, idForm string, noRegistrasi string) ([]PayloadFormRekonsiliasiObatJantung, int64, error)
}

type formRekonsiliasiObatJantungService struct {
	db *gorm.DB
}

func NewFormRekonsiliasiObatJantungService(db *gorm.DB) FormRekonsiliasiObatJantungService {
	return &formRekonsiliasiObatJantungService{db: db}
}



func (s *formRekonsiliasiObatJantungService) CreateForm(input *FormRekonsiliasiObatJantungCreate) (*FormRekonsiliasiObatJantung, error) {
		if input.NoRm == "" {
		return nil, fmt.Errorf("no_rm tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	now := time.Now()
	form := FormRekonsiliasiObatJantung{
		
		ID:               now.Format("20060102150405"),
		Nama:             input.Nama,
		NoRm:             input.NoRm,
		TglLahir:         input.TglLahir,
		KdJenisKelamin:   input.KdJenisKelamin,
		JenisKelamin:     input.JenisKelamin,
		NamaPetugasMedis: input.NamaPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		NoRegistrasi:     input.NoRegistrasi,
		KdPetugasMedis:   input.KdPetugasMedis,
		DaftarMasalah:    input.DaftarMasalah,
		AlergiObat:       input.AlergiObat,
	}

	if err := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Create(&form).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data form rekonsiliasi: %w", err)
	}
	return &form, nil
}

func (s *formRekonsiliasiObatJantungService) UpdateForm(input *FormRekonsiliasiObatJantungUpdate) (*FormRekonsiliasiObatJantung, error) {
	var form FormRekonsiliasiObatJantung
	if err := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Where("id = ?", input.ID).First(&form).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %w", err)
	}

	form.Nama = input.Nama
	form.NoRm = input.NoRm
	form.TglLahir = input.TglLahir
	form.KdJenisKelamin = input.KdJenisKelamin
	form.JenisKelamin = input.JenisKelamin
	form.NamaPetugasMedis = input.NamaPetugasMedis
	form.TipePetugasMedis = input.TipePetugasMedis
	form.NoRegistrasi = input.NoRegistrasi
	form.KdPetugasMedis = input.KdPetugasMedis
	form.DaftarMasalah = input.DaftarMasalah
	form.AlergiObat = input.AlergiObat

	if err := s.db.Save(&form).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data form: %w", err)
	}

	return &form, nil
}

func (s *formRekonsiliasiObatJantungService) DeleteForm(id string) error {
	var form FormRekonsiliasiObatJantung
	if err := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Where("id = ?", id).First(&form).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %w", err)
	}

	if err := s.db.Table("erm.rekonsiliasi_obat_transfer").Where("id_form_rekonsiliasi_obat_jantung = ?", id).Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data detail: %w", err)
	}

	if err := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Where("id = ?", id).Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data form: %w", err)
	}

	return nil
}

func (s *formRekonsiliasiObatJantungService) GetFormByID(id string) (*FormRekonsiliasiObatJantung, error) {
	var form FormRekonsiliasiObatJantung
	if err := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Where("id = ?", id).First(&form).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal menemukan data: %w", err)
	}
	return &form, nil
}

// GetListForm: Menambahkan parameter noRegistrasi
func (s *formRekonsiliasiObatJantungService) GetListForm(noRm string, limit, offset, page int, search string, noRegistrasi, nama, tanggal string) ([]FormRekonsiliasiObatJantung, int64, error) {
	var forms []FormRekonsiliasiObatJantung
	var totalRows int64

	query := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Model(&FormRekonsiliasiObatJantung{})

	if nama != "" {
		query = query.Where("nama = ?", nama)
	}

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("LOWER(id) LIKE LOWER(?) OR LOWER(nama) LIKE LOWER(?) OR LOWER(no_rm)  OR LOWER(no_registrasi)  OR LOWER(tanggal) LIKE LOWER(?)", searchPattern, searchPattern, searchPattern)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&forms).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar data: %w", err)
	}

	return forms, totalRows, nil
}

func (s *formRekonsiliasiObatJantungService) CreateObatTransfer(input *RekonsiliasiObatTransferCreate) (*RekonsiliasiObatTransfer, error) {
	now := time.Now()
	obatTransfer := RekonsiliasiObatTransfer{
		ID:                            now.Format("20060102150405"),
		IdFormRekonsiliasiObatJantung: input.IdFormRekonsiliasiObatJantung,
		DariRuang:                     input.DariRuang,
		KeRuang:                       input.KeRuang,
		Tanggal:                       input.Tanggal,
		NamaObat:                      input.NamaObat,
		Dosis:                         input.Dosis,
		Frekuensi:                     input.Frekuensi,
		CaraMemberi:                   input.CaraMemberi,
		WaktuPemberian:                input.WaktuPemberian,
		TindakLanjut:                  input.TindakLanjut,
		PerubahanAturanPakai:          input.PerubahanAturanPakai,
		NamaFarmasi:                   input.NamaFarmasi,
		TanggalPukulTtd:               input.TanggalPukulTtd,
	}

	if err := s.db.Table("erm.rekonsiliasi_obat_transfer").Create(&obatTransfer).Error; err != nil {
		return nil, fmt.Errorf("gagal membuat data obat transfer: %w", err)
	}

	return &obatTransfer, nil
}

func (s *formRekonsiliasiObatJantungService) UpdateObatTransfer(input *RekonsiliasiObatTransferUpdate) (*RekonsiliasiObatTransfer, error) {
	var obatTransfer RekonsiliasiObatTransfer
	if err := s.db.Table("erm.rekonsiliasi_obat_transfer").Where("id = ?", input.ID).First(&obatTransfer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %w", err)
	}

	obatTransfer.IdFormRekonsiliasiObatJantung = input.IdFormRekonsiliasiObatJantung
	obatTransfer.DariRuang = input.DariRuang
	obatTransfer.KeRuang = input.KeRuang
	obatTransfer.Tanggal = input.Tanggal
	obatTransfer.NamaObat = input.NamaObat
	obatTransfer.Dosis = input.Dosis
	obatTransfer.Frekuensi = input.Frekuensi
	obatTransfer.CaraMemberi = input.CaraMemberi
	obatTransfer.WaktuPemberian = input.WaktuPemberian
	obatTransfer.TindakLanjut = input.TindakLanjut
	obatTransfer.PerubahanAturanPakai = input.PerubahanAturanPakai
	obatTransfer.NamaFarmasi = input.NamaFarmasi
	obatTransfer.TanggalPukulTtd = input.TanggalPukulTtd

	if err := s.db.Save(&obatTransfer).Error; err != nil {
		return nil, fmt.Errorf("gagal memperbarui data obat transfer: %w", err)
	}

	return &obatTransfer, nil
}

func (s *formRekonsiliasiObatJantungService) DeleteObatTransfer(id string) error {
	var obatTransfer RekonsiliasiObatTransfer
	if err := s.db.Table("erm.rekonsiliasi_obat_transfer").Where("id = ?", id).First(&obatTransfer).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal menemukan data: %w", err)
	}

	if err := s.db.Table("erm.rekonsiliasi_obat_transfer").Where("id = ?", id).Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	return nil
}

// GetFormWithObatTransfer: Menambahkan parameter noRegistrasi
func (s *formRekonsiliasiObatJantungService) GetFormWithObatTransfer(noRm string, limit, offset, page int, search string, idForm string, noRegistrasi string) ([]PayloadFormRekonsiliasiObatJantung, int64, error) {
	var forms []FormRekonsiliasiObatJantung
	var totalRows int64
	var result []PayloadFormRekonsiliasiObatJantung

	query := s.db.Table("erm.form_rekonsiliasi_obat_jantung").Model(&FormRekonsiliasiObatJantung{})

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if idForm != "" {
		query = query.Where("id = ?", idForm)
	}
	
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("LOWER(id) LIKE LOWER(?) OR LOWER(nama) LIKE LOWER(?) OR LOWER(no_rm) LIKE LOWER(?)", searchPattern, searchPattern, searchPattern)
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&forms).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil daftar data: %w", err)
	}

	for _, form := range forms {
		var obatList []RekonsiliasiObatTransfer
		if err := s.db.Table("erm.rekonsiliasi_obat_transfer").
			Where("id_form_rekonsiliasi_obat_jantung = ?", form.ID).
			Find(&obatList).Error; err != nil {
			return nil, 0, fmt.Errorf("gagal mengambil daftar obat transfer: %w", err)
		}
		resp := PayloadFormRekonsiliasiObatJantung{
			FormRekonsiliasiObatJantung:  form,
			RekonsiliasiObatTransferList: obatList,
		}
		result = append(result, resp)
	}

	return result, totalRows, nil
}