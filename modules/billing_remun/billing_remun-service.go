package billingremun

import (
	"database/sql"
	"fmt"
)

type BillingRemunService struct {
	db *sql.DB
}

func NewBillingRemunService(db *sql.DB) *BillingRemunService {
	return &BillingRemunService{db: db}
}

// SendDataRemun mengirim data remunerasi berdasarkan nomor registrasi
func (s *BillingRemunService) SendDataRemun(noRegistrasi string) (interface{}, error) {
	// Cek apakah pasien memiliki SEP (untuk BPJS)
	hasSep, err := s.checkSepExists(noRegistrasi)
	if err != nil {
		return nil, fmt.Errorf("error checking SEP: %v", err)
	}

	// Cari data pasien di 7 tabel yang berbeda
	pasienData, err := s.findPasienData(noRegistrasi)
	if err != nil {
		return nil, fmt.Errorf("error finding patient data: %v", err)
	}

	if pasienData == nil {
		return nil, fmt.Errorf("patient data not found for registration number: %s", noRegistrasi)
	}

	// Ambil data tindakan dari berbagai dokter (dipisah per item)
	tindakanList, err := s.getTindakanDataList(noRegistrasi)
	if err != nil {
		return nil, fmt.Errorf("error getting tindakan data: %v", err)
	}

	// Buat response berdasarkan jenis pasien (BPJS atau Umum)
	if hasSep {
		return s.buildRemunBpjsTindakanList(pasienData, tindakanList), nil
	}

	return s.buildRemunUmumList(pasienData, tindakanList), nil
}

