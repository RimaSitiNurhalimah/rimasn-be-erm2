package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type DeleteCasemixResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Status  string `json:"status"`
}

func (c *Client) DeleteCasemix(noRegistrasi string) (*DeleteCasemixResponse, error) {
	url := fmt.Sprintf("%s/v1.0/pasien-casemix/delete/%s", c.baseURL, noRegistrasi)
	log.Printf("URL Delete Casemix: %s", url)

	req, err := http.NewRequest("DELETE", url, nil)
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
		return nil, fmt.Errorf("error dari api delete casemix: %s", string(body))
	}

	var response DeleteCasemixResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}
