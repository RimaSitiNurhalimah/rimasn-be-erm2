package permintaan_makanan

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PermintaanMakananService interface {
	Create(data *PermintaanMakananCreate) (*PermintaanMakanan, error)
	Update(nomorOrder string, data *PermintaanMakananUpdate) (*PermintaanMakanan, error)
	Delete(nomorOrder string) error
	GetList(limit, offset, page int, ruangRawat string, search string, kdpetugasmedis int64, statusOrder string) ([]PermintaanMakanan, int64, error)
	GetByNomorOrder(nomorOrder string, kdPetugasMedis int64) (*PermintaanMakananResponse, error)
	GetByRuangRawat(ruangRawat string) ([]PermintaanMakanan, error)
	CreatePasien(data *PasienPermintaanGiziCreate) (*PasienPermintaanGizi, error)
	UpdatePasien(id string, data *PasienPermintaanGiziUpdate) (*PasienPermintaanGizi, error)
	DeletePasien(nomorOrder string) error
	GetListPasien(limit, offset, page int, noRM string, noRegistrasi string, search string) ([]PasienPermintaanGizi, int64, error)
	GetPasienByID(id string) (*PasienPermintaanGizi, error)
	GetPasienByNomorOrder(nomorOrder string) (*PasienPermintaanGizi, error)
	GetPasienByNoRM(noRM string) ([]PasienPermintaanGizi, error)
	GetPasienByNoRegistrasi(noRegistrasi string) ([]PasienPermintaanGizi, error)
	GetListWithPasien(limit, offset, page int, ruangRawat string, search string, kdpetugasmedis int64, noRegistrasi string) ([]PermintaanMakananWithPasien, int64, error)
	PublishPermintaanMakanan(nomorOrder string) error
	UpdateDiterimaAdm(nomorOrder, diterimaAdm string) error
	UpdateSelesaiAdm(nomorOrder, selesaiAdm string) error
	UpdateCeklisAdm(id string, ceklisAdm bool) error
	UpdateCeklisAlatMakanGizi(id string, ceklisAlatMakan bool) error
	UpdateStatusPengembalian(nomorOrder, statusPengembalianAlat, pengembalianAlat string) error
}

type permintaanMakananService struct {
	db *gorm.DB
	nc *nats.Conn
}

func NewPermintaanMakananService(db *gorm.DB, nc *nats.Conn) PermintaanMakananService {
	return &permintaanMakananService{
		db: db,
		nc: nc,
	}
}

