package tindakan

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanService interface {
	GetAllTindakan(limit, offset, page int) ([]Tindakan, int64, error)
	GetTindakanBy(noRegistrasi, noRm string, kdInstalasi, kdUnitLayanan int64, tglCreated string, limit, offset, page int) ([]Tindakan, int64, error)
	GetTindakanByParameter(tipePetugas string, kdUnitLayanan, kdPetugasMedis int64, noRegistrasi, kdInstalasi string, limit, offset, page int) ([]Tindakan, int64, error)
	CreateTindakan(input TindakanCreate) (*Tindakan, error)
	UpdateTindakan(input TindakanEdit) (*Tindakan, error)
	CreateTindakanBersama(input TindakanBersamaCreate) (*TindakanBersama, error)
	GetlistByIdTindakanBersama(id string) ([]TindakanBersama, error)
	HapusTindakanBersama(id string) error
	DeleteTindakan(id string) error
	SendByNoReg(noReg string) error
	SendToKasirByNoReg(noReg string) error
	CreateTindakanAsuhanKeperawatan(input TindakanAsuhanKeperawatanCreate) (*TindakanAsuhanKeperawatan, error)
	GetLaporanTindakan(bulan, tahun string, kdUnitLayanan int64) (*LaporanTindakanResponse, error)
}

type tindakanService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewTindakanService(db *gorm.DB, nc *nats.Conn) TindakanService {
	return &tindakanService{
		db: db,
		nc: nc,
	}
}

func (s *tindakanService) GetAllTindakan(limit, offset, page int) ([]Tindakan, int64, error) {
	var tindakans []Tindakan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}
	if err := s.db.Model(&Tindakan{}).Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}
	err := s.db.Order("tgl_created desc").
		Limit(limit).
		Offset(offset).
		Find(&tindakans).Error

	if err != nil {
		return nil, 0, err
	}

	return tindakans, totalRow, nil
}

func (s *tindakanService) GetTindakanBy(noRegistrasi, noRm string, kdInstalasi, kdUnitLayanan int64, tglCreated string, limit, offset, page int) ([]Tindakan, int64, error) {
	var tindakans []Tindakan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}

	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&Tindakan{})

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if noRm != "" {
		query = query.Where("no_rm = ?", noRm)
	}
	if kdInstalasi > 0 {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}
	if kdUnitLayanan > 0 {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if tglCreated != "" {
		query = query.Where("tgl_created = ?", tglCreated)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("tgl_created desc").
		Limit(limit).
		Offset(offset).
		Find(&tindakans).Error

	if err != nil {
		return nil, 0, err
	}

	for i := range tindakans {
		var tindakanBersama []TindakanBersama
		if err := s.db.Where("id_tindakan = ?", tindakans[i].ID).Find(&tindakanBersama).Error; err != nil {
			return nil, 0, err
		}
		tindakans[i].TindakanBersama = tindakanBersama
	}

	return tindakans, totalRow, nil
}

func (s *tindakanService) CreateTindakan(input TindakanCreate) (*Tindakan, error) {
	now := time.Now()

	if input.KdTindakan == 0 {
		return nil, fmt.Errorf("kd tindakan tidak boleh kosong")
	}

	var existingTindakan Tindakan
	err := s.db.Where("no_registrasi = ? AND kd_tindakan = ? AND tanggal_tindakan = ? AND jam_layanan = ?",
		input.NoRegistrasi, input.KdTindakan, input.TanggalTindakan, input.JamLayanan).
		First(&existingTindakan).Error

	if err == nil {
		return nil, fmt.Errorf("tindakan %s dengan no registrasi %s, tanggal tindakan %s, dan jam tindakan %s sudah ada",
			input.DeskripsiTindakan, input.NoRegistrasi, input.TanggalTindakan, input.JamLayanan)
	} else if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("gagal melakukan validasi duplikasi: %v", err)
	}

	tindakan := &Tindakan{
		ID:                now.Format("20060102150405"),
		KdInstalasi:       input.KdInstalasi,
		NamaInstalasi:     input.NamaInstalasi,
		NoRegistrasi:      input.NoRegistrasi,
		NoRm:              input.NoRm,
		NamaPasien:        input.NamaPasien,
		KdUnitLayanan:     input.KdUnitLayanan,
		UnitLayanan:       input.UnitLayanan,
		TipePetugas:       input.TipePetugas,
		KdPetugasMedis:    input.KdPetugasMedis,
		NamaPetugasMedis:  input.NamaPetugasMedis,
		KdTindakan:        input.KdTindakan,
		DeskripsiTindakan: input.DeskripsiTindakan,
		Nominal:           input.Nominal,
		StandarPelayanan:  input.StandarPelayanan,
		Kelas:             input.Kelas,
		TanggalTindakan:   input.TanggalTindakan,
		JamLayanan:        input.JamLayanan,
		DukunganAnestesi:  input.DukunganAnestesi,
		CaraBayar:         input.CaraBayar,
		TglCreated:        now.Format("02-01-2006"),
		TglLatestModified: now.Format("02-01-2006"),
	}

	if err := s.db.Create(tindakan).Error; err != nil {
		return nil, err
	}

	return tindakan, nil
}