// checkSepExists mengecek apakah pasien memiliki SEP
func (s *BillingRemunService) checkSepExists(noRegistrasi string) (bool, error) {
	query := `
		SELECT COUNT(*) FROM (
			SELECT no_sep FROM pasien_rawat_jalan WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_rawat_inap WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_hemodialisa WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_kemoterapi WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_rehabilitasi_medis WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_radioterapi WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
			UNION ALL
			SELECT no_sep FROM pasien_igd WHERE no_registrasi = $1 AND no_sep IS NOT NULL AND no_sep != ''
		) as sep_data
	`

	var count int
	err := s.db.QueryRow(query, noRegistrasi).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// PasienData struct untuk menyimpan data pasien
type PasienData struct {
	NoRegistrasi      string
	UnitLayanan       string
	NoSep             string
	TanggalRegistrasi string
	NoRm              string
	NamaPasien        string
	CaraBayar         string
	Dpjp              string
}

// findPasienData mencari data pasien di 7 tabel
func (s *BillingRemunService) findPasienData(noRegistrasi string) (*PasienData, error) {
	query := `
		SELECT 
			no_registrasi,
			unit_layanan,
			COALESCE(no_sep, '') as no_sep,
			COALESCE(tanggal_registrasi, '') as tanggal_registrasi,
			COALESCE(no_rm, '') as no_rm,
			COALESCE(nama_pasien, '') as nama_pasien,
			COALESCE(cara_bayar, '') as cara_bayar,
			COALESCE(dpjp, '') as dpjp
		FROM (
			SELECT no_registrasi, 'Rawat Jalan' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_rawat_jalan WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'Rawat Inap' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_rawat_inap WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'Hemodialisa' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_hemodialisa WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'Kemoterapi' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_kemoterapi WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'Rehabilitasi Medis' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_rehabilitasi_medis WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'Radioterapi' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_radioterapi WHERE no_registrasi = $1
			UNION ALL
			SELECT no_registrasi, 'IGD' as unit_layanan, no_sep, tanggal_registrasi, no_rm, nama_pasien, cara_bayar, dpjp
			FROM pasien_igd WHERE no_registrasi = $1
		) as combined_data
		LIMIT 1
	`

	var data PasienData
	err := s.db.QueryRow(query, noRegistrasi).Scan(
		&data.NoRegistrasi,
		&data.UnitLayanan,
		&data.NoSep,
		&data.TanggalRegistrasi,
		&data.NoRm,
		&data.NamaPasien,
		&data.CaraBayar,
		&data.Dpjp,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &data, nil
}

// TindakanItem struct untuk setiap item tindakan
type TindakanItem struct {
	JenisTindakan     string
	DokterPengganti   *string
	DrLab             *string
	DrRadiologi       *string
	DrUtdrs           *string
	NamaPetugasMedis1 *string
	NamaPetugasMedis2 *string
	TipePetugas1      *string
	TipePetugas2      *string
	DeskripsiTindakan *string
	JasaSarana        *int64
	JasaPelayanan     *int64
	Jumlah            *int64
}

// getTindakanDataList mengambil data tindakan dari berbagai tabel (dipisah per item)
func (s *BillingRemunService) getTindakanDataList(noRegistrasi string) ([]TindakanItem, error) {
	var tindakanList []TindakanItem

	// Ambil data dari order_lab
	labItems, err := s.getLabTindakan(noRegistrasi)
	if err != nil {
		return nil, err
	}
	tindakanList = append(tindakanList, labItems...)

	// Ambil data dari order_radiologi
	radioItems, err := s.getRadiologiTindakan(noRegistrasi)
	if err != nil {
		return nil, err
	}
	tindakanList = append(tindakanList, radioItems...)

	// Ambil data dari order_transfusi_darah
	utdItems, err := s.getUtdTindakan(noRegistrasi)
	if err != nil {
		return nil, err
	}
	tindakanList = append(tindakanList, utdItems...)

	return tindakanList, nil
}

// getLabTindakan mengambil data tindakan lab
func (s *BillingRemunService) getLabTindakan(noRegistrasi string) ([]TindakanItem, error) {
	query := `
		SELECT 
			COALESCE(dokter_pengganti, '') as dokter_pengganti,
			COALESCE(dr_lab, '') as dr_lab,
			COALESCE(nama_petugas_medis1, '') as nama_petugas_medis1,
			COALESCE(nama_petugas_medis2, '') as nama_petugas_medis2,
			COALESCE(tipe_petugas1, '') as tipe_petugas1,
			COALESCE(tipe_petugas2, '') as tipe_petugas2,
			COALESCE(deskripsi_tindakan, '') as deskripsi_tindakan,
			COALESCE(jasa_sarana, 0) as jasa_sarana,
			COALESCE(jasa_pelayanan, 0) as jasa_pelayanan,
			COALESCE(jumlah, 0) as jumlah
		FROM order_lab 
		WHERE no_registrasi = $1
	`

	rows, err := s.db.Query(query, noRegistrasi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []TindakanItem
	for rows.Next() {
		var item TindakanItem
		var dokterPengganti, drLab, namaPetugas1, namaPetugas2, tipePetugas1, tipePetugas2, deskripsi string
		var jasaSarana, jasaPelayanan, jumlah int64

		err := rows.Scan(
			&dokterPengganti, &drLab, &namaPetugas1, &namaPetugas2, &tipePetugas1, &tipePetugas2, &deskripsi,
			&jasaSarana, &jasaPelayanan, &jumlah,
		)
		if err != nil {
			return nil, err
		}

		item.JenisTindakan = "LAB"
		item.DokterPengganti = s.stringToPtr(dokterPengganti)
		item.DrLab = s.stringToPtr(drLab)
		item.NamaPetugasMedis1 = s.stringToPtr(namaPetugas1)
		item.NamaPetugasMedis2 = s.stringToPtr(namaPetugas2)
		item.TipePetugas1 = s.stringToPtr(tipePetugas1)
		item.TipePetugas2 = s.stringToPtr(tipePetugas2)
		item.DeskripsiTindakan = s.stringToPtr(deskripsi)
		item.JasaSarana = s.int64ToPtr(jasaSarana)
		item.JasaPelayanan = s.int64ToPtr(jasaPelayanan)
		item.Jumlah = s.int64ToPtr(jumlah)

		items = append(items, item)
	}

	return items, nil
}

// getRadiologiTindakan mengambil data tindakan radiologi
func (s *BillingRemunService) getRadiologiTindakan(noRegistrasi string) ([]TindakanItem, error) {
	query := `
		SELECT 
			COALESCE(dokter_pengganti, '') as dokter_pengganti,
			COALESCE(dr_radiologi, '') as dr_radiologi,
			COALESCE(nama_petugas_medis1, '') as nama_petugas_medis1,
			COALESCE(nama_petugas_medis2, '') as nama_petugas_medis2,
			COALESCE(tipe_petugas1, '') as tipe_petugas1,
			COALESCE(tipe_petugas2, '') as tipe_petugas2,
			COALESCE(deskripsi_tindakan, '') as deskripsi_tindakan,
			COALESCE(jasa_sarana, 0) as jasa_sarana,
			COALESCE(jasa_pelayanan, 0) as jasa_pelayanan,
			COALESCE(jumlah, 0) as jumlah
		FROM order_radiologi 
		WHERE no_registrasi = $1
	`

	rows, err := s.db.Query(query, noRegistrasi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []TindakanItem
	for rows.Next() {
		var item TindakanItem
		var dokterPengganti, drRadiologi, namaPetugas1, namaPetugas2, tipePetugas1, tipePetugas2, deskripsi string
		var jasaSarana, jasaPelayanan, jumlah int64

		err := rows.Scan(
			&dokterPengganti, &drRadiologi, &namaPetugas1, &namaPetugas2, &tipePetugas1, &tipePetugas2, &deskripsi,
			&jasaSarana, &jasaPelayanan, &jumlah,
		)
		if err != nil {
			return nil, err
		}

		item.JenisTindakan = "RADIOLOGI"
		item.DokterPengganti = s.stringToPtr(dokterPengganti)
		item.DrRadiologi = s.stringToPtr(drRadiologi)
		item.NamaPetugasMedis1 = s.stringToPtr(namaPetugas1)
		item.NamaPetugasMedis2 = s.stringToPtr(namaPetugas2)
		item.TipePetugas1 = s.stringToPtr(tipePetugas1)
		item.TipePetugas2 = s.stringToPtr(tipePetugas2)
		item.DeskripsiTindakan = s.stringToPtr(deskripsi)
		item.JasaSarana = s.int64ToPtr(jasaSarana)
		item.JasaPelayanan = s.int64ToPtr(jasaPelayanan)
		item.Jumlah = s.int64ToPtr(jumlah)

		items = append(items, item)
	}

	return items, nil
}

// getUtdTindakan mengambil data tindakan UTD/RS
func (s *BillingRemunService) getUtdTindakan(noRegistrasi string) ([]TindakanItem, error) {
	query := `
		SELECT 
			COALESCE(dokter_pengganti, '') as dokter_pengganti,
			COALESCE(dr_utdrs, '') as dr_utdrs,
			COALESCE(nama_petugas_medis1, '') as nama_petugas_medis1,
			COALESCE(nama_petugas_medis2, '') as nama_petugas_medis2,
			COALESCE(tipe_petugas1, '') as tipe_petugas1,
			COALESCE(tipe_petugas2, '') as tipe_petugas2,
			COALESCE(deskripsi_tindakan, '') as deskripsi_tindakan,
			COALESCE(jasa_sarana, 0) as jasa_sarana,
			COALESCE(jasa_pelayanan, 0) as jasa_pelayanan,
			COALESCE(jumlah, 0) as jumlah
		FROM order_transfusi_darah 
		WHERE no_registrasi = $1
	`

	rows, err := s.db.Query(query, noRegistrasi)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []TindakanItem
	for rows.Next() {
		var item TindakanItem
		var dokterPengganti, drUtdrs, namaPetugas1, namaPetugas2, tipePetugas1, tipePetugas2, deskripsi string
		var jasaSarana, jasaPelayanan, jumlah int64

		err := rows.Scan(
			&dokterPengganti, &drUtdrs, &namaPetugas1, &namaPetugas2, &tipePetugas1, &tipePetugas2, &deskripsi,
			&jasaSarana, &jasaPelayanan, &jumlah,
		)
		if err != nil {
			return nil, err
		}

		item.JenisTindakan = "UTD/RS"
		item.DokterPengganti = s.stringToPtr(dokterPengganti)
		item.DrUtdrs = s.stringToPtr(drUtdrs)
		item.NamaPetugasMedis1 = s.stringToPtr(namaPetugas1)
		item.NamaPetugasMedis2 = s.stringToPtr(namaPetugas2)
		item.TipePetugas1 = s.stringToPtr(tipePetugas1)
		item.TipePetugas2 = s.stringToPtr(tipePetugas2)
		item.DeskripsiTindakan = s.stringToPtr(deskripsi)
		item.JasaSarana = s.int64ToPtr(jasaSarana)
		item.JasaPelayanan = s.int64ToPtr(jasaPelayanan)
		item.Jumlah = s.int64ToPtr(jumlah)

		items = append(items, item)
	}

	return items, nil
}

// buildRemunBpjsTindakanList membangun list struct RemunBpjsTindakan
func (s *BillingRemunService) buildRemunBpjsTindakanList(pasien *PasienData, tindakanList []TindakanItem) []*RemunBpjsTindakan {
	var result []*RemunBpjsTindakan

	for _, tindakan := range tindakanList {
		item := &RemunBpjsTindakan{
			NoRegistrasi:      pasien.NoRegistrasi,
			UnitLayanan:       pasien.UnitLayanan,
			NoSep:             pasien.NoSep,
			TanggalRegistrasi: pasien.TanggalRegistrasi,
			NoRm:              pasien.NoRm,
			NamaPasien:        pasien.NamaPasien,
			CaraBayar:         pasien.CaraBayar,
			Dpjp:              pasien.Dpjp,
			DokterPengganti:   tindakan.DokterPengganti,
			DrLab:             tindakan.DrLab,
			DrRadiologi:       tindakan.DrRadiologi,
			DrUtdrs:           tindakan.DrUtdrs,
			NamaPetugasMedis1: tindakan.NamaPetugasMedis1,
			NamaPetugasMedis2: tindakan.NamaPetugasMedis2,
			TipePetugas1:      tindakan.TipePetugas1,
			TipePetugas2:      tindakan.TipePetugas2,
			DeskripsiTindakan: tindakan.DeskripsiTindakan,
			JasaSarana:        tindakan.JasaSarana,
			JasaPelayanan:     tindakan.JasaPelayanan,
			Jumlah:            tindakan.Jumlah,
		}
		result = append(result, item)
	}

	return result
}

// buildRemunUmumList membangun list struct RemunUmum
func (s *BillingRemunService) buildRemunUmumList(pasien *PasienData, tindakanList []TindakanItem) []*RemunUmum {
	var result []*RemunUmum

	for _, tindakan := range tindakanList {
		item := &RemunUmum{
			NoRegistrasi:      pasien.NoRegistrasi,
			UnitLayanan:       pasien.UnitLayanan,
			NoSep:             pasien.NoSep,
			TanggalRegistrasi: pasien.TanggalRegistrasi,
			NoRm:              pasien.NoRm,
			NamaPasien:        pasien.NamaPasien,
			CaraBayar:         pasien.CaraBayar,
			Dpjp:              pasien.Dpjp,
			DokterPengganti:   tindakan.DokterPengganti,
			DrLab:             tindakan.DrLab,
			DrRadiologi:       tindakan.DrRadiologi,
			DrUtdrs:           tindakan.DrUtdrs,
			NamaPetugasMedis1: tindakan.NamaPetugasMedis1,
			NamaPetugasMedis2: tindakan.NamaPetugasMedis2,
			TipePetugas1:      tindakan.TipePetugas1,
			TipePetugas2:      tindakan.TipePetugas2,
			DeskripsiTindakan: tindakan.DeskripsiTindakan,
			JasaSarana:        tindakan.JasaSarana,
			JasaPelayanan:     tindakan.JasaPelayanan,
			Jumlah:            tindakan.Jumlah,
		}
		result = append(result, item)
	}

	return result
}

// Helper functions untuk convert string/int64 ke pointer
func (s *BillingRemunService) stringToPtr(str string) *string {
	if str == "" {
		emptyStr := ""
		return &emptyStr
	}
	return &str
}

func (s *BillingRemunService) int64ToPtr(val int64) *int64 {
	if val == 0 {
		zeroVal := int64(0)
		return &zeroVal
	}
	return &val
}
