package riwayat_kunjungan

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RiwayatKunjunganService interface {
	Create(data *RiwayatKunjunganCreate) (*RiwayatKunjungan, error)
	Update(id string, data *RiwayatKunjunganUpdate) (*RiwayatKunjungan, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]RiwayatKunjungan, int64, error)
	GetByNoRm(noRm string, tanggalRegistrasiSatu, tanggalRegistrasiDua, kdInstalasiSatu, tanggalPulang string, noRegistrasiSatu, noRegistrasiDua string, limit, offset, page int) ([]RiwayatKunjungan, int64, error)
	GetByNoRegistrasi(noRegistrasi string, limit, offset, page int) ([]RiwayatKunjungan, int64, error)
	GetByNoRegistrasiSatu(noRegistrasiSatu string, limit, offset, page int) ([]RiwayatKunjungan, int64, error)
	GetByNoRegistrasiDua(noRegistrasiDua string, limit, offset, page int) ([]RiwayatKunjungan, int64, error)
}

type riwayatKunjunganService struct {
	db *gorm.DB
}

func NewRiwayatKunjunganService(db *gorm.DB) RiwayatKunjunganService {
	return &riwayatKunjunganService{
		db: db,
	}
}

func (s *riwayatKunjunganService) Create(input *RiwayatKunjunganCreate) (*RiwayatKunjungan, error) {
	riwayat := &RiwayatKunjungan{
		NoRm:                    input.NoRm,
		NamaPasien:              input.NamaPasien,
		NoRegistrasiSatu:        input.NoRegistrasiSatu,
		TanggalRegistrasiSatu:   input.TanggalRegistrasiSatu,
		JamMasukSatu:            input.JamMasukSatu,
		TanggalPulangSatu:       input.TanggalPulangSatu,
		WaktuSelesaiLayananSatu: input.WaktuSelesaiLayananSatu,
		KdInstalasiSatu:         input.KdInstalasiSatu,
		InstalasiSatu:           input.InstalasiSatu,
		NoRegistrasiDua:         input.NoRegistrasiDua,
		TanggalRegistrasiDua:    input.TanggalRegistrasiDua,
		JamMasukDua:             input.JamMasukDua,
		TanggalPulangDua:        input.TanggalPulangDua,
		WaktuSelesaiLayananDua:  input.WaktuSelesaiLayananDua,
		KdInstalasiDua:          input.KdInstalasiDua,
		InstalasiDua:            input.InstalasiDua,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}

	if err := s.db.Create(riwayat).Error; err != nil {
		return nil, err
	}

	return riwayat, nil
}

func (s *riwayatKunjunganService) Update(id string, input *RiwayatKunjunganUpdate) (*RiwayatKunjungan, error) {
	var riwayat RiwayatKunjungan

	if err := s.db.First(&riwayat, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	riwayat.NamaPasien = input.NamaPasien
	riwayat.NoRegistrasiSatu = input.NoRegistrasiSatu
	riwayat.TanggalRegistrasiSatu = input.TanggalRegistrasiSatu
	riwayat.JamMasukSatu = input.JamMasukSatu
	riwayat.TanggalPulangSatu = input.TanggalPulangSatu
	riwayat.WaktuSelesaiLayananSatu = input.WaktuSelesaiLayananSatu
	riwayat.KdInstalasiSatu = input.KdInstalasiSatu
	riwayat.InstalasiSatu = input.InstalasiSatu
	riwayat.NoRegistrasiDua = input.NoRegistrasiDua
	riwayat.TanggalRegistrasiDua = input.TanggalRegistrasiDua
	riwayat.JamMasukDua = input.JamMasukDua
	riwayat.TanggalPulangDua = input.TanggalPulangDua
	riwayat.WaktuSelesaiLayananDua = input.WaktuSelesaiLayananDua
	riwayat.KdInstalasiDua = input.KdInstalasiDua
	riwayat.InstalasiDua = input.InstalasiDua
	riwayat.UpdatedAt = time.Now()

	if err := s.db.Save(&riwayat).Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan untuk ID %s: %w", id, err)
	}

	return &riwayat, nil
}

