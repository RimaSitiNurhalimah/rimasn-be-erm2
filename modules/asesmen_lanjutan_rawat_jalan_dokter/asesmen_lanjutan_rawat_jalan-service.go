package asesmenlanjutanrawatjalandokter

import (
	"fmt"
	"strings"
	"time"

	asesmenlanjutanrawatjalanperawat "be-erm/modules/asesmen_lanjutan_rawat_jalan_perawat"

	"gorm.io/gorm"
)

type AsesmenLanjutanRawatJalanDokterService interface {
	Create(data *AsesmenLanjutanRawatJalanDokterCreate) (*AsesmenLanjutanRawatJalanDokter, error)
	Update(id string, data *AsesmenLanjutanRawatJalanDokterUpdate) (*AsesmenLanjutanRawatJalanDokter, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRawatJalanDokter, int64, error)
	GetByID(id string) (*AsesmenLanjutanRawatJalanDokter, error)
	GetByNoRM(noRm string) (*AsesmenLanjutanRawatJalanDokter, error)
	GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRawatJalanDokter, error)
}

type asesmenLanjutanRawatJalanDokterService struct {
	db *gorm.DB
}

func NewAsesmenLanjutanRawatJalanDokterService(db *gorm.DB) AsesmenLanjutanRawatJalanDokterService {
	return &asesmenLanjutanRawatJalanDokterService{
		db: db,
	}
}

func (s *asesmenLanjutanRawatJalanDokterService) Create(input *AsesmenLanjutanRawatJalanDokterCreate) (*AsesmenLanjutanRawatJalanDokter, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}

	asesmen := &AsesmenLanjutanRawatJalanDokter{
		ID:                             now.Format("20060102150405"),
		NoRegistrasi:                   input.NoRegistrasi,
		NamaPasien:                     input.NamaPasien,
		NoRM:                           input.NoRM,
		TanggalLahir:                   input.TanggalLahir,
		JenisKelamin:                   input.JenisKelamin,
		KeluhanUtama:                   input.KeluhanUtama,
		GCS:                            input.GCS,
		GCSE:                           input.GCSE,
		GCSV:                           input.GCSV,
		GCSM:                           input.GCSM,
		TekananDarah:                   input.TekananDarah,
		Temperature:                    input.Temperature,
		DenyutNadi:                     input.DenyutNadi,
		Pernafasan:                     input.Pernafasan,
		SaturasiOksigen:                input.SaturasiOksigen,
		Telaah:                         input.Telaah,
		PemeriksaanFisik:               input.PemeriksaanFisik,
		Diagnosa:                       input.Diagnosa,
		HasilPemeriksaanPenunjangMedik: input.HasilPemeriksaanPenunjangMedik,
		TerapiTindakan:                 input.TerapiTindakan,
		Diet:                           input.Diet,
		RencanaTindakLanjut:            input.RencanaTindakLanjut,
		TanggalAsesmen:                 input.TanggalAsesmen,
		JamAsesmen:                     input.JamAsesmen,
		KDDokter:                       input.KDDokter,
		Dokter:                         input.Dokter,
		CreatedAt:                      now,
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenLanjutanRawatJalanDokterService) Update(id string, input *AsesmenLanjutanRawatJalanDokterUpdate) (*AsesmenLanjutanRawatJalanDokter, error) {
	var asesmen AsesmenLanjutanRawatJalanDokter

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	// Update semua field dari input
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.NamaPasien = input.NamaPasien
	asesmen.NoRM = input.NoRM
	asesmen.TanggalLahir = input.TanggalLahir
	asesmen.JenisKelamin = input.JenisKelamin
	asesmen.KeluhanUtama = input.KeluhanUtama
	asesmen.GCS = input.GCS
	asesmen.GCSE = input.GCSE
	asesmen.GCSV = input.GCSV
	asesmen.GCSM = input.GCSM
	asesmen.TekananDarah = input.TekananDarah
	asesmen.Temperature = input.Temperature
	asesmen.DenyutNadi = input.DenyutNadi
	asesmen.Pernafasan = input.Pernafasan
	asesmen.SaturasiOksigen = input.SaturasiOksigen
	asesmen.Telaah = input.Telaah
	asesmen.PemeriksaanFisik = input.PemeriksaanFisik
	asesmen.Diagnosa = input.Diagnosa
	asesmen.HasilPemeriksaanPenunjangMedik = input.HasilPemeriksaanPenunjangMedik
	asesmen.TerapiTindakan = input.TerapiTindakan
	asesmen.Diet = input.Diet
	asesmen.RencanaTindakLanjut = input.RencanaTindakLanjut
	asesmen.TanggalAsesmen = input.TanggalAsesmen
	asesmen.JamAsesmen = input.JamAsesmen
	asesmen.KDDokter = input.KDDokter
	asesmen.Dokter = input.Dokter
	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, err
	}

	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanDokterService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	// Mulai transaksi database
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Cek apakah data dokter ada
	var asesmenDokter AsesmenLanjutanRawatJalanDokter
	if err := tx.Where("id = ?", id).First(&asesmenDokter).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("data asesmen dokter tidak ditemukan: %v", err)
	}

	// Hapus data terkait di tabel perawat berdasarkan id_asesmen_lanjutan_dokter
	if err := tx.Where("id_asesmen_lanjutan_dokter = ?", id).Delete(&asesmenlanjutanrawatjalanperawat.AsesmenLanjutanRawatJalanPerawat{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data asesmen perawat terkait: %v", err)
	}

	// Hapus data dokter
	if err := tx.Where("id = ?", id).Delete(&AsesmenLanjutanRawatJalanDokter{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data asesmen dokter: %v", err)
	}

	// Commit transaksi
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaksi: %v", err)
	}

	return nil
}

