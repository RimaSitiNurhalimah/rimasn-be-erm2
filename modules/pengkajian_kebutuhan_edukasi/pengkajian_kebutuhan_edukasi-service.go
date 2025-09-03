package pengkajian_kebutuhan_edukasi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type PengkajianKebutuhanEdukasiService interface {
	Create(data *PengkajianKebutuhanEdukasiCreate) (*PengkajianKebutuhanEdukasi, error)
	Update(id string, data *PengkajianKebutuhanEdukasiUpdate) (*PengkajianKebutuhanEdukasi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianKebutuhanEdukasi, int64, error)
	GetByID(id string) (*PengkajianKebutuhanEdukasi, error)
	GetByNoRM(noRm string) (*PengkajianKebutuhanEdukasi, error)
	GetByNoRegistrasi(noRegistrasi string) (*PengkajianKebutuhanEdukasi, error)
}

type pengkajianKebutuhanEdukasiService struct {
	db *gorm.DB
}

func NewPengkajianKebutuhanEdukasiService(db *gorm.DB) PengkajianKebutuhanEdukasiService {
	return &pengkajianKebutuhanEdukasiService{
		db: db,
	}
}

func (s *pengkajianKebutuhanEdukasiService) Create(input *PengkajianKebutuhanEdukasiCreate) (*PengkajianKebutuhanEdukasi, error) {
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

	pengkajian := &PengkajianKebutuhanEdukasi{
		ID:                          now.Format("20060102150405"),
		NoRegistrasi:                input.NoRegistrasi,
		NoRM:                        input.NoRM,
		NamaPasien:                  input.NamaPasien,
		TanggalLahir:                input.TanggalLahir,
		JenisKelamin:                input.JenisKelamin,
		Agama:                       input.Agama,
		Alamat:                      input.Alamat,
		TingkatPendidikan:           input.TingkatPendidikan,
		TingkatPendidikanLain:       input.TingkatPendidikanLain,
		PenerimaEdukasi:             input.PenerimaEdukasi,
		PenerimaEdukasiLain:         input.PenerimaEdukasiLain,
		Bicara:                      input.Bicara,
		SeranganGangguanBicaraKapan: input.SeranganGangguanBicaraKapan,
		BahasaSehari:                input.BahasaSehari,
		BahasaDaerah:                input.BahasaDaerah,
		BahasaLain:                  input.BahasaLain,
		PerluPenterjemah:            input.PerluPenterjemah,
		BahasaPenterjemah:           input.BahasaPenterjemah,
		BahasaIsyarat:               input.BahasaIsyarat,
		HambatanBelajar:             input.HambatanBelajar,
		MetodePembelajaran:          input.MetodePembelajaran,
		MetodePembelajaranLain:      input.MetodePembelajaranLain,
		MetodeEdukasi:               input.MetodeEdukasi,
		KesediaanEdukasi:            input.KesediaanEdukasi,
		EdukasiMedis:                input.EdukasiMedis,
		EdukasiMedisLain:            input.EdukasiMedisLain,
		ManajemenNyeri:              input.ManajemenNyeri,
		ManajemenNyeriLain:          input.ManajemenNyeriLain,
		EdukasiKeperawatan:          input.EdukasiKeperawatan,
		EdukasiKeperawatanLain:      input.EdukasiKeperawatanLain,
		EdukasiPengobatan:           input.EdukasiPengobatan,
		EdukasiPengobatanLain:       input.EdukasiPengobatanLain,
		RehabilitasiMedik:           input.RehabilitasiMedik,
		RohaniawanCare:              input.RohaniawanCare,
		RohaniawanCareLain:          input.RohaniawanCareLain,
		DietNutrisi:                 input.DietNutrisi,
		DietNutrisiLain:             input.DietNutrisiLain,
		EvaluasiPembelajaran:        input.EvaluasiPembelajaran,
		TanggalPengkajian:           input.TanggalPengkajian,
		KDPetugasPengkaji:           input.KDPetugasPengkaji,
		NamaPetugasPengkaji:         input.NamaPetugasPengkaji,
		JamPengkajian:               input.JamPengkajian,
		CreatedAt:                   now,
	}

	if err := s.db.Create(pengkajian).Error; err != nil {
		return nil, err
	}

	return pengkajian, nil
}