func (s *permintaanMakananService) Create(input *PermintaanMakananCreate) (*PermintaanMakanan, error) {
	now := time.Now()
	if input.Tanggal == "" {
		return nil, fmt.Errorf("tanggal tidak boleh kosong")
	}
	if input.RuangRawat == "" {
		return nil, fmt.Errorf("ruang rawat tidak boleh kosong")
	}
	if input.Kapasitas <= 0 {
		return nil, fmt.Errorf("kapasitas harus lebih dari 0")
	}

	nomorOrder := now.Format("20060102150405")

	permintaan := &PermintaanMakanan{
		NomorOrder:       nomorOrder,
		Tanggal:          input.Tanggal,
		KDRuangRawat:     input.KDRuangRawat,
		RuangRawat:       input.RuangRawat,
		Kapasitas:        input.Kapasitas,
		TanggalCetak:     input.TanggalCetak,
		KDPetugasMedis:   input.KDPetugasMedis,
		TipePetugasMedis: input.TipePetugasMedis,
		NamaPetugasMedis: input.TipePetugasMedis,
		SesiMakan:        input.SesiMakan,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.db.Create(permintaan).Error; err != nil {
		return nil, err
	}

	return permintaan, nil
}

func (s *permintaanMakananService) Update(nomorOrder string, input *PermintaanMakananUpdate) (*PermintaanMakanan, error) {
	var permintaan PermintaanMakanan

	if err := s.db.First(&permintaan, "nomor_order = ?", nomorOrder).Error; err != nil {
		return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
	}

	permintaan.Tanggal = input.Tanggal
	permintaan.KDRuangRawat = input.KDRuangRawat
	permintaan.RuangRawat = input.RuangRawat
	permintaan.Kapasitas = input.Kapasitas
	permintaan.TanggalCetak = input.TanggalCetak
	permintaan.KDPetugasMedis = input.KDPetugasMedis
	permintaan.NamaPetugasMedis = input.NamaPetugasMedis
	permintaan.TipePetugasMedis = input.TipePetugasMedis
	permintaan.SesiMakan = input.SesiMakan
	permintaan.UpdatedAt = time.Now()

	if err := s.db.Save(&permintaan).Error; err != nil {
		return nil, err
	}

	return &permintaan, nil
}

func (s *permintaanMakananService) Delete(nomorOrder string) error {
	if nomorOrder == "" {
		return fmt.Errorf("nomor order tidak boleh kosong")
	}

	var existingData PermintaanMakanan
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan nomor order %s tidak ditemukan", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	if err := tx.Where("nomor_order = ?", nomorOrder).Delete(&PermintaanMakanan{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData PermintaanMakanan
	if err := tx.Where("nomor_order = ?", nomorOrder).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *permintaanMakananService) GetList(limit, offset, page int, ruangRawat string, search string, kdPetugasMedis int64, statusOrder string) ([]PermintaanMakanan, int64, error) {
	var permintaan []PermintaanMakanan
	var total int64

	query := s.db.Model(&PermintaanMakanan{})

	if ruangRawat != "" {
		query = query.Where("ruang_rawat = ?", ruangRawat)
	}

	if statusOrder != "" {
		query = query.Where("status_order_adm = ?", statusOrder)
	} else {
		query = query.Where("status_order_adm != ?", "selesai")
	}

	if kdPetugasMedis != 0 {
		query = query.Where("kd_petugas_medis = ?", kdPetugasMedis)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nomor_order) LIKE ? OR LOWER(ruang_rawat) LIKE ? OR LOWER(tanggal) LIKE ? OR LOWER(tanggal_cetak) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&permintaan).Error; err != nil {
		return nil, 0, err
	}

	return permintaan, total, nil
}

func (s *permintaanMakananService) GetByNomorOrder(nomorOrder string, kdPetugasMedis int64) (*PermintaanMakananResponse, error) {
	// Get permintaan makanan
	if kdPetugasMedis != 0 {
		s.db = s.db.Where("kd_petugas_medis = ?", kdPetugasMedis)
	}
	var permintaan PermintaanMakanan
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&permintaan).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data permintaan makanan dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
		}
		return nil, fmt.Errorf("data permintaan makanan dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
	}

	// Get data pasien berdasarkan nomor order yang sama
	var pasien []PasienPermintaanGizi
	if err := s.db.Where("nomor_order = ?", nomorOrder).Find(&pasien).Error; err != nil {
		return nil, fmt.Errorf("gagal mengambil data pasien: %w", err)
	}

	// Combine data
	response := &PermintaanMakananResponse{
		NomorOrder:           permintaan.NomorOrder,
		Tanggal:              permintaan.Tanggal,
		RuangRawat:           permintaan.RuangRawat,
		Kapasitas:            permintaan.Kapasitas,
		TanggalCetak:         permintaan.TanggalCetak,
		KDPetugasMedis:       permintaan.KDPetugasMedis,
		NamaPetugasMedis:     permintaan.NamaPetugasMedis,
		TipePetugasMedis:     permintaan.TipePetugasMedis,
		KirimKeGizi:          permintaan.KirimKeGizi,
		StatusOrder:          permintaan.StatusOrder,
		DiterimaInstalasi:    permintaan.DiterimaInstalasi,
		SelesaiInstalasi:     permintaan.SelesaiInstalasi,
		DiterimaAdm:          permintaan.DiterimaAdm,
		SelesaiAdm:           permintaan.SelesaiAdm,
		StatusOrderAdm:       permintaan.StatusOrderAdm,
		SesiMakan:            permintaan.SesiMakan,
		PasienPermintaanGizi: pasien,
	}

	return response, nil
}

func (s *permintaanMakananService) GetByRuangRawat(ruangRawat string) ([]PermintaanMakanan, error) {
	var permintaan []PermintaanMakanan
	if err := s.db.Where("ruang_rawat = ?", ruangRawat).Find(&permintaan).Error; err != nil {
		return nil, fmt.Errorf("data dengan ruang rawat %s tidak ditemukan: %w", ruangRawat, err)
	}
	return permintaan, nil
}

