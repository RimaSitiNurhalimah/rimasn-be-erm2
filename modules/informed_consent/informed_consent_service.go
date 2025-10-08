package InformedConsent

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type InformedConsentService interface {
	CreateInformedConsent(input *InformedConsentCreate) (*InformedConsent, error)
	UpdateInformedConsent(input *InformedConsentUpdate) (*InformedConsent, error)
	DeleteInformedConsent(id string) error
	GetInformedConsentByID(id string) (*InformedConsent, error)
	GetListInformedConsent(noRm string, nama string, tanggal string, noRegistrasi string, limit, offset, page int, search string) ([]InformedConsent, int64, error)

	CreateJenisInformasi(input *JenisInformasiCreate) (*JenisInformasi, error)
	UpdateJenisInformasi(input *JenisInformasiUpdate) (*JenisInformasi, error)
	DeleteJenisInformasi(input *JenisInformasi) (*JenisInformasi, error)
	GetListInformedConsentWithJenis(noRm string, limit, offset, page int, search string, idInformedConsent string) ([]PayloadInformedConsent, int64, error)
}

type informedConsentService struct {
	db *gorm.DB
}

func NewInformedConsentService(db *gorm.DB) InformedConsentService {
	return &informedConsentService{
		db: db,
	}
}

// func parseBoolString(s string) (bool, error) {
// 	if s == "" {
// 		return false, nil
// 	}
// 	switch strings.ToLower(strings.TrimSpace(s)) {
// 	case "1", "true", "ya", "yes", "y":
// 		return true, nil
// 	case "0", "false", "tidak", "no", "n":
// 		return false, nil
// 	default:
// 		return false, fmt.Errorf("nilai tanda tidak valid: %s", s)
// 	}
// }