func (s *tindakanService) UpdateTindakan(input TindakanEdit) (*Tindakan, error) {
	now := time.Now()

	// if input.CaraBayar == "" {
	// 	return nil, fmt.Errorf("cara bayar tidak boleh kosong")
	// }

	if input.KdTindakan == 0 {
		return nil, fmt.Errorf("kd tindakan tidak boleh kosong")
	}

	var existingTindakan Tindakan
	err := s.db.Where("no_registrasi = ? AND kd_tindakan = ? AND tanggal_tindakan = ? AND jam_layanan = ? AND id != ?",
		input.NoRegistrasi, input.KdTindakan, input.TanggalTindakan, input.JamLayanan, input.ID).
		First(&existingTindakan).Error

	if err == nil {
		return nil, fmt.Errorf("tindakan dengan no_registrasi %s, kd_tindakan %d, tanggal_tindakan %s, dan jam_layanan %s sudah ada",
			input.NoRegistrasi, input.KdTindakan, input.TanggalTindakan, input.JamLayanan)
	} else if err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("gagal melakukan validasi duplikasi: %v", err)
	}

	updates := map[string]interface{}{
		"kd_instalasi":        input.KdInstalasi,
		"nama_instalasi":      input.NamaInstalasi,
		"no_registrasi":       input.NoRegistrasi,
		"no_rm":               input.NoRm,
		"nama_pasien":         input.NamaPasien,
		"kd_unit_layanan":     input.KdUnitLayanan,
		"unit_layanan":        input.UnitLayanan,
		"tipe_petugas":        input.TipePetugas,
		"kd_petugas_medis":    input.KdPetugasMedis,
		"nama_petugas_medis":  input.NamaPetugasMedis,
		"kd_tindakan":         input.KdTindakan,
		"deskripsi_tindakan":  input.DeskripsiTindakan,
		"nominal":             input.Nominal,
		"standar_pelayanan":   input.StandarPelayanan,
		"kelas":               input.Kelas,
		"tanggal_tindakan":    input.TanggalTindakan,
		"jam_layanan":         input.JamLayanan,
		"dukungan_anestesi":   input.DukunganAnestesi,
		"cara_bayar":          input.CaraBayar,
		"tgl_latest_modified": now.Format("02-01-2006"),
	}

	var tindakan Tindakan
	if err := s.db.Model(&Tindakan{}).Where("id = ?", input.ID).Updates(updates).First(&tindakan).Error; err != nil {
		return nil, err
	}

	return &tindakan, nil
}

func (s *tindakanService) DeleteTindakan(id string) error {
	return s.db.Delete(&Tindakan{}, "id = ?", id).Error
}

