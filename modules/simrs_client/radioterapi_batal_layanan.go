package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type BatalPendaftaranRadioterapiResponse struct {
	IDApmPasien          string `json:"id_apm_pasien"`
	NamaPasien           string `json:"nama_pasien"`
	NoRegistrasi         string `json:"no_registrasi"`
	NoRm                 string `json:"no_rm"`
	TanggalRegistrasi    string `json:"tanggal_registrasi"`
	JamMasuk             string `json:"jam_masuk"`
	NoPesertaBpjs        string `json:"no_peserta_bpjs"`
	NoSep                string `json:"no_sep"`
	NomorTriase          string `json:"nomor_triase"`
	KdJenisKelamin       int64  `json:"kd_jenis_kelamin"`
	JenisKelamin         string `json:"jenis_kelamin"`
	CaraBayar            string `json:"cara_bayar"`
	NamaAlias            string `json:"nama_alias"`
	KdUnitLayanan        int64  `json:"kd_unit_layanan"`
	UnitLayanan          string `json:"unit_layanan"`
	KdInstalasi          int64  `json:"kd_instalasi"`
	NamaInstalasi        string `json:"nama_instalasi"`
	KdUnitBpjs           string `json:"kd_unit_bpjs"`
	StandarPelayanan     string `json:"standar_pelayanan"`
	FotoURLPasien        string `json:"foto_url_pasien"`
	FotoURLIdentitas     string `json:"foto_url_identitas"`
	FotoPasien           string `json:"foto_pasien"`
	FotoIdentitas        string `json:"foto_identitas"`
	StatusSelesaiLayanan bool   `json:"status_selesai_layanan"`
	WaktuSelesaiLayanan  string `json:"waktu_selesai_layanan"`
	SumberKedatangan     string `json:"sumber_kedatangan"`
	StatusKedatangan     bool   `json:"status_kedatangan"`
	Kelas                string `json:"kelas"`
	KDDokter             int64  `json:"kd_dokter"`
	Dokter               string `json:"dokter"`
	KDDokterBpjs         string `json:"kd_dokter_bpjs"`
	TanggalLahir         string `json:"tanggal_lahir"`
	StatusLayanan        string `json:"status_layanan"`
	JenisPesertaBpjs     string `json:"jenis_peserta_bpjs"`
}

func (c *Client) BatalPendaftaranRadioterapi(noRegistrasi string) (*BatalPendaftaranRadioterapiResponse, error) {
	url := fmt.Sprintf("%s/v1.0/pendaftaran/radioterapi/batalkan-pendaftaran/%s", c.baseURL, noRegistrasi)
	log.Printf("URL Batal Pendaftaran Radioterapi: %s", url)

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

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error dari api pendaftaran : %s", string(body))
	}

	var response BatalPendaftaranRadioterapiResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
