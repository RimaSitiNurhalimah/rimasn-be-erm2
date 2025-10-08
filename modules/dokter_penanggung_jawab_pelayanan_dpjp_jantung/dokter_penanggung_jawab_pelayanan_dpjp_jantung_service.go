package DokterPenanggungJawabPelayananDpjpJantung

import (
	"fmt"
	"log"
	"strings"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type DokterPenanggungJawabPelayananDpjpJantungService interface {
	Create(data *DokterPenanggungJawabPelayananDpjpJantung) error
	GetByID(id string) (*DokterPenanggungJawabPelayananDpjpJantung, error)
	GetList(limit, offset, page int64, sort, order, search, nama, noRm, tglLahir, noRegistrasi string) ([]DokterPenanggungJawabPelayananDpjpJantung, int64)
	Update(data *DokterPenanggungJawabPelayananDpjpJantung) error
	Delete(id string) error
}

type dokterPenanggungJawabPelayananDpjpJantungService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewDokterPenanggungJawabPelayananDpjpJantungService(db *gorm.DB, nc *nats.Conn) DokterPenanggungJawabPelayananDpjpJantungService {
	return &dokterPenanggungJawabPelayananDpjpJantungService{db: db, nc: nc}
}

func (s *dokterPenanggungJawabPelayananDpjpJantungService) Create(data *DokterPenanggungJawabPelayananDpjpJantung) error {
	if err := s.db.Create(data).Error; err != nil {
		return fmt.Errorf("gagal menyimpan data: %v", err)
	}
	return nil
}

func (s *dokterPenanggungJawabPelayananDpjpJantungService) GetByID(id string) (*DokterPenanggungJawabPelayananDpjpJantung, error) {
	var data DokterPenanggungJawabPelayananDpjpJantung
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).First(&data).Error; err != nil {
		return nil, fmt.Errorf("data dengan ID %s tidak ditemukan", id)
	}
	return &data, nil
}

func (s *dokterPenanggungJawabPelayananDpjpJantungService) GetList(limit, offset, page int64, sort, order, search, nama, noRm, tglLahir, noRegistrasi string) ([]DokterPenanggungJawabPelayananDpjpJantung, int64) {
	var list []DokterPenanggungJawabPelayananDpjpJantung
	var total int64
	query := s.db.Model(&DokterPenanggungJawabPelayananDpjpJantung{})

	if search != "" {
		searchQ := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(nama) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(tgl_lahir) LIKE ?", searchQ, searchQ, searchQ, searchQ)
	}
	if nama != "" {
		query = query.Where("LOWER(nama) LIKE ?", "%"+strings.ToLower(nama)+"%")
	}

	if tglLahir != "" {
		query = query.Where("tgl_lahir = ?", tglLahir)
	}

	if noRm != "" && noRegistrasi != "" {
		query = query.Where("no_rm = ? AND no_registrasi <> ?", noRm, noRegistrasi)
	} else if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if err := query.Count(&total).Error; err != nil {
		log.Printf("gagal menghitung total data: %v", err)
		return nil, 0
	}

	if sort != "" {
		if order != "desc" {
			order = "asc"
		}
		query = query.Order(sort + " " + order)
	} else {
		query = query.Order("tgl_lahir desc")
	}

	if limit > 0 {
		startIndex := (page - 1) * limit
		if offset > 0 {
			startIndex = offset
		}
		query = query.Limit(int(limit)).Offset(int(startIndex))
	}

	if err := query.Find(&list).Error; err != nil {
		log.Printf("gagal mengambil daftar data: %v", err)
		return nil, 0
	}

	return list, total
}

func (s *dokterPenanggungJawabPelayananDpjpJantungService) Update(dokter *DokterPenanggungJawabPelayananDpjpJantung) error {
	if err := s.db.Model(&DokterPenanggungJawabPelayananDpjpJantung{}).Where("no_registrasi = ?", dokter.NoRegistrasi).Updates(dokter).Error; err != nil {
		return fmt.Errorf("gagal memperbarui DokterPenanggungJawabPelayananDpjpJantungService: %v", err)
	}
	return nil
}

func (s *dokterPenanggungJawabPelayananDpjpJantungService) Delete(id string) error {
	if err := s.db.Where("TRIM(id) = TRIM(?)", strings.TrimSpace(id)).Delete(&DokterPenanggungJawabPelayananDpjpJantung{}).Error; err != nil {
		return fmt.Errorf("gagal menghapus data: %v", err)
	}
	return nil
}
