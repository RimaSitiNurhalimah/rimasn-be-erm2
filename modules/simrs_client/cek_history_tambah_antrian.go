package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type HistoryTambahAntrianResponse struct {
	TotalRow int                        `json:"total_row"`
	Data     []HistoryTambahAntrianData `json:"data"`
}

type HistoryTambahAntrianData struct {
	KodeBooking      string `json:"kodebooking"`
	TanggalAdd       string `json:"tanggaladd"`
	JenisPasien      string `json:"jenispasien"`
	NomorKartu       string `json:"nomorkartu"`
	NIK              string `json:"nik"`
	NoHP             string `json:"nohp"`
	KodePoli         string `json:"kodepoli"`
	NamaPoli         string `json:"namapoli"`
	PasienBaru       int    `json:"pasienbaru"`
	NoRM             string `json:"norm"`
	TanggalPeriksa   string `json:"tanggalperiksa"`
	KodeDokter       int    `json:"kodedokter"`
	NamaDokter       string `json:"namadokter"`
	JamPraktek       string `json:"jampraktek"`
	JenisKunjungan   int    `json:"jeniskunjungan"`
	NomorReferensi   string `json:"nomorreferensi"`
	NomorAntrean     string `json:"nomorantrean"`
	AngkaAntrean     int    `json:"angkaantrean"`
	EstimasiDilayani int64  `json:"estimasidilayani"`
	SisaKuotaJKN     int    `json:"sisakuotajkn"`
	KuotaJKN         int    `json:"kuotajkn"`
	SisaKuotaNonJKN  int    `json:"sisakuotanonjkn"`
	KuotaNonJKN      int    `json:"kuotanonjkn"`
	Keterangan       string `json:"keterangan"`
	Message          string `json:"message"`
	Code             int    `json:"code"`
	Status           string `json:"status"`
}

func (c *Client) GetCekHistoryTambahAntrian(kodeBooking string) (*HistoryTambahAntrianResponse, error) {
	url := fmt.Sprintf("%s/v1.0/interop-wsantrian/history-tambah-antrian/get-list?kode_booking=%s", c.baseURL, kodeBooking)
	log.Printf("URL Get History Tambah Antrian: %s", url)

	req, err := http.NewRequest("GET", url, nil)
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

	var response HistoryTambahAntrianResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
