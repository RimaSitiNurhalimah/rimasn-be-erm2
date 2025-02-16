package tindakan_perawat_v01

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"

	"be-erm/helper"
)

type TindakanPerawatService interface {
	Create(TindakanPerawat) (TindakanPerawat, error)
	Update(TindakanPerawat) (TindakanPerawat, error)
	Delete(TindakanPerawat) error
	GetList(limit int64, offset int64, page int64, sort string, order string, search string, noRegistrasi string, noRm string, tanggalPeriksa string, jamPeriksa string, status string) ([]TindakanPerawat, int64)
	GetByID(id string) (TindakanPerawat, error)
	GetByNoRegistrasi(noRegistrasi string) ([]TindakanPerawat, int64, error)
}

type tindakanPerawatService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanPerawatService(db *gorm.DB, nc *nats.Conn) TindakanPerawatService {
	configEnv, errEnv := helper.LoadConfig("../.")
	if errEnv != nil {
		log.Fatal("cannot load config:", errEnv)
	}

	if configEnv.IsMigrate == "Y" {
		err := db.AutoMigrate(&TindakanPerawat{})
		if err != nil {
			log.Printf("Failed to auto migrate TindakanPerawat: %v", err)
		}
	}

	return &tindakanPerawatService{
		db: db,
		nc: nc,
	}
}

func (service *tindakanPerawatService) Create(tindakanPerawat TindakanPerawat) (TindakanPerawat, error) {
	tindakanPerawat.ID = time.Now().Format("20060102150405")

	if err := service.db.Model(&TindakanPerawat{}).Create(&tindakanPerawat).Error; err != nil {
		log.Printf("Error creating amprah: %v", err)
		return TindakanPerawat{}, errors.New("Permintaan tidak dapat diproses saat menyimpan data APM Pasien")
	}

	result, err := service.GetByID(tindakanPerawat.ID)
	if err != nil {
		log.Printf("Error getting amprah by nomor order: %v", err)
		return TindakanPerawat{}, err
	}

	return result, nil
}

func (service *tindakanPerawatService) Update(tindakanPerawat TindakanPerawat) (TindakanPerawat, error) {
	id := tindakanPerawat.ID
	if id == "" {
		return TindakanPerawat{}, errors.New("ID tidak boleh kosong")
	}

	existingTindakanPerawat, err := service.GetByID(id)
	if err != nil {
		return TindakanPerawat{}, errors.New("data dengan ID tersebut tidak ditemukan")
	}

	if strings.ToLower(existingTindakanPerawat.Status) == "active" {
		return TindakanPerawat{}, errors.New("data tidak dapat diubah karena status sudah active")
	}

	updateData := map[string]interface{}{
		"id":                   id,
		"tanggal_periksa":      tindakanPerawat.TanggalPeriksa,
		"jam_periksa":          tindakanPerawat.JamPeriksa,
		"tipe_pendaftaran":     tindakanPerawat.TipePendaftaran,
		"no_registrasi":        tindakanPerawat.NoRegistrasi,
		"no_rm":                tindakanPerawat.NoRm,
		"nama_pasien":          tindakanPerawat.NamaPasien,
		"kd_petugas_medis":     tindakanPerawat.KDPetugasMedis,
		"nama_petugas_medis":   tindakanPerawat.NamaPetugasMedis,
		"tensi_darah":          tindakanPerawat.TensiDarah,
		"suhu_tubuh":           tindakanPerawat.SuhuTubuh,
		"frekuensi_pernapasan": tindakanPerawat.FrekuensiPernapasan,
		"denyut_jantung":       tindakanPerawat.DenyutJantung,
		"saturasi":             tindakanPerawat.Saturasi,
		"status":               tindakanPerawat.Status,
	}

	if tindakanPerawat.TanggalPeriksa == "" {
		updateData["tanggal_periksa"] = existingTindakanPerawat.TanggalPeriksa
	}
	if tindakanPerawat.JamPeriksa == "" {
		updateData["jam_periksa"] = existingTindakanPerawat.JamPeriksa
	}
	if tindakanPerawat.TipePendaftaran == "" {
		updateData["tipe_pendaftaran"] = existingTindakanPerawat.TipePendaftaran
	}
	if tindakanPerawat.NoRegistrasi == "" {
		updateData["no_registrasi"] = existingTindakanPerawat.NoRegistrasi
	}
	if tindakanPerawat.NamaPasien == "" {
		updateData["nama_pasien"] = existingTindakanPerawat.NamaPasien
	}
	if tindakanPerawat.NoRm == "" {
		updateData["no_rm"] = existingTindakanPerawat.NoRm
	}
	if tindakanPerawat.KDPetugasMedis == 0 {
		updateData["kd_petugas_medis"] = existingTindakanPerawat.KDPetugasMedis
	}
	if tindakanPerawat.NamaPetugasMedis == "" {
		updateData["nama_petugas_medis"] = existingTindakanPerawat.NamaPetugasMedis
	}
	if tindakanPerawat.TensiDarah == "" {
		updateData["tensi_darah"] = existingTindakanPerawat.TensiDarah
	}
	if tindakanPerawat.SuhuTubuh == "" {
		updateData["suhu_tubuh"] = existingTindakanPerawat.SuhuTubuh
	}
	if tindakanPerawat.FrekuensiPernapasan == "" {
		updateData["frekuensi_pernapasan"] = existingTindakanPerawat.FrekuensiPernapasan
	}
	if tindakanPerawat.DenyutJantung == "" {
		updateData["denyut_jantung"] = existingTindakanPerawat.DenyutJantung
	}
	if tindakanPerawat.Saturasi == "" {
		updateData["saturasi"] = existingTindakanPerawat.Saturasi
	}
	if tindakanPerawat.Status == "" {
		updateData["status"] = existingTindakanPerawat.Status
	}

	err = service.db.Model(&TindakanPerawat{}).
		Where("id = ?", id).
		Updates(updateData).Error

	if err != nil {
		return TindakanPerawat{}, errors.New("permintaan tidak dapat diproses saat memperbarui data tindakan perawat")
	}

	return service.GetByID(id)
}