// Pasien Permintaan Gizi Service Implementation
func (s *permintaanMakananService) CreatePasien(input *PasienPermintaanGiziCreate) (*PasienPermintaanGizi, error) {
	now := time.Now()
	if input.NomorOrder == "" {
		return nil, fmt.Errorf("nomor order tidak boleh kosong")
	}
	if input.NamaPasien == "" {
		return nil, fmt.Errorf("nama pasien tidak boleh kosong")
	}
	if input.NoRegistrasi == "" {
		return nil, fmt.Errorf("no registrasi tidak boleh kosong")
	}
	if input.NoRM == "" {
		return nil, fmt.Errorf("no rm tidak boleh kosong")
	}
	if input.Kelas == "" {
		return nil, fmt.Errorf("kelas tidak boleh kosong")
	}
	if input.JenisMakanan == "" {
		return nil, fmt.Errorf("jenis makanan tidak boleh kosong")
	}

	pasien := &PasienPermintaanGizi{
		ID:                   now.Format("20060102150405"),
		NomorOrder:           input.NomorOrder,
		NamaPasien:           input.NamaPasien,
		NoRegistrasi:         input.NoRegistrasi,
		NoRM:                 input.NoRM,
		Umur:                 input.Umur,
		Kelas:                input.Kelas,
		JenisMakanan:         input.JenisMakanan,
		TKTP:                 input.TKTP,
		DietKhusus:           input.DietKhusus,
		Keterangan:           input.Keterangan,
		SkorSkriningLanjutan: input.SkorSkriningLanjutan,
		InterpretasiSkor:     input.InterpretasiSkor,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.db.Create(pasien).Error; err != nil {
		return nil, err
	}

	return pasien, nil
}

func (s *permintaanMakananService) UpdatePasien(id string, input *PasienPermintaanGiziUpdate) (*PasienPermintaanGizi, error) {
	var pasien PasienPermintaanGizi

	if err := s.db.First(&pasien, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("data dengan id %s tidak ditemukan: %w", id, err)
	}

	pasien.NamaPasien = input.NamaPasien
	pasien.NoRegistrasi = input.NoRegistrasi
	pasien.NoRM = input.NoRM
	pasien.Umur = input.Umur
	pasien.Kelas = input.Kelas
	pasien.JenisMakanan = input.JenisMakanan
	pasien.TKTP = input.TKTP
	pasien.DietKhusus = input.DietKhusus
	pasien.Keterangan = input.Keterangan
	pasien.SkorSkriningLanjutan = input.SkorSkriningLanjutan
	pasien.InterpretasiSkor = input.InterpretasiSkor
	pasien.UpdatedAt = time.Now()

	if err := s.db.Save(&pasien).Error; err != nil {
		return nil, err
	}

	return &pasien, nil
}

func (s *permintaanMakananService) DeletePasien(id string) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	var existingData PasienPermintaanGizi
	if err := s.db.Where("id = ?", id).First(&existingData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("data dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mencari data: %w", err)
	}

	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("gagal memulai transaction: %w", tx.Error)
	}

	if err := tx.Where("id = ?", id).Delete(&PasienPermintaanGizi{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("gagal menghapus data: %w", err)
	}

	var checkData PasienPermintaanGizi
	if err := tx.Where("id = ?", id).First(&checkData).Error; err == nil {
		tx.Rollback()
		return fmt.Errorf("data masih ada setelah penghapusan")
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("gagal commit transaction: %w", err)
	}

	return nil
}

func (s *permintaanMakananService) GetListPasien(limit, offset, page int, noRM string, noRegistrasi string, search string) ([]PasienPermintaanGizi, int64, error) {
	var pasien []PasienPermintaanGizi
	var total int64

	query := s.db.Model(&PasienPermintaanGizi{})

	if noRM != "" {
		query = query.Where("no_rm = ?", noRM)
	}

	if noRegistrasi != "" {
		query = query.Where("no_registrasi = ?", noRegistrasi)
	}

	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nomor_order) LIKE ? OR LOWER(nama_pasien) LIKE ? OR LOWER(no_registrasi) LIKE ? OR LOWER(no_rm) LIKE ? OR LOWER(kelas) LIKE ? OR LOWER(jenis_makanan) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&pasien).Error; err != nil {
		return nil, 0, err
	}

	return pasien, total, nil
}