func (s *riwayatKunjunganService) Delete(id string) error {
	if err := s.db.Delete(&RiwayatKunjungan{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %w", id, err)
	}
	return nil
}

func (s *riwayatKunjunganService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]RiwayatKunjungan, int64, error) {
	var riwayatList []RiwayatKunjungan
	var totalRow int64

	query := s.db.Model(&RiwayatKunjungan{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, errors.New("no registrasi tidak boleh kosong")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi_satu <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi_satu = ?", noRegistrasi)
	}

	if search != "" {
		query = query.Where("LOWER(no_registrasi_satu) LIKE ? OR LOWER(no_rm) LIKE ?",
			"%"+strings.ToLower(search)+"%",
			"%"+strings.ToLower(search)+"%")
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("id desc").Limit(limit).Offset(offset).Find(&riwayatList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return riwayatList, totalRow, nil
}

func (s *riwayatKunjunganService) GetByNoRm(noRm string, tanggalRegistrasiSatu, tanggalRegistrasiDua, kdInstalasiSatu, tanggalPulang string, noRegistrasiSatu, noRegistrasiDua string, limit, offset, page int) ([]RiwayatKunjungan, int64, error) {
	var riwayatList []RiwayatKunjungan
	var totalRow int64

	query := s.db.Model(&RiwayatKunjungan{}).Where("no_rm = ?", noRm)

	// Filter tanggal registrasi satu
	if tanggalRegistrasiSatu != "" {
		query = query.Where("tanggal_registrasi_satu = ?", tanggalRegistrasiSatu)
	}

	// Filter tanggal registrasi dua
	if tanggalRegistrasiDua != "" {
		query = query.Where("tanggal_registrasi_dua = ?", tanggalRegistrasiDua)
	}

	// Filter kode instalasi satu
	if kdInstalasiSatu != "" {
		kdInstalasi, err := strconv.ParseInt(kdInstalasiSatu, 10, 64)
		if err != nil {
			return nil, 0, fmt.Errorf("format kode instalasi tidak valid: %w", err)
		}
		query = query.Where("kd_instalasi_satu = ?", kdInstalasi)
	}

	// Filter tanggal pulang
	if tanggalPulang != "" {
		query = query.Where("tanggal_pulang_satu = ?", tanggalPulang)
	}

	// Filter nomor registrasi satu
	if noRegistrasiSatu != "" {
		query = query.Where("no_registrasi_satu = ?", noRegistrasiSatu)
	}

	// Filter nomor registrasi dua
	if noRegistrasiDua != "" {
		query = query.Where("no_registrasi_dua = ?", noRegistrasiDua)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("TO_DATE(tanggal_registrasi_satu, 'DD-MM-YYYY') desc").Limit(limit).Offset(offset).Find(&riwayatList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return riwayatList, totalRow, nil
}

func (s *riwayatKunjunganService) GetByNoRegistrasi(noRegistrasi string, limit, offset, page int) ([]RiwayatKunjungan, int64, error) {
	var riwayatList []RiwayatKunjungan
	var totalRow int64

	query := s.db.Model(&RiwayatKunjungan{}).Where("no_registrasi_satu = ?", noRegistrasi)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&riwayatList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return riwayatList, totalRow, nil
}

func (s *riwayatKunjunganService) GetByNoRegistrasiSatu(noRegistrasiSatu string, limit, offset, page int) ([]RiwayatKunjungan, int64, error) {
	var riwayatList []RiwayatKunjungan
	var totalRow int64

	query := s.db.Model(&RiwayatKunjungan{}).Where("no_registrasi_satu = ?", noRegistrasiSatu)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&riwayatList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return riwayatList, totalRow, nil
}

func (s *riwayatKunjunganService) GetByNoRegistrasiDua(noRegistrasiDua string, limit, offset, page int) ([]RiwayatKunjungan, int64, error) {
	var riwayatList []RiwayatKunjungan
	var totalRow int64

	query := s.db.Model(&RiwayatKunjungan{}).Where("no_registrasi_dua = ?", noRegistrasiDua)

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal menghitung total data: %w", err)
	}

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	if err := query.Order("created_at desc").Limit(limit).Offset(offset).Find(&riwayatList).Error; err != nil {
		return nil, 0, fmt.Errorf("gagal mengambil data: %w", err)
	}

	return riwayatList, totalRow, nil
}