func (s *pengkajianKebutuhanEdukasiService) Update(id string, input *PengkajianKebutuhanEdukasiUpdate) (*PengkajianKebutuhanEdukasi, error) {
	var pengkajian PengkajianKebutuhanEdukasi

	if err := s.db.First(&pengkajian, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	pengkajian.NoRegistrasi = input.NoRegistrasi
	pengkajian.NoRM = input.NoRM
	pengkajian.NamaPasien = input.NamaPasien
	pengkajian.TanggalLahir = input.TanggalLahir
	pengkajian.JenisKelamin = input.JenisKelamin
	pengkajian.Agama = input.Agama
	pengkajian.Alamat = input.Alamat
	pengkajian.TingkatPendidikan = input.TingkatPendidikan
	pengkajian.TingkatPendidikanLain = input.TingkatPendidikanLain
	pengkajian.PenerimaEdukasi = input.PenerimaEdukasi
	pengkajian.PenerimaEdukasiLain = input.PenerimaEdukasiLain
	pengkajian.Bicara = input.Bicara
	pengkajian.SeranganGangguanBicaraKapan = input.SeranganGangguanBicaraKapan
	pengkajian.BahasaSehari = input.BahasaSehari
	pengkajian.BahasaDaerah = input.BahasaDaerah
	pengkajian.BahasaLain = input.BahasaLain
	pengkajian.PerluPenterjemah = input.PerluPenterjemah
	pengkajian.BahasaPenterjemah = input.BahasaPenterjemah
	pengkajian.BahasaIsyarat = input.BahasaIsyarat
	pengkajian.HambatanBelajar = input.HambatanBelajar
	pengkajian.MetodePembelajaran = input.MetodePembelajaran
	pengkajian.MetodePembelajaranLain = input.MetodePembelajaranLain
	pengkajian.MetodeEdukasi = input.MetodeEdukasi
	pengkajian.KesediaanEdukasi = input.KesediaanEdukasi
	pengkajian.EdukasiMedis = input.EdukasiMedis
	pengkajian.EdukasiMedisLain = input.EdukasiMedisLain
	pengkajian.ManajemenNyeri = input.ManajemenNyeri
	pengkajian.ManajemenNyeriLain = input.ManajemenNyeriLain
	pengkajian.EdukasiKeperawatan = input.EdukasiKeperawatan
	pengkajian.EdukasiKeperawatanLain = input.EdukasiKeperawatanLain
	pengkajian.EdukasiPengobatan = input.EdukasiPengobatan
	pengkajian.EdukasiPengobatanLain = input.EdukasiPengobatanLain
	pengkajian.RehabilitasiMedik = input.RehabilitasiMedik
	pengkajian.RohaniawanCare = input.RohaniawanCare
	pengkajian.RohaniawanCareLain = input.RohaniawanCareLain
	pengkajian.DietNutrisi = input.DietNutrisi
	pengkajian.DietNutrisiLain = input.DietNutrisiLain
	pengkajian.EvaluasiPembelajaran = input.EvaluasiPembelajaran
	pengkajian.TanggalPengkajian = input.TanggalPengkajian
	pengkajian.KDPetugasPengkaji = input.KDPetugasPengkaji
	pengkajian.NamaPetugasPengkaji = input.NamaPetugasPengkaji
	pengkajian.JamPengkajian = input.JamPengkajian
	pengkajian.UpdatedAt = time.Now()

	if err := s.db.Save(&pengkajian).Error; err != nil {
		return nil, err
	}

	return &pengkajian, nil
}

func (s *pengkajianKebutuhanEdukasiService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData PengkajianKebutuhanEdukasi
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

	if err := tx.Where("id = ?", id).Delete(&PengkajianKebutuhanEdukasi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData PengkajianKebutuhanEdukasi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *pengkajianKebutuhanEdukasiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]PengkajianKebutuhanEdukasi, int64, error) {
	var pengkajian []PengkajianKebutuhanEdukasi
	var total int64

	// Hitung offset yang benar berdasarkan page
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&PengkajianKebutuhanEdukasi{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(alamat) LIKE ? OR LOWER(nama_petugas_pengkaji) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&pengkajian).Error; err != nil {
		return nil, 0, err
	}

	return pengkajian, total, nil
}

func (s *pengkajianKebutuhanEdukasiService) GetByID(id string) (*PengkajianKebutuhanEdukasi, error) {
	var pengkajian PengkajianKebutuhanEdukasi
	if err := s.db.Where("id = ?", id).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianKebutuhanEdukasiService) GetByNoRM(noRm string) (*PengkajianKebutuhanEdukasi, error) {
	var pengkajian PengkajianKebutuhanEdukasi
	if err := s.db.Where("no_rm = ?", noRm).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &pengkajian, nil
}

func (s *pengkajianKebutuhanEdukasiService) GetByNoRegistrasi(noRegistrasi string) (*PengkajianKebutuhanEdukasi, error) {
	var pengkajian PengkajianKebutuhanEdukasi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&pengkajian).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &pengkajian, nil
}