func (s *permintaanMakananService) GetPasienByID(id string) (*PasienPermintaanGizi, error) {
	if id == "" {
		return nil, fmt.Errorf("id tidak boleh kosong")
	}

	var pasien PasienPermintaanGizi
	if err := s.db.Where("id = ?", id).First(&pasien).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("data pasien dengan id %s tidak ditemukan", id)
		}
		return nil, fmt.Errorf("gagal mengambil data pasien: %w", err)
	}

	return &pasien, nil
}

func (s *permintaanMakananService) GetPasienByNomorOrder(nomorOrder string) (*PasienPermintaanGizi, error) {
	var pasien PasienPermintaanGizi
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&pasien).Error; err != nil {
		return nil, fmt.Errorf("data dengan nomor order %s tidak ditemukan: %w", nomorOrder, err)
	}
	return &pasien, nil
}

func (s *permintaanMakananService) GetPasienByNoRM(noRM string) ([]PasienPermintaanGizi, error) {
	var pasien []PasienPermintaanGizi
	if err := s.db.Where("no_rm = ?", noRM).Find(&pasien).Error; err != nil {
		return nil, fmt.Errorf("data dengan no rm %s tidak ditemukan: %w", noRM, err)
	}
	return pasien, nil
}

func (s *permintaanMakananService) GetPasienByNoRegistrasi(noRegistrasi string) ([]PasienPermintaanGizi, error) {
	var pasien []PasienPermintaanGizi
	if err := s.db.Where("no_registrasi = ?", noRegistrasi).Find(&pasien).Error; err != nil {
		return nil, fmt.Errorf("data dengan no registrasi %s tidak ditemukan: %w", noRegistrasi, err)
	}
	return pasien, nil
}

