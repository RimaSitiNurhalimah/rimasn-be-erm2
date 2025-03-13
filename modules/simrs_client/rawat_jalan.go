package simrs_client

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-resty/resty/v2"
)

type Client struct {
	httpClient *resty.Client
	baseURL    string
}

func NewClient(baseURL string) *Client {
	if baseURL == "" {
		panic("baseURL cannot be empty")
	}
	return &Client{
		httpClient: resty.New().SetBaseURL(baseURL),
		baseURL:    baseURL,
	}
}

// Payload untuk tambah antrian farmasi
type TambahAntrianFarmasiPayload struct {
	Kodebooking  string `json:"kodebooking"`
	Jenisresep   string `json:"jenisresep"` // "racikan" or "non racikan"
	Nomorantrean int    `json:"nomorantrean"`
	Keterangan   string `json:"keterangan"`
}

// Payload untuk update waktu antrian
type UpdateWaktuAntrianPayload struct {
	Kodebooking string `json:"kodebooking"`
	Taskid      int    `json:"taskid"`
	Waktu       int64  `json:"waktu"`
	Jenisresep  string `json:"jenisresep"`
}

// Struktur response yang umum digunakan
type ResponseMetadata struct {
	Metadata struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
	} `json:"metadata"`
}

// Payload untuk mengirim status task
type TaskStatusPayload struct {
	KodeBooking string `json:"kode_booking"`
	TaskId      int    `json:"task_id"`
	Waktu       int64  `json:"waktu"`
	JenisResep  string `json:"jenis_resep"`
	Message     string `json:"message"`
	Code        int    `json:"code"`
	Status      string `json:"status"`
}

// Fungsi untuk menambah antrian farmasi
func (c *Client) TambahAntrianFarmasi(payload TambahAntrianFarmasiPayload) error {
	if c.httpClient == nil {
		return fmt.Errorf("client belum diinisialisasi dengan benar")
	}

	endpoint := "/v1.0/wsbpjs/tambah-antrian-farmasi"
	fullURL := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	log.Printf("[INFO] URL Tambah Antrian Farmasi: %s", fullURL)
	log.Printf("[INFO] Payload Tambah Antrian Farmasi: %+v", payload)

	resp, err := c.httpClient.R().
		SetBody(payload).
		Post(endpoint)

	if err != nil {
		log.Printf("[ERROR] Gagal mengirim permintaan tambah antrian farmasi: %v", err)
		return fmt.Errorf("gagal mengirim permintaan tambah antrian farmasi: %w", err)
	}

	responseBody := string(resp.Body())
	log.Printf("[INFO] Response body tambah antrian farmasi: %s", responseBody)

	var response ResponseMetadata
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		log.Printf("[ERROR] Gagal mengurai respons tambah antrian farmasi: %v, response: %s", err, responseBody)
		return fmt.Errorf("gagal mengurai respons tambah antrian farmasi: %w, response: %s", err, responseBody)
	}

	if response.Metadata.Code != 200 {
		log.Printf("[ERROR] Tambah antrian farmasi gagal dengan kode %d: %s",
			response.Metadata.Code, response.Metadata.Message)
		return fmt.Errorf("tambah antrian farmasi gagal dengan kode %d: %s",
			response.Metadata.Code, response.Metadata.Message)
	}

	log.Printf("[INFO] Tambah antrian farmasi berhasil dengan kode %d: %s",
		response.Metadata.Code, response.Metadata.Message)
	return nil
}

// Fungsi untuk update waktu antrian
func (c *Client) UpdateWaktuAntrian(payload UpdateWaktuAntrianPayload) error {
	if c.httpClient == nil {
		return fmt.Errorf("client belum diinisialisasi dengan benar")
	}

	endpoint := "/v1.0/wsbpjs/update-waktu-antrian"
	fullURL := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	// Selalu gunakan waktu hari ini
	payload.Waktu = time.Now().UnixMilli()

	// Log waktu dalam format yang mudah dibaca
	waktuUnix := time.Unix(payload.Waktu/1000, 0)
	loc, _ := time.LoadLocation("Asia/Jakarta")
	waktuWIB := waktuUnix.In(loc)

	// Log request URL dan payload
	payloadJSON, _ := json.Marshal(payload)
	log.Printf("[INFO] URL Update Waktu Antrian: %s", fullURL)
	log.Printf("[INFO] Request body: %s", string(payloadJSON))
	log.Printf("[INFO] Waktu yang akan dikirim: %s (timestamp: %d)",
		waktuWIB.Format("2006-01-02 15:04:05 MST"),
		payload.Waktu)

	resp, err := c.httpClient.R().
		SetBody(payload).
		Post(endpoint)

	if err != nil {
		log.Printf("[ERROR] Gagal mengirim permintaan update waktu antrian: %v", err)
		return fmt.Errorf("gagal mengirim permintaan update waktu antrian: %w", err)
	}

	responseBody := string(resp.Body())
	log.Printf("[INFO] Response body: %s", responseBody)

	var response ResponseMetadata
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		log.Printf("[ERROR] Gagal mengurai respons update waktu antrian: %v, response: %s", err, responseBody)
		return fmt.Errorf("gagal mengurai respons update waktu antrian: %w, response: %s", err, responseBody)
	}

	if response.Metadata.Code != 200 {
		log.Printf("[ERROR] Update waktu antrian gagal dengan kode %d: %s",
			response.Metadata.Code, response.Metadata.Message)
		return fmt.Errorf("update waktu antrian gagal dengan kode %d: %s",
			response.Metadata.Code, response.Metadata.Message)
	}

	log.Printf("[INFO] Update waktu antrian berhasil dengan kode %d: %s",
		response.Metadata.Code, response.Metadata.Message)
	return nil
}

// CreateTaskStatus sends the task status to the interop-wsantrian endpoint
func (c *Client) CreateTaskStatus(payload TaskStatusPayload) error {
	if c.httpClient == nil {
		return fmt.Errorf("client belum diinisialisasi dengan benar")
	}

	endpoint := "/v1.0/interop-wsantrian/task-id/create"
	fullURL := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	log.Printf("[INFO] URL Create Task Status: %s", fullURL)
	log.Printf("[INFO] Payload Create Task Status: %+v", payload)

	resp, err := c.httpClient.R().
		SetBody(payload).
		Post(endpoint)

	if err != nil {
		log.Printf("[ERROR] Gagal mengirim task status: %v", err)
		return fmt.Errorf("gagal mengirim task status: %w", err)
	}

	responseBody := string(resp.Body())
	log.Printf("[INFO] Response body create task status: %s", responseBody)

	var response ResponseMetadata
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		log.Printf("[ERROR] Gagal mengurai respons create task status: %v, response: %s", err, responseBody)
		return fmt.Errorf("gagal mengurai respons create task status: %w, response: %s", err, responseBody)
	}

	log.Printf("[INFO] Create task status selesai dengan kode %d: %s",
		response.Metadata.Code, response.Metadata.Message)
	return nil
}