func (s *informedConsentService) CreateInformedConsent(input *InformedConsentCreate) (*InformedConsent, error) {
	now := time.Now()

	// Validasi input (dipertahankan seperti existing)
	if input.NoRm == "" {
		return nil, fmt.Errorf("no_rm tidak boleh kosong")
	}
	if input.Nama == "" {
		return nil, fmt.Errorf("nama tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}

	
	informedConsent := InformedConsent{
		ID:                          now.Format("20060102150405"),
		Nama:                        input.Nama,
		NoRm:                        input.NoRm,
		TglLahir:                    input.TglLahir,
		KdJenisKelamin:              input.KdJenisKelamin,
		JenisKelamin:                input.JenisKelamin,
		NamaPetugasMedis:            input.NamaPetugasMedis,
		TipePetugasMedis:            input.TipePetugasMedis,
		NoRegistrasi:                input.NoRegistrasi,
		KdPetugasMedis:              input.KdPetugasMedis,
		Tanggal:                     now.Format("02-01-2006"),
		Jam:                         now.Format("15:04:05"),
		KdDokterPelaksanaanTindakan: input.KdDokterPelaksanaanTindakan,
		DokterPelaksanaanTindakan:   input.DokterPelaksanaanTindakan,
		PenerimaInformasi:           input.PenerimaInformasi,
		JenisInformasi:              input.JenisInformasi,
		DiagnosisWD:                 input.DiagnosisWD,
		DasarDiagnosis:              input.DasarDiagnosis,
		TindakanKedokteran:          input.TindakanKedokteran,
		IndikasiTindakan:            input.IndikasiTindakan,
		TataCara:                    input.TataCara,
		Tujuan:                      input.Tujuan,
		Resiko:                      input.Resiko,
		Komplikasi:                  input.Komplikasi,
		Prognosis:                   input.Prognosis,
		Alternatif:                  input.Alternatif,
		IsiInformasi:                input.IsiInformasi,
		Tanda:                       input.Tanda,
		CatatanDokter:               input.CatatanDokter,
		CatatanPasien:               input.CatatanPasien,
	}

	if err := s.db.Create(&informedConsent).Error; err != nil {
		return nil, err
	}

	return &informedConsent, nil
}

func (s *informedConsentService) UpdateInformedConsent(input *InformedConsentUpdate) (*InformedConsent, error) {
	var informedConsent InformedConsent

	// Menggunakan ID dari input (dipertahankan seperti existing)
	if err := s.db.Table("erm.informed_consent").
		Where("id = ?", input.ID).
		First(&informedConsent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// Mapping field (dipertahankan seperti existing)
	informedConsent.Nama = input.Nama
	informedConsent.NoRm = input.NoRm
	informedConsent.TglLahir = input.TglLahir
	informedConsent.KdJenisKelamin = input.KdJenisKelamin
	informedConsent.JenisKelamin = input.JenisKelamin
	informedConsent.NamaPetugasMedis = input.NamaPetugasMedis
	informedConsent.TipePetugasMedis =  input.TipePetugasMedis
	informedConsent.NoRegistrasi = input.NoRegistrasi
	informedConsent.KdPetugasMedis = input.KdPetugasMedis
	informedConsent.Tanggal = input.Tanggal
	informedConsent.Jam = input.Jam
	informedConsent.KdDokterPelaksanaanTindakan = input.KdDokterPelaksanaanTindakan
	informedConsent.DokterPelaksanaanTindakan = input.DokterPelaksanaanTindakan
	informedConsent.PenerimaInformasi = input.PenerimaInformasi
	informedConsent.JenisInformasi = input.JenisInformasi
	informedConsent.DiagnosisWD = input.DiagnosisWD
	informedConsent.DasarDiagnosis = input.DasarDiagnosis
	informedConsent.TindakanKedokteran = input.TindakanKedokteran
	informedConsent.IndikasiTindakan = input.IndikasiTindakan
	informedConsent.TataCara = input.TataCara
	informedConsent.Tujuan = input.Tujuan
	informedConsent.Resiko = input.Resiko
	informedConsent.Komplikasi = input.Komplikasi
	informedConsent.Prognosis = input.Prognosis
	informedConsent.Alternatif = input.Alternatif
	informedConsent.IsiInformasi = input.IsiInformasi
	informedConsent.Tanda = input.Tanda
	informedConsent.CatatanDokter = input.CatatanDokter
	informedConsent.CatatanPasien = input.CatatanPasien

	if err := s.db.Save(&informedConsent).Error; err != nil {
		return nil, err
	}

	return &informedConsent, nil
}

func (s *informedConsentService) DeleteInformedConsent(id string) error {
	var informedConsent InformedConsent

	if err := s.db.Table("erm.informed_consent").
		Where("id = ?", id).
		First(&informedConsent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("data dengan  ID %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data dengan  ID %s: %v", id, err)
	}

	// Hapus detail terlebih dahulu agar konsisten (pola setara contoh delete master + detail)
	if err := s.db.Table("erm.jenis_informasi").
		Where("id_informed_consent = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data detail jenis_informasi untuk ID %s: %v", id, err)
	}

	if err := s.db.Table("erm.informed_consent").
		Where("id = ?", id).
		Delete(nil).Error; err != nil {
		return fmt.Errorf("gagal menghapus data dengan ID %s: %v", id, err)
	}

	return nil
}

func (s *informedConsentService) GetInformedConsentByID(id string) (*InformedConsent, error) {
	var informedConsent InformedConsent
	if err := s.db.Table("erm.informed_consent").
		Where("id = ?", id).
		First(&informedConsent).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
		}
		return nil, err
	}
	return &informedConsent, nil
}