func (s *permintaanMakananService) GetListWithPasien(limit, offset, page int, ruangRawat string, search string, kdpetugasmedis int64, noRegistrasi string) ([]PermintaanMakananWithPasien, int64, error) {
	var orders []PermintaanMakanan
	var total int64

	// Build query untuk order makanan
	query := s.db.Model(&PermintaanMakanan{})

	if ruangRawat != "" {
		query = query.Where("ruang_rawat = ?", ruangRawat)
	}
	if kdpetugasmedis > 0 {
		query = query.Where("kd_petugas_medis = ?", kdpetugasmedis)
	}
	if search != "" {
		searchLower := strings.ToLower(search)
		query = query.Where("LOWER(nomor_order) LIKE ? OR LOWER(ruang_rawat) LIKE ? OR LOWER(nama_petugas_medis) LIKE ?",
			"%"+searchLower+"%", "%"+searchLower+"%", "%"+searchLower+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get orders
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	// Build response dengan data pasien
	var result []PermintaanMakananWithPasien
	for _, order := range orders {
		// Get data pasien untuk setiap order
		var pasien []PasienPermintaanGizi
		pasienQuery := s.db.Model(&PasienPermintaanGizi{}).Where("nomor_order = ?", order.NomorOrder)

		// Jika ada filter no_registrasi, tambahkan filter
		if noRegistrasi != "" {
			pasienQuery = pasienQuery.Where("no_registrasi = ?", noRegistrasi)
		}

		if err := pasienQuery.Find(&pasien).Error; err != nil {
			// Jika error, tetap return order tapi tanpa data pasien
			pasien = []PasienPermintaanGizi{}
		}

		// Hanya include order yang memiliki data pasien jika ada filter no_registrasi
		if noRegistrasi != "" && len(pasien) == 0 {
			continue
		}

		result = append(result, PermintaanMakananWithPasien{
			NomorOrder:        order.NomorOrder,
			Tanggal:           order.Tanggal,
			KDRuangRawat:      order.KDRuangRawat,
			RuangRawat:        order.RuangRawat,
			Kapasitas:         order.Kapasitas,
			TanggalCetak:      order.TanggalCetak,
			KDPetugasMedis:    order.KDPetugasMedis,
			NamaPetugasMedis:  order.NamaPetugasMedis,
			TipePetugasMedis:  order.TipePetugasMedis,
			KirimKeGizi:       order.KirimKeGizi,
			StatusOrder:       order.StatusOrder,
			DiterimaInstalasi: order.DiterimaInstalasi,
			SelesaiInstalasi:  order.SelesaiInstalasi,
			DiterimaAdm:       order.DiterimaAdm,
			SelesaiAdm:        order.SelesaiAdm,
			StatusOrderAdm:    order.StatusOrderAdm,
			SesiMakan:         order.SesiMakan,
			DataPasien:        pasien,
		})
	}

	return result, total, nil
}

func (s *permintaanMakananService) PublishPermintaanMakanan(nomorOrder string) error {
	var permintaanMakanan PermintaanMakanan
	var dataPasien []PasienPermintaanGizi

	// Get permintaan makanan data
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&permintaanMakanan).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("nomor order tidak ditemukan: %s", nomorOrder)
		}
		return fmt.Errorf("gagal mencari data di database: %v", err)
	}

	// Get data pasien berdasarkan nomor order
	if err := s.db.Where("nomor_order = ?", nomorOrder).Find(&dataPasien).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data pasien: %v", err)
	}

	// Validasi: Harus ada data pasien minimal 1
	if len(dataPasien) == 0 {
		return fmt.Errorf("tidak dapat mengirim permintaan makanan ke gizi karena tidak ada data pasien untuk nomor order %s", nomorOrder)
	}

	// Validasi: Pastikan data pasien memiliki field yang diperlukan
	for i, pasien := range dataPasien {
		if pasien.NamaPasien == "" {
			return fmt.Errorf("data pasien ke-%d tidak memiliki nama pasien", i+1)
		}
		if pasien.NoRegistrasi == "" {
			return fmt.Errorf("data pasien ke-%d tidak memiliki nomor registrasi", i+1)
		}
		if pasien.NoRM == "" {
			return fmt.Errorf("data pasien ke-%d tidak memiliki nomor RM", i+1)
		}
	}

	now := time.Now()
	formattedTime := now.Format("02-01-2006 15:04:05")

	// Update status order
	queryU := `UPDATE erm.permintaan_makanan
		SET kirim_ke_gizi = ?,
			status_order = ?
		WHERE nomor_order = ?`

	if err := s.db.Exec(queryU,
		formattedTime,
		"Terkirim ke gizi",
		nomorOrder).Error; err != nil {
		return fmt.Errorf("gagal update status KirimKeGizi permintaan makanan: %v", err)
	}

	// Get updated data
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&permintaanMakanan).Error; err != nil {
		return fmt.Errorf("gagal mendapatkan data permintaan yang diupdate: %v", err)
	}

	// Create payload
	payload := PayloadPermintaanMakanan{
		PermintaanMakanan: permintaanMakanan,
		DataPasien:        dataPasien,
	}

	// Convert to JSON
	dataJson, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("gagal mengkonversi data ke JSON: %v", err)
	}

	fmt.Println("Data JSON yang akan dikirim:", string(dataJson))

	// Send to NATS
	if _, err := s.nc.Request("terima.permintaan.gizi", dataJson, 5*time.Second); err != nil {
		return fmt.Errorf("gagal publish ke NATS: %v", err)
	}

	return nil
}

func (s *permintaanMakananService) UpdateDiterimaAdm(nomorOrder, diterimaAdm string) error {
	if nomorOrder == "" {
		return fmt.Errorf("nomor order tidak boleh kosong")
	}
	if diterimaAdm == "" {
		return fmt.Errorf("diterima adm tidak boleh kosong")
	}

	result := s.db.Model(&PermintaanMakanan{}).
		Where("nomor_order = ?", nomorOrder).
		Updates(map[string]interface{}{
			"diterima_adm":     diterimaAdm,
			"status_order_adm": "diterima",
		})

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate diterima adm: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("nomor order %s tidak ditemukan", nomorOrder)
	}

	s.publishUpdateStatusAdmGizi(nomorOrder)

	return nil
}

