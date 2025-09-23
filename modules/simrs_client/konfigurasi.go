package simrs_client

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type KonfigurasiData struct {
	Kd               int    `json:"kd"`
	Db               string `json:"db"`
	Schema           string `json:"schema"`
	GinMode          string `json:"gin_mode"`
	Env              string `json:"env"`
	LogFile          string `json:"log_file"`
	AutoMigrate      string `json:"auto_migrate"`
	Port             string `json:"port"`
	AllowOrigin      string `json:"allow_origin"`
	DbCluster        string `json:"db_cluster"`
	NatsServers      string `json:"nats_servers"`
	SimrsBaseUrl     string `json:"simrs_base_url"`
	MinioEndpoint    string `json:"minio_endpoint"`
	MinioAccessKey   string `json:"minio_access_key"`
	MinioSecretKey   string `json:"minio_secret_key"`
	MinioUseSsl      bool   `json:"minio_use_ssl"`
	MinioApiVersion  string `json:"minio_api_version"`
	MinioPort        string `json:"minio_port"`
	MinioConsolePort string `json:"minio_console_port"`
	TipeBaseUrl      string `json:"tipe_base_url"`
	IsMigrate        string `json:"is_migrate"`
	SchemaSharing    string `json:"schema_sharing"`
	DbSharing        string `json:"db_sharing"`
	Apig             string `json:"apig"`
	Token            string `json:"token"`
}

type KonfigurasiResponse struct {
	TotalRow int               `json:"total_row"`
	Data     []KonfigurasiData `json:"data"`
}

func GetKonfigurasi(baseUrl string, schema string, tipeBaseUrl string, apig string, token string) (*KonfigurasiResponse, error) {
	url := fmt.Sprintf("%s/v1.0/konfigurasi/getlist?schema=%s&tipe_base_url=%s", baseUrl, schema, tipeBaseUrl)
	log.Printf("URL Get Konfigurasi: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat request: %v", err)
	}

	// Tambahkan header Authorization berdasarkan konfigurasi apig
	AddAuthHeader(req, apig, token)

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

	var response KonfigurasiResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("gagal parsing response JSON: %v", err)
	}

	return &response, nil
}

// AddAuthHeader menambahkan header Authorization berdasarkan konfigurasi apig
func AddAuthHeader(req *http.Request, apig string, token string) {
	if apig == "apisix" && token != "" {
		req.Header.Set("Authorization", token)
	}
}