func (s *informedConsentService) GetListInformedConsent(noRm, tanggal, nama, noRegistrasi string, limit, offset, page int, search string) ([]InformedConsent, int64, error) {
	var informedConsents []InformedConsent
	var totalRows int64

	query := s.db.Table("erm.informed_consent").Model(&InformedConsent{})

	if tanggal != "" {
		query = query.Where("tanggal = ?", tanggal)
	}
	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if nama != "" {
		query = query.Where("nama = ?", nama)
	}

	if search != "" {
		query = query.Where("LOWER(id) LIKE LOWER(?) OR LOWER(nama) LIKE LOWER(?) OR LOWER(no_rm) LIKE LOWER(?) OR LOWER(tanggal) LIKE LOWER(?)",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&totalRows).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&informedConsents).Error; err != nil {
		return nil, 0, err
	}

	return informedConsents, totalRows, nil
}

// ===================== DETAIL: JENIS INFORMASI =====================

func (s *informedConsentService) CreateJenisInformasi(input *JenisInformasiCreate) (*JenisInformasi, error) {
	if input.IdInformedConsent == "" {
		return nil, fmt.Errorf("id_informed_consent tidak boleh kosong")
	}
	if input.ID == "" {
		input.ID = time.Now().Format("20060102150405")
	}

	// tanda, err := parseBoolString(input.Tanda)
	// if err != nil {
	// 	return nil, err
	// }

	item := JenisInformasi{
		ID:                input.ID,
		IdInformedConsent: input.IdInformedConsent,
		JenisInformasi:    input.JenisInformasi,
		Isi:               input.Isi,
		Tanda:             input.Tanda,
	}

	if err := s.db.Table("erm.jenis_informasi").Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *informedConsentService) UpdateJenisInformasi(input *JenisInformasiUpdate) (*JenisInformasi, error) {
	var item JenisInformasi

	if err := s.db.Table("erm.jenis_informasi").
		Where("id = ?", input.ID).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal menemukan data: %v", err)
	}

	// tanda, err := parseBoolString(input.Tanda)
	// if err != nil {
	// 	return nil, err
	// }

	item.IdInformedConsent = input.IdInformedConsent
	item.JenisInformasi = input.JenisInformasi
	item.Isi = input.Isi
	item.Tanda = input.Tanda

	if err := s.db.Save(&item).Error; err != nil {
		return nil, err
	}

	return &item, nil
}

func (s *informedConsentService) DeleteJenisInformasi(input *JenisInformasi) (*JenisInformasi, error) {
	var item JenisInformasi

	if err := s.db.Table("erm.jenis_informasi").
		Where("id = ?", input.ID).
		First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("data dengan id %s tidak ditemukan", input.ID)
		}
		return nil, fmt.Errorf("gagal mencari data dengan id %s: %v", input.ID, err)
	}

	if err := s.db.Table("erm.jenis_informasi").
		Where("id = ?", input.ID).
		Delete(nil).Error; err != nil {
		return nil, fmt.Errorf("gagal menghapus data dengan id %s: %v", input.ID, err)
	}

	return &item, nil
}

func (s *informedConsentService) GetListInformedConsentWithJenis(noRm string, limit, offset, page int, search string, idInformedConsent string) ([]PayloadInformedConsent, int64, error) {
	var consents []InformedConsent
	var totalRow int64
	var result []PayloadInformedConsent

	query := s.db.Table("erm.informed_consent").Model(&InformedConsent{})

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}

	if search != "" {
		query = query.Where("id ILIKE ? OR nama ILIKE ? OR no_rm ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if idInformedConsent != "" {
		query = query.Where("id_informed_consent = ?", idInformedConsent)

	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 {
		offset = (page - 1) * limit
	}

	if err := query.Limit(limit).Offset(offset).Find(&consents).Error; err != nil {
		return nil, 0, err
	}

	for _, c := range consents {
		var jenisList []JenisInformasi
		if err := s.db.Table("erm.jenis_informasi").
			Where("id_informed_consent = ?", c.ID).
			Find(&jenisList).Error; err != nil {
			return nil, 0, err
		}
		resp := PayloadInformedConsent{
			InformedConsent:    c,
			JenisInformasiList: jenisList,
		}
		result = append(result, resp)
	}

	return result, totalRow, nil
}