func (s *permintaanMakananService) publishUpdateStatusAdmGizi(nomorOrder string) {
	var permintaanMakanan PermintaanMakanan
	if err := s.db.Where("nomor_order = ?", nomorOrder).First(&permintaanMakanan).Error; err != nil {
		fmt.Printf("[NATS] Error fetching permintaan makanan: %v\n", err)
		return
	}

	var dataPasien []PasienPermintaanGizi
	if err := s.db.Where("nomor_order = ?", nomorOrder).Find(&dataPasien).Error; err != nil {
		fmt.Printf("[NATS] Error fetching data pasien: %v\n", err)
		return
	}

	payload := PayloadPermintaanMakanan{
		PermintaanMakanan: permintaanMakanan,
		DataPasien:        dataPasien,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("[NATS] Error marshaling payload: %v\n", err)
		return
	}

	if err := s.nc.Publish("update.status.adm.gizi", payloadJSON); err != nil {
		fmt.Printf("[NATS] Error publishing to NATS: %v\n", err)
		return
	}

	fmt.Printf("[NATS] Published update status adm gizi for nomor_order: %s\n", nomorOrder)
}

func (s *permintaanMakananService) UpdateSelesaiAdm(nomorOrder, selesaiAdm string) error {
	if nomorOrder == "" {
		return fmt.Errorf("nomor order tidak boleh kosong")
	}
	if selesaiAdm == "" {
		return fmt.Errorf("selesai adm tidak boleh kosong")
	}

	result := s.db.Model(&PermintaanMakanan{}).
		Where("nomor_order = ?", nomorOrder).
		Updates(map[string]interface{}{
			"selesai_adm":      selesaiAdm,
			"status_order_adm": "selesai",
		})

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate selesai adm: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("nomor order %s tidak ditemukan", nomorOrder)
	}

	s.publishUpdateStatusAdmGizi(nomorOrder)

	return nil
}

func (s *permintaanMakananService) UpdateCeklisAdm(id string, ceklisAdm bool) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	result := s.db.Model(&PasienPermintaanGizi{}).
		Where("id = ?", id).
		Update("ceklis_adm", ceklisAdm)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate ceklis adm: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("id %s tidak ditemukan", id)
	}

	var pasien PasienPermintaanGizi
	if err := s.db.Where("id = ?", id).First(&pasien).Error; err != nil {
		fmt.Printf("Error fetching pasien for NATS: %v\n", err)
		return nil
	}

	s.publishUpdateStatusAdmGizi(pasien.NomorOrder)

	return nil
}

func (s *permintaanMakananService) UpdateCeklisAlatMakanGizi(id string, ceklisAlatMakan bool) error {
	if id == "" {
		return fmt.Errorf("id tidak boleh kosong")
	}

	// Ambil data pasien untuk mendapatkan nomor_order
	var pasien PasienPermintaanGizi
	err := s.db.Where("id = ?", id).First(&pasien).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("pasien dengan id %s tidak ditemukan", id)
		}
		return fmt.Errorf("gagal mengambil data pasien: %v", err)
	}

	// Update ceklis_alat_makan
	result := s.db.Model(&PasienPermintaanGizi{}).
		Where("id = ?", id).
		Update("ceklis_alat_makan", ceklisAlatMakan)

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate ceklis alat makan: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("pasien dengan id %s tidak ditemukan", id)
	}

	s.publishUpdateStatusAdmGizi(pasien.NomorOrder)

	return nil
}

func (s *permintaanMakananService) UpdateStatusPengembalian(nomorOrder, statusPengembalianAlat, pengembalianAlat string) error {
	if nomorOrder == "" {
		return fmt.Errorf("nomor order tidak boleh kosong")
	}

	if pengembalianAlat == "" {
		return fmt.Errorf("pengembalian alat tidak boleh kosong")
	}
	result := s.db.Model(&PermintaanMakanan{}).
		Where("nomor_order = ?", nomorOrder).
		Updates(map[string]interface{}{
			"status_pengembalian_alat": "dikirim ke gizi",
			"pengembalian_alat":        pengembalianAlat,
		})

	if result.Error != nil {
		return fmt.Errorf("gagal mengupdate status pengembalian: %v", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("nomor order %s tidak ditemukan", nomorOrder)
	}

	s.publishUpdateStatusAdmGizi(nomorOrder)

	return nil
}
