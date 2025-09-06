package asesmenlanjutanrawatjalanperawat

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenLanjutanRawatJalanPerawatService interface {
	Create(data *AsesmenLanjutanRawatJalanPerawatCreate) (*AsesmenLanjutanRawatJalanPerawat, error)
	Update(id string, data *AsesmenLanjutanRawatJalanPerawatUpdate) (*AsesmenLanjutanRawatJalanPerawat, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRawatJalanPerawat, int64, error)
	GetByID(id string) (*AsesmenLanjutanRawatJalanPerawat, error)
	GetByNoRM(noRm string) (*AsesmenLanjutanRawatJalanPerawat, error)
	GetByIDAsesmenLanjutanDokter(idAsesmenLanjutanDokter string) (*AsesmenLanjutanRawatJalanPerawat, error)
	GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRawatJalanPerawat, error)
}

type asesmenLanjutanRawatJalanPerawatService struct {
	db *gorm.DB
}

func NewAsesmenLanjutanRawatJalanPerawatService(db *gorm.DB) AsesmenLanjutanRawatJalanPerawatService {
	return &asesmenLanjutanRawatJalanPerawatService{
		db: db,
	}
}

func (s *asesmenLanjutanRawatJalanPerawatService) Create(input *AsesmenLanjutanRawatJalanPerawatCreate) (*AsesmenLanjutanRawatJalanPerawat, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.IDAsesmenLanjutanDokter == "" {
		return nil, fmt.Errorf("id asesmen lanjutan dokter tidak boleh kosong")
	}

	asesmen := &AsesmenLanjutanRawatJalanPerawat{
		ID:                      now.Format("20060102150405"),
		IDAsesmenLanjutanDokter: input.IDAsesmenLanjutanDokter,
		NoRegistrasi:            input.NoRegistrasi,
		NoRM:                    input.NoRM,
		Tanggal:                 input.Tanggal,
		Jam:                     input.Jam,
		PemeriksaanFisik:        input.PemeriksaanFisik,
		Keterangan:              input.Keterangan,
		CreatedAt:               now,
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) Update(id string, input *AsesmenLanjutanRawatJalanPerawatUpdate) (*AsesmenLanjutanRawatJalanPerawat, error) {
	var asesmen AsesmenLanjutanRawatJalanPerawat

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Update semua field dari input
	asesmen.IDAsesmenLanjutanDokter = input.IDAsesmenLanjutanDokter
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.NoRM = input.NoRM
	asesmen.Tanggal = input.Tanggal
	asesmen.Jam = input.Jam
	asesmen.PemeriksaanFisik = input.PemeriksaanFisik
	asesmen.Keterangan = input.Keterangan
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, err
	}

	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) Delete(id string) error {
	// Validasi ID tidak boleh kosong
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	// Cek apakah data exists sebelum dihapus
	var existingData AsesmenLanjutanRawatJalanPerawat
	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	// Lakukan penghapusan dengan transaction untuk memastikan konsistensi
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	// Hapus data
	if err := tx.Where("id = ?", id).Delete(&AsesmenLanjutanRawatJalanPerawat{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	// Verifikasi data benar-benar terhapus
	var checkData AsesmenLanjutanRawatJalanPerawat
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRawatJalanPerawat, int64, error) {
	var asesmen []AsesmenLanjutanRawatJalanPerawat
	var total int64

	// Validasi dan set default limit seperti di cppt
	if limit <= 0 {
		limit = 10
	}

	// Hitung offset berdasarkan page seperti di cppt
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&AsesmenLanjutanRawatJalanPerawat{})

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(pemeriksaan_fisik) LIKE ? OR LOWER(keterangan) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Hitung total terlebih dahulu
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Ambil data dengan pagination
	if err := query.Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&asesmen).Error; err != nil {
		return nil, 0, err
	}

	return asesmen, total, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) GetByID(id string) (*AsesmenLanjutanRawatJalanPerawat, error) {
	var asesmen AsesmenLanjutanRawatJalanPerawat
	if err := s.db.Where("id = ?", id).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) GetByNoRM(noRm string) (*AsesmenLanjutanRawatJalanPerawat, error) {
	var asesmen AsesmenLanjutanRawatJalanPerawat
	if err := s.db.Where("no_rm = ?", noRm).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRawatJalanPerawat, error) {
	var asesmen AsesmenLanjutanRawatJalanPerawat
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanPerawatService) GetByIDAsesmenLanjutanDokter(idAsesmenLanjutanDokter string) (*AsesmenLanjutanRawatJalanPerawat, error) {
	var asesmen AsesmenLanjutanRawatJalanPerawat
	if err := s.db.Where("id_asesmen_lanjutan_dokter = ?", idAsesmenLanjutanDokter).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan id asesmen lanjutan dokter %s tidak ditemukan", idAsesmenLanjutanDokter)
	}
	return &asesmen, nil
}
