package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type BatalPendaftaranResponse struct {
	IDApmPasien              string    `json:"id_apm_pasien"`
	NamaPasien               string    `json:"nama_pasien"`
	JenisKelamin             string    `json:"jenis_kelamin"`
	NoAntrian                string    `json:"no_antrian"`
	NoRM                     string    `json:"no_rm"`
	TipeLoket                string    `json:"tipe_loket"`
	StatusPasien             string    `json:"status_pasien"`
	NoRegistrasi             string    `json:"no_registrasi"`
	JamMasuk                 string    `json:"jam_masuk"`
	TanggalRegistrasi        string    `json:"tanggal_registrasi"`
	StandarPelayanan         string    `json:"standar_pelayanan"`
	Kelas                    string    `json:"kelas"`
	Referensi                string    `json:"referensi"`
	NoReferensi              string    `json:"no_referensi"`
	NomorSuratKontrol        string    `json:"nomor_surat_kontrol"`
	KdUnitLayanan            int       `json:"kd_unit_layanan"`
	UnitLayanan              string    `json:"unit_layanan"`
	KdDokter                 int       `json:"kd_dokter"`
	Dokter                   string    `json:"dokter"`
	KdDokterBpjs             string    `json:"kd_dokter_bpjs"`
	JamPraktek               string    `json:"jam_praktek"`
	Daftar                   string    `json:"daftar"`
	KdInstalasi              int       `json:"kd_instalasi"`
	NamaInstalasi            string    `json:"nama_instalasi"`
	TipePasien               int       `json:"tipe_pasien"`
	KdUnitBpjs               string    `json:"kd_unit_bpjs"`
	KdBpjsParent             string    `json:"kd_bpjs_parent"`
	KepesertaanBpjs          string    `json:"kepesertaan_bpjs"`
	KdCaraBayar              int       `json:"kd_cara_bayar"`
	CaraBayar                string    `json:"cara_bayar"`
	NoRekening               string    `json:"no_rekening"`
	Biometric                string    `json:"biometric"`
	NoSep                    string    `json:"no_sep"`
	NotifikasiSep            string    `json:"notifikasi_sep"`
	PihakKerjasama           string    `json:"pihak_kerjasama"`
	NomorPeserta             string    `json:"nomor_peserta"`
	Status                   string    `json:"status"`
	PublishedKeAdm           string    `json:"published_ke_adm"`
	Urutan                   int       `json:"urutan"`
	NoPesertaBpjs            string    `json:"no_peserta_bpjs"`
	JenisPesertaBpjs         string    `json:"jenis_peserta_bpjs"`
	TempatLahir              string    `json:"tempat_lahir"`
	TanggalLahir             string    `json:"tanggal_lahir"`
	KdJenisKelamin           int       `json:"kd_jenis_kelamin"`
	GolDarah                 string    `json:"gol_darah"`
	Resus                    string    `json:"resus"`
	Kewarganegaraan          string    `json:"kewarganegaraan"`
	KdNegara                 int       `json:"kd_negara"`
	Negara                   string    `json:"negara"`
	JnsIdentitas             string    `json:"jns_identitas"`
	NoIdentitas              string    `json:"no_identitas"`
	KdSuku                   int       `json:"kd_suku"`
	Suku                     string    `json:"suku"`
	Bahasa                   string    `json:"bahasa"`
	KdStatusPernikahan       int       `json:"kd_status_pernikahan"`
	StatusPernikahan         string    `json:"status_pernikahan"`
	KdAgama                  int       `json:"kd_agama"`
	Agama                    string    `json:"agama"`
	KdPendidikan             int       `json:"kd_pendidikan"`
	Pendidikan               string    `json:"pendidikan"`
	NamaAyah                 string    `json:"nama_ayah"`
	NamaIbu                  string    `json:"nama_ibu"`
	KategoriPasien           string    `json:"kategori_pasien"`
	KdPekerjaan              int       `json:"kd_pekerjaan"`
	Pekerjaan                string    `json:"pekerjaan"`
	WaktuDaftar              string    `json:"waktu_daftar"`
	KdProvinsiIdentitas      int       `json:"kd_provinsi_identitas"`
	ProvinsiIdentitas        string    `json:"provinsi_identitas"`
	KdKabKotIdentitas        int       `json:"kd_kab_kot_identitas"`
	KabKotIdentitas          string    `json:"kab_kot_identitas"`
	KdKecIdentitas           int       `json:"kd_kec_identitas"`
	KecIdentitas             string    `json:"kec_identitas"`
	KdDesaIdentitas          int       `json:"kd_desa_identitas"`
	DesaIdentitas            string    `json:"desa_identitas"`
	Rt                       string    `json:"rt"`
	Rw                       string    `json:"rw"`
	AlamatIdentitas          string    `json:"alamat_identitas"`
	KdPosIdentitas           string    `json:"kd_pos_identitas"`
	TelpIdentitas            string    `json:"telp_identitas"`
	KdProvinsiDomisili       int       `json:"kd_provinsi_domisili"`
	ProvinsiDomisili         string    `json:"provinsi_domisili"`
	KdKabKotDomisili         int       `json:"kd_kab_kot_domisili"`
	KabKotDomisili           string    `json:"kab_kot_domisili"`
	KdKecDomisili            int       `json:"kd_kec_domisili"`
	KecDomisili              string    `json:"kec_domisili"`
	KdDesaDomisili           int       `json:"kd_desa_domisili"`
	DesaDomisili             string    `json:"desa_domisili"`
	AlamatDomisili           string    `json:"alamat_domisili"`
	PosDomisili              string    `json:"pos_domisili"`
	TelpDomisili             string    `json:"telp_domisili"`
	NmLengkapKeluarga        string    `json:"nm_lengkap_keluarga"`
	NoKtpKkKeluarga          string    `json:"no_ktp_kk_keluarga"`
	PekerjaanKeluarga        string    `json:"pekerjaan_keluarga"`
	KontakKeluarga           string    `json:"kontak_keluarga"`
	HubunganKeluarga         string    `json:"hubungan_keluarga"`
	AlamatKeluarga           string    `json:"alamat_keluarga"`
	NmLengkapPenanggungJawab string    `json:"nm_lengkap_penanggung_jawab"`
	NoKtpKkPenanggungJawab   string    `json:"no_ktp_kk_penanggung_jawab"`
	PekerjaanPenanggungJawab string    `json:"pekerjaan_penanggung_jawab"`
	KontakPenanggungJawab    string    `json:"kontak_penanggung_jawab"`
	HubunganPenanggungJawab  string    `json:"hubungan_penanggung_jawab"`
	AlamatPenanggungJawab    string    `json:"alamat_penanggung_jawab"`
	WaktuAntrian             string    `json:"waktu_antrian"`
	TglAntrian               string    `json:"tgl_antrian"`
	KodeBooking              string    `json:"kode_booking"`
	NomorAntrianPoli         string    `json:"nomor_antrian_poli"`
	TanggalBooking           string    `json:"tanggal_booking"`
	JamCetakSep              string    `json:"jam_cetak_sep"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

func (c *Client) BatalPendaftaranRawatJalan(noRegistrasi string) (*BatalPendaftaranResponse, error) {
	url := fmt.Sprintf("%s/v1.0/pendaftaran/rajal/batalkan-pendaftaran/%s", c.baseURL, noRegistrasi)
	log.Printf("URL Batal Pendaftaran: %s", url)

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

	var response BatalPendaftaranResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
