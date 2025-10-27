package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type HistoryTaskIDResponse struct {
	TotalRow int                 `json:"total_row"`
	Data     []HistoryTaskIDData `json:"data"`
}

type HistoryTaskIDData struct {
	ID          string `json:"id"`
	KodeBooking string `json:"kode_booking"`
	TaskID      int    `json:"task_id"`
	Waktu       int64  `json:"waktu"`
	JenisResep  string `json:"jenis_resep"`
	Message     string `json:"message"`
	Code        int    `json:"code"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (c *Client) GetCekHistoryTaskID(kodeBooking, taskID string) (*HistoryTaskIDResponse, error) {
	url := fmt.Sprintf("%s/v1.0/interop-wsantrian/task-id/get-list?kode_booking=%s&task_id=%s", c.baseURL, kodeBooking, taskID)
	log.Printf("URL Get History Task ID: %s", url)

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

	var response HistoryTaskIDResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
