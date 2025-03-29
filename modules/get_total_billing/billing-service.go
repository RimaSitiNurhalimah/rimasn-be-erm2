package gettotalbilling

import (
	"log"

	"gorm.io/gorm"
)

type service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return &service{db: db}
}

type Service interface {
	GetTotalBilling(filter FilterBilling) (*BillingResponse, error)
}

func (s *service) GetTotalBilling(filter FilterBilling) (*BillingResponse, error) {
	response := &BillingResponse{
		Tindakan:         []TotalBilling{},
		Laboratorium:     []TotalBilling{},
		Radiologi:        []TotalBilling{},
		BHP:              []TotalBilling{},
		AMHP:             []TotalBilling{},
		ObatRacikan:      []TotalBilling{},
		ObatNonRacikan:   []TotalBilling{},
		BarangNonFarmasi: []TotalBilling{},
		Summary:          BillingSummary{},
	}

	var billings []TotalBilling

	err := s.db.Raw(`
	WITH info_pasien as (
		SELECT distinct *
		FROM (
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_rawat_jalan
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_rawat_inap
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_igd
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_radioterapi
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_kemoterapi
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_rehabilitasi_medis
			UNION ALL
			SELECT no_registrasi, no_sep, dokter, no_rm, nama_pasien, unit_layanan FROM erm.pasien_hemodialisa
		) combined_patients
		WHERE no_registrasi = ?
	)

	SELECT 
		tipe_billing,
		no_registrasi,
		no_sep,
		dokter_dpjp,
		no_rm,
		nama_pasien,
		unit_layanan,
		nama_petugas_medis,
		deskripsi,
		jasa_sarana,
		jasa_pelayanan,
		total
	FROM (
		-- TINDAKAN
		SELECT 
			'TINDAKAN' AS tipe_billing,
			t.no_registrasi, 
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm, 
			inf.nama_pasien, 
			inf.unit_layanan, 
			t.nama_petugas_medis, 
			t.deskripsi_tindakan AS deskripsi, 
			COALESCE(k.jasa_sarana, n.jasa_sarana, 0) as jasa_sarana, 
			COALESCE(k.jasa_pelayanan, n.jasa_pelayanan, 0) as jasa_pelayanan, 
			t.nominal as total
		FROM erm.tindakan t
		JOIN info_pasien inf ON t.no_registrasi = inf.no_registrasi
		LEFT JOIN master.jenis_pelayanan_kris k ON k.kd = t.kd_tindakan
		LEFT JOIN master.jenis_pelayanan_nonkris n ON n.kd = t.kd_tindakan

		UNION ALL

		-- LABORATORIUM
		SELECT 
			'LAB' AS tipe_billing,
			ol.no_registrasi, 
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm, 
			ol.nama_pasien, 
			ol.tipe_lab as unit_layanan, 
			ol.nama_dokter_lab as nama_petugas_medis, 
			COALESCE(k.nama, n.nama) AS deskripsi, 
			COALESCE(k.jasa_sarana, n.jasa_sarana, 0) as jasa_sarana, 
			COALESCE(k.jasa_pelayanan, n.jasa_pelayanan, 0) as jasa_pelayanan, 
			tl.biaya as total
		FROM erm.tindakan_lab tl
		JOIN erm.order_lab ol ON ol.nomor_order = tl.nomor_order
		JOIN info_pasien inf ON ol.no_registrasi = inf.no_registrasi
		LEFT JOIN master.jenis_pelayanan_kris k ON k.kd = tl.kode_tindakan
		LEFT JOIN master.jenis_pelayanan_nonkris n ON n.kd = tl.kode_tindakan

		UNION ALL

		-- RADIOLOGI
		SELECT 
			'RADIOLOGI' AS tipe_billing,
			ord.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm, 
			ord.nama_pasien,
			'RADIOLOGI' as unit_layanan, 
			ord.nama_dokter_radiologi as nama_petugas_medis, 
			COALESCE(k.nama, n.nama) AS deskripsi, 
			COALESCE(k.jasa_sarana, n.jasa_sarana, 0) as jasa_sarana, 
			COALESCE(k.jasa_pelayanan, n.jasa_pelayanan, 0) as jasa_pelayanan, 
			tr.biaya as total
		FROM erm.tindakan_order_radiologi tr
		JOIN erm.order_radiologi ord ON ord.nomor_order = tr.nomor_order
		JOIN info_pasien inf ON ord.no_registrasi = inf.no_registrasi
		LEFT JOIN master.jenis_pelayanan_kris k ON k.kd = tr.kode_tindakan
		LEFT JOIN master.jenis_pelayanan_nonkris n ON n.kd = tr.kode_tindakan

		UNION ALL

		-- BHP
		SELECT 
			'BHP' as tipe_billing,
			ob.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm,
			inf.nama_pasien,
			'FARMASI' as unit_layanan,
			NULL as nama_petugas_medis,
			obb.nama_barang as deskripsi,
			0 as jasa_sarana,
			0 as jasa_pelayanan,
			(obb.jumlah_barang_dipenuhi * obb.harga_jual) as total
		FROM erm.order_barang_bhp obb
		JOIN erm.order_bhp ob ON ob.nomor_order = obb.nomor_order
		JOIN info_pasien inf ON ob.no_registrasi = inf.no_registrasi

		UNION ALL

		-- AMHP
		SELECT 
			'AMHP' as tipe_billing,
			oa.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm,
			inf.nama_pasien,
			'FARMASI' as unit_layanan,
			NULL as nama_petugas_medis,
			oba.nama_barang as deskripsi,
			0 as jasa_sarana,
			0 as jasa_pelayanan,
			(oba.jumlah_barang_dipenuhi * oba.harga_jual) as total
		FROM erm.order_barang_amhp oba
		JOIN erm.order_amhp oa ON oa.nomor_order = oba.nomor_order
		JOIN info_pasien inf ON oa.no_registrasi = inf.no_registrasi

		UNION ALL

		-- OBAT RACIKAN
		SELECT 
			'OBAT_RACIKAN' as tipe_billing,
			oo.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm,
			inf.nama_pasien,
			'FARMASI' as unit_layanan,
			NULL as nama_petugas_medis,
			tlr.nama_obat as deskripsi,
			0 as jasa_sarana,
			0 as jasa_pelayanan,
			(tlr.qty * tlr.harga_jual) as total
		FROM erm.tindakan_lab_racikan tlr
		JOIN erm.order_obat oo ON oo.nomor_resep = tlr.nomor_resep
		JOIN info_pasien inf ON oo.no_registrasi = inf.no_registrasi
		WHERE tlr.qty > 0

		UNION ALL

		-- OBAT NON RACIKAN
		SELECT 
			'OBAT_NON_RACIKAN' as tipe_billing,
			oo.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm,
			inf.nama_pasien,
			'FARMASI' as unit_layanan,
			NULL as nama_petugas_medis,
			onr.nama_obat as deskripsi,
			0 as jasa_sarana,
			0 as jasa_pelayanan,
			(onr.qty * onr.harga_jual) as total
		FROM erm.order_obat_non_racikan onr
		JOIN erm.order_obat oo ON oo.nomor_resep = onr.nomor_resep
		JOIN info_pasien inf ON oo.no_registrasi = inf.no_registrasi

		UNION ALL

		-- BARANG NON FARMASI
		SELECT 
			'BARANG NON FARMASI' as tipe_billing,
			bb.no_registrasi,
			inf.no_sep,
			inf.dokter as dokter_dpjp,
			inf.no_rm,
			inf.nama_pasien,
			'FARMASI' as unit_layanan,
			NULL as nama_petugas_medis,
			bb.nama_barang as deskripsi,
			0 as jasa_sarana,
			0 as jasa_pelayanan,
			(bb.qty * bb.harga_satuan) as total
		FROM erm.billing_barang bb
		JOIN info_pasien inf ON bb.no_registrasi = inf.no_registrasi
	) combined_data`, filter.NoRegistrasi).Scan(&billings).Error

	if err != nil {
		log.Printf("[ERROR] Failed to execute billing query: %v", err)
		return nil, err
	}

	// Process the results
	for _, billing := range billings {
		switch billing.TipeBilling {
		case "TINDAKAN":
			response.Tindakan = append(response.Tindakan, billing)
			response.Summary.TotalTindakan += billing.Total
		case "LAB":
			response.Laboratorium = append(response.Laboratorium, billing)
			response.Summary.TotalLab += billing.Total
		case "RADIOLOGI":
			response.Radiologi = append(response.Radiologi, billing)
			response.Summary.TotalRadiologi += billing.Total
		case "BHP":
			response.BHP = append(response.BHP, billing)
			response.Summary.TotalBHP += billing.Total
		case "AMHP":
			response.AMHP = append(response.AMHP, billing)
			response.Summary.TotalAMHP += billing.Total
		case "OBAT_RACIKAN":
			response.ObatRacikan = append(response.ObatRacikan, billing)
			response.Summary.TotalObatRacikan += billing.Total
		case "OBAT_NON_RACIKAN":
			response.ObatNonRacikan = append(response.ObatNonRacikan, billing)
			response.Summary.TotalObatNonRacikan += billing.Total
		case "BARANG NON FARMASI":
			response.BarangNonFarmasi = append(response.BarangNonFarmasi, billing)
			response.Summary.TotalBarangNonFarmasi += billing.Total
		}

		response.Summary.GrandTotal += billing.Total
	}

	return response, nil
}