func (s *tindakanService) SendByNoReg(noReg string) error {
	var tindakans []Tindakan
	if err := s.db.Where("no_registrasi = ?", noReg).Find(&tindakans).Error; err != nil {
		return err
	}

	uniquePetugas := make(map[string]bool)
	var payloads []map[string]interface{}
	formattedDate := time.Now().Format("02-01-2006")

	for _, tindakan := range tindakans {
		key := fmt.Sprintf("%s-%d-%s", tindakan.TipePetugas, tindakan.KdPetugasMedis, tindakan.NoRegistrasi)
		if uniquePetugas[key] {
			continue
		}
		uniquePetugas[key] = true
		tipeBilling := "tindakan"
		payload := map[string]interface{}{
			"kd_instalasi":       tindakan.KdInstalasi,
			"no_registrasi":      tindakan.NoRegistrasi,
			"kd_unit_layanan":    tindakan.KdUnitLayanan,
			"unit_layanan":       tindakan.UnitLayanan,
			"tipe_petugas":       tindakan.TipePetugas,
			"kd_petugas_medis":   tindakan.KdPetugasMedis,
			"nama_petugas_medis": tindakan.NamaPetugasMedis,
			"tipe_billing":       tipeBilling,
		}
		payloads = append(payloads, payload)

		s.db.Model(&tindakan).Updates(map[string]interface{}{
			"rm_published":        formattedDate,
			"tgl_latest_modified": formattedDate,
		})
	}

	if len(payloads) == 0 {
		return nil
	}

	dataJson, err := json.Marshal(payloads)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %w", err)
	}

	if _, err := s.nc.Request("erm.tindakan.selesai", dataJson, 500*time.Millisecond); err != nil {
		return fmt.Errorf("gagal publish data ke NATS : %w", err)
	}

	log.Printf("Berhasil publish %d tindakan untuk no reg: %s", len(payloads), noReg)
	return nil
}

func (s *tindakanService) GetTindakanByParameter(tipePetugas string, kdUnitLayanan, kdPetugasMedis int64, noRegistrasi, kdInstalasi string, limit, offset, page int) ([]Tindakan, int64, error) {
	var tindakans []Tindakan
	var totalRow int64

	if limit <= 0 {
		limit = 10
	}
	if page > 0 {
		offset = (page-1)*limit + offset
	}

	query := s.db.Model(&Tindakan{})

	if tipePetugas != "" {
		query = query.Where("tipe_petugas = ?", tipePetugas)
	}
	if kdUnitLayanan > 0 {
		query = query.Where("kd_unit_layanan = ?", kdUnitLayanan)
	}
	if kdPetugasMedis > 0 {
		query = query.Where("kd_petugas_medis = ?", kdPetugasMedis)
	}
	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}
	if kdInstalasi != "" {
		query = query.Where("kd_instalasi = ?", kdInstalasi)
	}

	if err := query.Count(&totalRow).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("tgl_created desc").
		Limit(limit).
		Offset(offset).
		Find(&tindakans).Error

	if err != nil {
		return nil, 0, err
	}

	return tindakans, totalRow, nil
}

func (s *tindakanService) SendToKasirByNoReg(noReg string) error {
	var tindakans []Tindakan
	if err := s.db.Where("no_registrasi = ?", noReg).Find(&tindakans).Error; err != nil {
		return err
	}
	tipeBilling := "tindakan"
	var payloads []map[string]interface{}
	for _, tindakan := range tindakans {
		payload := map[string]interface{}{
			"id":                 tindakan.ID,
			"kd_instalasi":       tindakan.KdInstalasi,
			"nama_instalasi":     tindakan.NamaInstalasi,
			"no_registrasi":      tindakan.NoRegistrasi,
			"no_rm":              tindakan.NoRm,
			"nama_pasien":        tindakan.NamaPasien,
			"kd_unit_layanan":    tindakan.KdUnitLayanan,
			"unit_layanan":       tindakan.UnitLayanan,
			"tipe_petugas":       tindakan.TipePetugas,
			"kd_petugas_medis":   tindakan.KdPetugasMedis,
			"nama_petugas_medis": tindakan.NamaPetugasMedis,
			"kd_tindakan":        tindakan.KdTindakan,
			"deskripsi_tindakan": tindakan.DeskripsiTindakan,
			"kelas":              tindakan.Kelas,
			"standar_pelayanan":  tindakan.StandarPelayanan,
			"nominal":            tindakan.Nominal,
			"tanggal_tindakan":   tindakan.TanggalTindakan,
			"tipe_billing":       tipeBilling,
			"dukungan_anestesi":  tindakan.DukunganAnestesi,
		}
		payloads = append(payloads, payload)

		s.db.Model(&tindakan).Updates(map[string]interface{}{
			"status_kasir": "terkirim",
		})
	}

	if len(payloads) == 0 {
		return nil
	}

	dataJson, err := json.Marshal(payloads)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %w", err)
	}

	if _, err := s.nc.Request("kasir.tindakan.selesai", dataJson, 500*time.Millisecond); err != nil {
		return fmt.Errorf("gagal publish data ke NATS: %w", err)
	}

	log.Printf("Berhasil publish %d tindakan ke kasir untuk no reg: %s", len(payloads), noReg)
	return nil
}

