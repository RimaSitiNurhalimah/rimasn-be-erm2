package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type StatusPendaftaran struct {
	Kd     int    `json:"kd"`
	Nama   string `json:"nama"`
	Status string `json:"status"`
}

func (c *Client) GetStatusPendaftaran(kd int) (*StatusPendaftaran, error) {
	url := fmt.Sprintf("%s/v1.0/pendaftaran/status-pendaftaran/get-by-kd/%d", c.baseURL, kd)
	log.Printf("URL Get Status Pendaftaran: %s", url)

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

	var response StatusPendaftaran
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
