package asesmen_lanjutan_rj_psikologi

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type AsesmenLanjutanRJPsikologiService interface {
	Create(data *AsesmenLanjutanRJPsikologiCreate) (*AsesmenLanjutanRJPsikologi, error)
	Update(id string, data *AsesmenLanjutanRJPsikologiUpdate) (*AsesmenLanjutanRJPsikologi, error)
	Delete(id string) error
	GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRJPsikologi, int64, error)
	GetByID(id string) (*AsesmenLanjutanRJPsikologi, error)
	GetByNoRM(noRm string) (*AsesmenLanjutanRJPsikologi, error)
	GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRJPsikologi, error)
	GetByIDPengkajianAwalAsesmen(idPengkajianAwalAsesmen string) (*AsesmenLanjutanRJPsikologi, error)
}

type asesmenLanjutanRJPsikologiService struct {
	db *gorm.DB
}

func NewAsesmenLanjutanRJPsikologiService(db *gorm.DB) AsesmenLanjutanRJPsikologiService {
	return &asesmenLanjutanRJPsikologiService{
		db: db,
	}
}

func (s *asesmenLanjutanRJPsikologiService) Create(input *AsesmenLanjutanRJPsikologiCreate) (*AsesmenLanjutanRJPsikologi, error) {
	now := time.Now()
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	asesmen := &AsesmenLanjutanRJPsikologi{
		ID:                      now.Format("20060102150405"),
		IDPengkajianAwalAsesmen: input.IDPengkajianAwalAsesmen,
		NoRM:                    input.NoRM,
		NoRegistrasi:            input.NoRegistrasi,
		Anamnesa:                input.Anamnesa,
		Fisik:                   input.Fisik,
		Psikis:                  input.Psikis,
		FisikLain:               input.FisikLain,
		PsikisLain:              input.PsikisLain,
		PemeriksaanPenunjang:    input.PemeriksaanPenunjang,
		PemeriksaanPsikis:       input.PemeriksaanPsikis,
		Diagnosa:                input.Diagnosa,
		PertemuanSelanjutnya:    input.PertemuanSelanjutnya,
		RencanaTerapiTindakan:   input.RencanaTerapiTindakan,
		RencanaTindakLanjut:     input.RencanaTindakLanjut,
		RencanaTindakLanjutLain: input.RencanaTindakLanjutLain,
		TanggalAsesmen:          input.TanggalAsesmen,
		JamAsesmen:              input.JamAsesmen,
		TipePetugasMedisAsesmen: input.TipePetugasMedisAsesmen,
		KdPetugasMedisAsesmen:   input.KdPetugasMedisAsesmen,
		NamaPetugasMedisAsesmen: input.NamaPetugasMedisAsesmen,
		CreatedAt:               now,
	}

	if err := s.db.Create(asesmen).Error; err != nil {
		return nil, err
	}

	return asesmen, nil
}

func (s *asesmenLanjutanRJPsikologiService) Update(id string, input *AsesmenLanjutanRJPsikologiUpdate) (*AsesmenLanjutanRJPsikologi, error) {
	var asesmen AsesmenLanjutanRJPsikologi

	if err := s.db.First(&asesmen, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan: %w", id, err)
	}

	asesmen.IDPengkajianAwalAsesmen = input.IDPengkajianAwalAsesmen
	asesmen.NoRM = input.NoRM
	asesmen.NoRegistrasi = input.NoRegistrasi
	asesmen.Anamnesa = input.Anamnesa
	asesmen.Fisik = input.Fisik
	asesmen.Psikis = input.Psikis
	asesmen.FisikLain = input.FisikLain
	asesmen.PsikisLain = input.PsikisLain
	asesmen.PemeriksaanPenunjang = input.PemeriksaanPenunjang
	asesmen.PemeriksaanPsikis = input.PemeriksaanPsikis
	asesmen.Diagnosa = input.Diagnosa
	asesmen.PertemuanSelanjutnya = input.PertemuanSelanjutnya
	asesmen.RencanaTerapiTindakan = input.RencanaTerapiTindakan
	asesmen.RencanaTindakLanjut = input.RencanaTindakLanjut
	asesmen.RencanaTindakLanjutLain = input.RencanaTindakLanjutLain
	asesmen.TanggalAsesmen = input.TanggalAsesmen
	asesmen.JamAsesmen = input.JamAsesmen
	asesmen.TipePetugasMedisAsesmen = input.TipePetugasMedisAsesmen
	asesmen.KdPetugasMedisAsesmen = input.KdPetugasMedisAsesmen
	asesmen.NamaPetugasMedisAsesmen = input.NamaPetugasMedisAsesmen

	asesmen.UpdatedAt = time.Now()

	if err := s.db.Save(&asesmen).Error; err != nil {
		return nil, err
	}

	return &asesmen, nil
}

func (s *asesmenLanjutanRJPsikologiService) Delete(id string) error {
	if id == "" {
		return fmt.Errorf("ID tidak boleh kosong")
	}

	var existingData AsesmenLanjutanRJPsikologi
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

	if err := tx.Where("id = ?", id).Delete(&AsesmenLanjutanRJPsikologi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData AsesmenLanjutanRJPsikologi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *asesmenLanjutanRJPsikologiService) GetList(limit, offset, page int, noRegistrasi string, search string, noRm string) ([]AsesmenLanjutanRJPsikologi, int64, error) {
	var asesmen []AsesmenLanjutanRJPsikologi
	var total int64

	// Validasi dan set default limit seperti di cppt
	if limit <= 0 {
		limit = 10
	}

	// Hitung offset berdasarkan page seperti di cppt
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&AsesmenLanjutanRJPsikologi{})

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
		query = query.Where("LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(anamnesa) LIKE ? OR LOWER(diagnosa) LIKE ?",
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

func (s *asesmenLanjutanRJPsikologiService) GetByID(id string) (*AsesmenLanjutanRJPsikologi, error) {
	var asesmen AsesmenLanjutanRJPsikologi
	if err := s.db.Where("id = ?", id).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRJPsikologiService) GetByNoRM(noRm string) (*AsesmenLanjutanRJPsikologi, error) {
	var asesmen AsesmenLanjutanRJPsikologi
	if err := s.db.Where("no_rm = ?", noRm).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRm, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRJPsikologiService) GetByNoRegistrasi(noRegistrasi string) (*AsesmenLanjutanRJPsikologi, error) {
	var asesmen AsesmenLanjutanRJPsikologi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return &asesmen, nil
}

func (s *asesmenLanjutanRJPsikologiService) GetByIDPengkajianAwalAsesmen(idPengkajianAwalAsesmen string) (*AsesmenLanjutanRJPsikologi, error) {
	var asesmen AsesmenLanjutanRJPsikologi
	if err := s.db.Where("id_pengkajian_awal_asesmen = ?", idPengkajianAwalAsesmen).First(&asesmen).Error; err != nil {
		return nil, fmt.Errorf("data dengan id pengkajian awal asesmen %s tidak ditemukan: %w", idPengkajianAwalAsesmen, err)
	}
	return &asesmen, nil
}