func (s *tindakanService) CreateTindakanBersama(input TindakanBersamaCreate) (*TindakanBersama, error) {
	now := time.Now()

	tindakanBersama := &TindakanBersama{
		ID:               now.Format("20060102150405"),
		IdTindakan:       input.IdTindakan,
		TipePetugasMedis: input.TipePetugasMedis,
		KdPetugasMedis:   input.KdPetugasMedis,
		NamaPetugasMedis: input.NamaPetugasMedis,
	}

	if err := s.db.Create(tindakanBersama).Error; err != nil {
		return nil, err
	}

	return tindakanBersama, nil
}

func (s *tindakanService) HapusTindakanBersama(id string) error {
	// Validate input
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	// Check if record exists first
	var tindakanBersama TindakanBersama
	if err := s.db.Where("id = ?", id).First(&tindakanBersama).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("tindakan bersama dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari tindakan bersama: %w", err)
	}

	// Begin transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Delete the record within transaction
	if err := tx.Delete(&TindakanBersama{}, "id = ?", id).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus tindakan bersama: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	return nil
}

func (s *tindakanService) GetlistByIdTindakanBersama(id string) ([]TindakanBersama, error) {
	var tindakanBersama []TindakanBersama
	err := s.db.Where("id_tindakan = ?", id).Find(&tindakanBersama).Error
	if err != nil {
		return nil, err
	}

	return tindakanBersama, nil
}

func (s *tindakanService) CreateTindakanAsuhanKeperawatan(input TindakanAsuhanKeperawatanCreate) (*TindakanAsuhanKeperawatan, error) {
	now := time.Now()

	// Create the main tindakan
	tindakan := &Tindakan{
		ID:                now.Format("20060102150405"),
		KdInstalasi:       input.Tindakan[0].KdInstalasi,
		NamaInstalasi:     input.Tindakan[0].NamaInstalasi,
		NoRegistrasi:      input.Tindakan[0].NoRegistrasi,
		NoRm:              input.Tindakan[0].NoRm,
		NamaPasien:        input.Tindakan[0].NamaPasien,
		KdUnitLayanan:     input.Tindakan[0].KdUnitLayanan,
		UnitLayanan:       input.Tindakan[0].UnitLayanan,
		TipePetugas:       input.Tindakan[0].TipePetugas,
		KdPetugasMedis:    input.Tindakan[0].KdPetugasMedis,
		NamaPetugasMedis:  input.Tindakan[0].NamaPetugasMedis,
		KdTindakan:        input.Tindakan[0].KdTindakan,
		DeskripsiTindakan: input.Tindakan[0].DeskripsiTindakan,
		Kelas:             input.Tindakan[0].Kelas,
		StandarPelayanan:  input.Tindakan[0].StandarPelayanan,
		Nominal:           input.Tindakan[0].Nominal,
		TanggalTindakan:   input.Tindakan[0].TanggalTindakan,
		JamLayanan:        input.Tindakan[0].JamLayanan,
		DukunganAnestesi:  input.Tindakan[0].DukunganAnestesi,
		TglCreated:        now.Format("02-01-2006"),
		TglLatestModified: now.Format("02-01-2006"),
	}

	// Begin transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Create(tindakan).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("gagal membuat tindakan: %w", err)
	}

	var tindakanBersamaList []TindakanBersama
	for i, tb := range input.TindakanBersama {
		tindakanBersama := &TindakanBersama{
			ID:               now.Format("20060102150405") + fmt.Sprintf("%03d", i),
			IdTindakan:       tindakan.ID,
			TipePetugasMedis: tb.TipePetugasMedis,
			KdPetugasMedis:   tb.KdPetugasMedis,
			NamaPetugasMedis: tb.NamaPetugasMedis,
		}

		if err := tx.Create(tindakanBersama).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("gagal membuat tindakan bersama: %w", err)
		}

		tindakanBersamaList = append(tindakanBersamaList, *tindakanBersama)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("gagal menyimpan perubahan: %w", err)
	}

	result := &TindakanAsuhanKeperawatan{
		Tindakan:        *tindakan,
		TindakanBersama: tindakanBersamaList,
	}

	return result, nil
}