func (service *tindakanPerawatService) Delete(tindakanPerawat TindakanPerawat) error {
	id := tindakanPerawat.ID
	if id == "" {
		return errors.New("ID tidak boleh kosong")
	}

	existingTindakanPerawat, err := service.GetByID(id)
	if err != nil {
		return errors.New("Data tindakan perawat dengan nomor " + id + " tidak ditemukan")
	}

	if strings.ToLower(existingTindakanPerawat.Status) == "active" {
		return errors.New("data tidak dapat dihapus karena status sudah active")
	}

	err = service.db.Model(&TindakanPerawat{}).Delete(&tindakanPerawat).Error
	if err != nil {
		return errors.New("Gagal menghapus data tindakan perawat dengan nomor " + id + ", silakan hubungi administrator")
	}
	return nil
}

func (service *tindakanPerawatService) GetList(limit int64, offset int64, page int64, sort string, order string, search string, noRegistrasi string, noRm string, tanggalPeriksa string, jamPeriksa string, status string) ([]TindakanPerawat, int64) {
	var tindakanPerawat []TindakanPerawat
	var totalData int64

	query := service.db.Model(&TindakanPerawat{})

	if search != "" {
		searchQuery := "%" + strings.ToLower(search) + "%"
		query = query.Where(
			"LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(nama_petugas_medis) LIKE ? OR LOWER(tanggal_periksa) LIKE ?",
			searchQuery, searchQuery, searchQuery, searchQuery, searchQuery,
		)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
		query = query.Order("tanggal_periksa DESC, jam_periksa DESC")
	}

	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}

	if tanggalPeriksa != "" {
		query = query.Where("tanggal_periksa = ?", tanggalPeriksa)
	}

	if jamPeriksa != "" {
		query = query.Where("jam_periksa = ?", jamPeriksa)
	}

	if status != "" {
		query = query.Where("LOWER(status) = ?", strings.ToLower(status))
	}

	query.Count(&totalData)

	if totalData == 0 {
		return []TindakanPerawat{}, totalData
	}

	if sort != "" && noRegistrasi == "" {
		allowedFields := map[string]bool{
			"no_registrasi": true, "no_rm": true, "nama_pasien": true, "tanggal_periksa": true,
			"nama_petugas_medis": true, "status": true,
		}

		if allowedFields[sort] {
			if order != "desc" {
				order = "asc"
			}
			query = query.Order(sort + " " + order)
		}
	}

	var startIndex int64
	if offset > 0 {
		startIndex = offset
	} else {
		startIndex = (page - 1) * limit
	}

	query.Limit(int(limit)).Offset(int(startIndex)).Find(&tindakanPerawat)

	result := make([]TindakanPerawat, len(tindakanPerawat))
	copy(result, tindakanPerawat)

	return result, totalData
}

func (service *tindakanPerawatService) GetByID(id string) (TindakanPerawat, error) {
	var tindakanPerawat TindakanPerawat

	service.db.Model(&TindakanPerawat{}).Where("id = ?", id).First(&tindakanPerawat)

	if tindakanPerawat.ID == "" {
		return TindakanPerawat{}, errors.New("Data tindakan perawat dengan id " + id + " tidak ditemukan")
	}

	return tindakanPerawat, nil
}

func (service *tindakanPerawatService) GetByNoRegistrasi(noRegistrasi string) ([]TindakanPerawat, int64, error) {
	var tindakanPerawat []TindakanPerawat
	var totalData int64

	err := service.db.Model(&TindakanPerawat{}).
		Where("no_registrasi = ?", noRegistrasi).
		Count(&totalData).Error

	if err != nil {
		return nil, 0, errors.New("Terjadi kesalahan saat menghitung total data")
	}

	result := service.db.Table("erm.tindakan_perawat").
		Where("no_registrasi = ?", noRegistrasi).
		Order("tanggal_periksa DESC, jam_periksa DESC").
		Find(&tindakanPerawat)

	if result.Error != nil {
		return nil, 0, errors.New("Terjadi kesalahan saat mengambil data tindakan perawat")
	}

	if len(tindakanPerawat) == 0 {
		return []TindakanPerawat{}, 0, nil
	}

	return tindakanPerawat, totalData, nil
}