func (s *asesmenLanjutanRawatJalanDokterService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRawatJalanDokter, int64, error) {
	var asesmen []AsesmenLanjutanRawatJalanDokter
	var total int64

	// Validasi dan set default limit seperti di cppt
	if limit <= 0 {
		limit = 10
	}

	// Hitung offset berdasarkan page seperti di cppt
	if page > 0 {
		offset = (page-1)*limit + offset
	}
	query := s.db.Model(&AsesmenLanjutanRawatJalanDokter{}).
		Select(`
			asesmen_lanjutan_rawat_jalan_dokter.*,
			COALESCE((
				SELECT COUNT(*) 
				FROM erm.asesmen_lanjutan_rawat_jalan_perawat 
				WHERE id_asesmen_lanjutan_dokter = asesmen_lanjutan_rawat_jalan_dokter.id
			), 0) as count_perawat
		`)

	if noRm != "" && noRegistrasi == "" {
		return nil, 0, fmt.Errorf("no registrasi harus diisi jika no rm diisi")
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("asesmen_lanjutan_rawat_jalan_dokter.no_rm = ? AND asesmen_lanjutan_rawat_jalan_dokter.no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("asesmen_lanjutan_rawat_jalan_dokter.no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(asesmen_lanjutan_rawat_jalan_dokter.nama_pasien) LIKE ? OR LOWER(asesmen_lanjutan_rawat_jalan_dokter.no_rm) LIKE ? OR LOWER(asesmen_lanjutan_rawat_jalan_dokter.no_registrasi) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Hitung total terlebih dahulu
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Ambil data dengan pagination
	if err := query.Order("asesmen_lanjutan_rawat_jalan_dokter.created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&asesmen).Error; err != nil {
		return nil, 0, err
	}

	return asesmen, total, nil
}

func (s *asesmenLanjutanRawatJalanDokterService) GetByID(id string) (*AsesmenLanjutanRawatJalanDokter, error) {
	var asesmen AsesmenLanjutanRawatJalanDokter
	if err := s.db.Select(`
		asesmen_lanjutan_rawat_jalan_dokter.*,
		COALESCE((
			SELECT COUNT(*) 
			FROM erm.asesmen_lanjutan_rawat_jalan_perawat 
			WHERE id_asesmen_lanjutan_dokter = asesmen_lanjutan_rawat_jalan_dokter.id
		), 0) as count_perawat
	`).
		Where("asesmen_lanjutan_rawat_jalan_dokter.id = ?", id).
		First(&asesmen).Error; err != nil {
		return nil, err
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanDokterService) GetByNoRM(noRm string) (*AsesmenLanjutanRawatJalanDokter, error) {
	var asesmen AsesmenLanjutanRawatJalanDokter
	if err := s.db.Select(`
		asesmen_lanjutan_rawat_jalan_dokter.*,
		COALESCE((
			SELECT COUNT(*) 
			FROM erm.asesmen_lanjutan_rawat_jalan_perawat 
			WHERE id_asesmen_lanjutan_dokter = asesmen_lanjutan_rawat_jalan_dokter.id
		), 0) as count_perawat
	`).
		Where("asesmen_lanjutan_rawat_jalan_dokter.no_rm = ?", noRm).
		First(&asesmen).Error; err != nil {
		return nil, err
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRawatJalanDokterService) GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRawatJalanDokter, error) {
	var asesmen AsesmenLanjutanRawatJalanDokter
	if err := s.db.Select(`
		asesmen_lanjutan_rawat_jalan_dokter.*,
		COALESCE((
			SELECT COUNT(*) 
			FROM erm.asesmen_lanjutan_rawat_jalan_perawat 
			WHERE id_asesmen_lanjutan_dokter = asesmen_lanjutan_rawat_jalan_dokter.id
		), 0) as count_perawat
	`).
		Where("asesmen_lanjutan_rawat_jalan_dokter.no_registrasi = ?", noRegistrasi).
		First(&asesmen).Error; err != nil {
		return nil, err
	}
	return &asesmen, nil
}
