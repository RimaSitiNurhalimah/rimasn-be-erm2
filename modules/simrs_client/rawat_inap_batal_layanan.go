package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type BatalPendaftaranRawatInapResponse struct {
	IDApmPasien                 string `json:"id_apm_pasien"`
	NamaPasien                  string `json:"nama_pasien"`
	JenisKelamin                string `json:"jenis_kelamin"`
	NoAntrian                   string `json:"no_antrian"`
	NoRM                        string `json:"no_rm"`
	NoRegistrasi                string `json:"no_registrasi"`
	JamMasuk                    string `json:"jam_masuk"`
	TanggalRegistrasi           string `json:"tanggal_registrasi"`
	StandarPelayanan            string `json:"standar_pelayanan"`
	Kelas                       string `json:"kelas"`
	Referensi                   string `json:"referensi"`
	NoReferensi                 string `json:"no_referensi"`
	KdUnitLayanan               int    `json:"kd_unit_layanan"`
	UnitLayanan                 string `json:"unit_layanan"`
	KdDokter                    int    `json:"kd_dokter"`
	Dokter                      string `json:"dokter"`
	KdInstalasi                 int    `json:"kd_instalasi"`
	NamaInstalasi               string `json:"nama_instalasi"`
	TipePasien                  int    `json:"tipe_pasien"`
	KdUnitBpjs                  string `json:"kd_unit_bpjs"`
	KdDokterBpjs                string `json:"kd_dokter_bpjs"`
	KepesertaanBpjs             string `json:"kepesertaan_bpjs"`
	KdGedung                    int    `json:"kd_gedung"`
	Gedung                      string `json:"gedung"`
	KdRuangan                   int    `json:"kd_ruangan"`
	Ruangan                     string `json:"ruangan"`
	KdKategoriKamar             int    `json:"kd_kategori_kamar"`
	KategoriKamar               string `json:"kategori_kamar"`
	KdKamar                     int    `json:"kd_kamar"`
	Kamar                       string `json:"kamar"`
	KdBed                       int    `json:"kd_bed"`
	Bed                         string `json:"bed"`
	KdCaraBayar                 int    `json:"kd_cara_bayar"`
	CaraBayar                   string `json:"cara_bayar"`
	NoRekening                  string `json:"no_rekening"`
	Biometric                   string `json:"biometric"`
	NoSep                       string `json:"no_sep"`
	NotifikasiSep               string `json:"notifikasi_sep"`
	PihakKerjasama              string `json:"pihak_kerjasama"`
	NomorPeserta                string `json:"nomor_peserta"`
	Status                      string `json:"status"`
	Published                   string `json:"published"`
	NoRegistrasiPenanggungJawab string `json:"no_registrasi_penanggung_jawab"`
	RawatGabung                 string `json:"rawat_gabung"`
	KodeBooking                 string `json:"kode_booking"`
	NomorAntrianPoli            string `json:"nomor_antrian_poli"`
	JamCetakSep                 string `json:"jam_cetak_sep"`
	NaikKelasRawat              string `json:"naik_kelas_rawat"`
	TanggalMulaiNaik            string `json:"tanggal_mulai_naik"`
	WaktuMulaiNaik              string `json:"waktu_mulai_naik"`
	KelasRawat                  string `json:"kelas_rawat"`
	KelasRawatKode              string `json:"kelas_rawat_kode"`
	KelasRawatNama              string `json:"kelas_rawat_nama"`
	KelasRawatPembiayaanKode    string `json:"kelas_rawat_pembiayaan_kode"`
	KelasRawatPembiayaanNama    string `json:"kelas_rawat_pembiayaan_nama"`
	KelasRawatPenanggungJawab   string `json:"kelas_rawat_penanggung_jawab"`
	Cob                         string `json:"cob"`
	CobKode                     string `json:"cob_kode"`
	CobNama                     string `json:"cob_nama"`
	CobNoPeserta                string `json:"cob_no_peserta"`
	TitipPasien                 bool   `json:"titip_pasien"`
}

func (c *Client) BatalPendaftaranRawatInap(noRegistrasi string) (*BatalPendaftaranRawatInapResponse, error) {
	url := fmt.Sprintf("%s/v1.0/pendaftaran/ranap/batalkan-pendaftaran/%s", c.baseURL, noRegistrasi)
	log.Printf("URL Batal Pendaftaran Rawat Inap: %s", url)

	req, err := http.NewRequest("PUT", url, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request: %v", err)
	}

	// Tambahkan header Authorization berdasarkan konfigurasi apig
	AddAuthHeader(req, c.apig, c.token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal mengirim request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error membaca response body: %v", err)
		return nil, fmt.Errorf("gagal membaca response: %v", err)
	}

	// Check if response status code is not 200
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error dari api pendaftaran : %s", string(body))
	}

	var response BatalPendaftaranRawatInapResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