func (s *tindakanService) GetLaporanTindakan(bulan, tahun string, kdUnitLayanan int64) (*LaporanTindakanResponse, error) {
	bulanMap := map[string]string{
		"Januari": "01", "Februari": "02", "Maret": "03", "April": "04",
		"Mei": "05", "Juni": "06", "Juli": "07", "Agustus": "08",
		"September": "09", "Oktober": "10", "November": "11", "Desember": "12",
	}

	bulanAngka, exists := bulanMap[bulan]
	if !exists {
		return nil, fmt.Errorf("nama bulan tidak valid: %s", bulan)
	}

	query := `
		SELECT 
			t.kd_tindakan,
			t.deskripsi_tindakan,
			COUNT(CASE WHEN ap.jenis_kelamin = 'Laki-laki' THEN 1 END) as pria,
			COUNT(CASE WHEN ap.jenis_kelamin = 'Perempuan' THEN 1 END) as wanita,
			COUNT(CASE WHEN ap.jenis_kelamin = 'Laki-laki' THEN 1 END) + 
			COUNT(CASE WHEN ap.jenis_kelamin = 'Perempuan' THEN 1 END) as jumlah
		FROM erm.tindakan t
		INNER JOIN erm.all_pasien ap ON t.no_registrasi = ap.no_registrasi
		WHERE t.tgl_created LIKE $1
		AND t.kd_unit_layanan = $2
		AND ap.jenis_kelamin IN ('Laki-laki', 'Perempuan')
		GROUP BY t.kd_tindakan, t.deskripsi_tindakan
		ORDER BY jumlah DESC, t.kd_tindakan
	`

	likeFilter := fmt.Sprintf("%%-%s-%s", bulanAngka, tahun)

	log.Printf("Query laporan tindakan: %s", query)
	log.Printf("Parameter: likeFilter=%s, kdUnitLayanan=%d", likeFilter, kdUnitLayanan)

	rows, err := s.db.Raw(query, likeFilter, kdUnitLayanan).Rows()
	if err != nil {
		return nil, fmt.Errorf("gagal menjalankan query: %w", err)
	}
	defer rows.Close()

	var data []LaporanTindakanData
	totalKunjungan := 0

	for rows.Next() {
		var item LaporanTindakanData
		var pria, wanita int

		err := rows.Scan(
			&item.KdTindakan,
			&item.Tindakan,
			&pria,
			&wanita,
			&item.Jumlah,
		)
		if err != nil {
			return nil, fmt.Errorf("gagal scan data: %w", err)
		}

		item.JenisKelamin = JenisKelaminData{
			Pria:   pria,
			Wanita: wanita,
		}

		data = append(data, item)
		totalKunjungan += item.Jumlah
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error saat iterasi rows: %w", err)
	}

	if data == nil {
		data = []LaporanTindakanData{}
	}

	response := &LaporanTindakanResponse{
		Bulan:          bulan,
		Tahun:          tahun,
		TotalKunjungan: totalKunjungan,
		Data:           data,
	}

	return response, nil
}
