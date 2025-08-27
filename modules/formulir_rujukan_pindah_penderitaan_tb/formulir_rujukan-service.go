package formulir_rujukan_pindah_penderitaan_tb

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FormulirRujukanPindahPenderitaanTBService interface {
	Create(data *FormulirRujukanPindahPenderitaanTBCreate) (*FormulirRujukanPindahPenderitaanTB, error)
	Update(id string, data *FormulirRujukanPindahPenderitaanTBUpdate) (*FormulirRujukanPindahPenderitaanTB, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]FormulirRujukanPindahPenderitaanTB, int64, error)
	GetByID(id string) (*FormulirRujukanPindahPenderitaanTB, error)
	GetByNoRM(noRm string) (*FormulirRujukanPindahPenderitaanTB, error)
	GetByNoRegistrasi(noRegistrasi string) (*FormulirRujukanPindahPenderitaanTB, error)
}

type formulirRujukanPindahPenderitaanTBService struct {
	db *gorm.DB
}

func NewFormulirRujukanPindahPenderitaanTBService(db *gorm.DB) FormulirRujukanPindahPenderitaanTBService {
	return &formulirRujukanPindahPenderitaanTBService{
		db: db,
	}
}

func (s *formulirRujukanPindahPenderitaanTBService) Create(input *FormulirRujukanPindahPenderitaanTBCreate) (*FormulirRujukanPindahPenderitaanTB, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}
	if input.InstansiPengirim == "" {
		return nil, fmt.Errorf("instansi pengirim tidak boleh kosong")
	}
	if input.InstansiDituju == "" {
		return nil, fmt.Errorf("instansi dituju tidak boleh kosong")
	}
	if input.JenisPengobatan == "" {
		return nil, fmt.Errorf("jenis pengobatan tidak boleh kosong")
	}
	if input.KdPetugasMedis == 0 {
		return nil, fmt.Errorf("kd petugas medis tidak boleh kosong")
	}
	if input.NamaPetugasMedis == "" {
		return nil, fmt.Errorf("nama petugas medis tidak boleh kosong")
	}

	formulir := &FormulirRujukanPindahPenderitaanTB{
		ID:                            now.Format("20060102150405"),
		NamaPasien:                    input.NamaPasien,
		NoRM:                          input.NoRM,
		TanggalLahir:                  input.TanggalLahir,
		Umur:                          input.Umur,
		JenisKelamin:                  input.JenisKelamin,
		NoRegistrasi:                  input.NoRegistrasi,
		InstansiPengirim:              input.InstansiPengirim,
		InstansiDituju:                input.InstansiDituju,
		NoRegTBKabupaten:              input.NoRegTBKabupaten,
		TanggalMulaiBerobat:           input.TanggalMulaiBerobat,
		JenisPengobatan:               input.JenisPengobatan,
		TipePenderita:                 input.TipePenderita,
		TahapIntensif:                 input.TahapIntensif,
		TahapLanjutan:                 input.TahapLanjutan,
		PemeriksaanUlangDahakTerakhir: input.PemeriksaanUlangDahakTerakhir,
		Hasil:                         input.Hasil,
		Tanggal:                       input.Tanggal,
		TanggalPenderitaMelapor:       input.TanggalPenderitaMelapor,
		TempatBerobatBaru:             input.TempatBerobatBaru,
		TanggalBerobatBaru:            input.TanggalBerobatBaru,
		KdPetugasMedis:                input.KdPetugasMedis,
		NamaPetugasMedis:              input.NamaPetugasMedis,
		CreatedAt:                     now,
	}

	if err := s.db.Create(formulir).Error; err != nil {
		return nil, err
	}

	return formulir, nil
}

func (s *formulirRujukanPindahPenderitaanTBService) Update(id string, input *FormulirRujukanPindahPenderitaanTBUpdate) (*FormulirRujukanPindahPenderitaanTB, error) {
	var formulir FormulirRujukanPindahPenderitaanTB

	if err := s.db.First(&formulir, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	formulir.NamaPasien = input.NamaPasien
	formulir.NoRM = input.NoRM
	formulir.TanggalLahir = input.TanggalLahir
	formulir.Umur = input.Umur
	formulir.JenisKelamin = input.JenisKelamin
	formulir.NoRegistrasi = input.NoRegistrasi
	formulir.InstansiPengirim = input.InstansiPengirim
	formulir.InstansiDituju = input.InstansiDituju
	formulir.NoRegTBKabupaten = input.NoRegTBKabupaten
	formulir.TanggalMulaiBerobat = input.TanggalMulaiBerobat
	formulir.JenisPengobatan = input.JenisPengobatan
	formulir.TipePenderita = input.TipePenderita
	formulir.TahapIntensif = input.TahapIntensif
	formulir.TahapLanjutan = input.TahapLanjutan
	formulir.PemeriksaanUlangDahakTerakhir = input.PemeriksaanUlangDahakTerakhir
	formulir.Hasil = input.Hasil
	formulir.Tanggal = input.Tanggal
	formulir.TanggalPenderitaMelapor = input.TanggalPenderitaMelapor
	formulir.TempatBerobatBaru = input.TempatBerobatBaru
	formulir.TanggalBerobatBaru = input.TanggalBerobatBaru
	formulir.KdPetugasMedis = input.KdPetugasMedis
	formulir.NamaPetugasMedis = input.NamaPetugasMedis
	formulir.UpdatedAt = time.Now()

	if err := s.db.Save(&formulir).Error; err != nil {
		return nil, err
	}

	return &formulir, nil
}

func (s *formulirRujukanPindahPenderitaanTBService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData FormulirRujukanPindahPenderitaanTB
	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	if err := tx.Where("id = ?", id).Delete(&FormulirRujukanPindahPenderitaanTB{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData FormulirRujukanPindahPenderitaanTB
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *formulirRujukanPindahPenderitaanTBService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]FormulirRujukanPindahPenderitaanTB, int64, error) {
	var formulir []FormulirRujukanPindahPenderitaanTB
	var total int64

	query := s.db.Model(&FormulirRujukanPindahPenderitaanTB{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(hasil) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&formulir).Error; err != nil {
		return nil, 0, err
	}

	return formulir, total, nil
}

func (s *formulirRujukanPindahPenderitaanTBService) GetByID(id string) (*FormulirRujukanPindahPenderitaanTB, error) {
	var formulir FormulirRujukanPindahPenderitaanTB
	if err := s.db.Where("id = ?", id).First(&formulir).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &formulir, nil
}

func (s *formulirRujukanPindahPenderitaanTBService) GetByNoRM(noRm string) (*FormulirRujukanPindahPenderitaanTB, error) {
	var formulir FormulirRujukanPindahPenderitaanTB
	if err := s.db.Where("no_rm = ?", noRm).First(&formulir).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &formulir, nil
}

func (s *formulirRujukanPindahPenderitaanTBService) GetByNoRegistrasi(noRegistrasi string) (*FormulirRujukanPindahPenderitaanTB, error) {
	var formulir FormulirRujukanPindahPenderitaanTB
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&formulir).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &formulir, nil
}
