package simrs_client

import (
	"encoding/json"
	"fmt"
	"log"
)

type BillingResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    []struct {
		KirimKasir       string `json:"kirim_kasir"`
		StatusBilling    string `json:"status_billing"`
		NoRegistrasi     string `json:"no_registrasi"`
		KdPetugasMedis   int64  `json:"kd_petugas_medis"`
		NamaPetugasMedis string `json:"nama_petugas_medis"`
		TipePetugas      string `json:"tipe_petugas"`
		TipeBilling      string `json:"tipe_billing"`
		AsalBilling      string `json:"asal_billing"`
		CreatedAt        string `json:"created_at"`
	} `json:"data"`
}

func (c *Client) GetBillingStatus(noRegistrasi string) (*BillingResponse, error) {
	endpoint := fmt.Sprintf("/v1.0/adm-layanan/unit-billing/get-by-no-registrasi/%s", noRegistrasi)

	resp, err := c.httpClient.R().Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to get billing status: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("billing status API returned status %d: %s", resp.StatusCode(), string(resp.Body()))
	}

	var billingResp BillingResponse
	if err := json.Unmarshal(resp.Body(), &billingResp); err != nil {
		return nil, fmt.Errorf("failed to decode billing response: %w", err)
	}

	log.Printf("[DEBUG] API Response: Status=%v, Message=%s, DataCount=%d",
		billingResp.Status, billingResp.Message, len(billingResp.Data))

	return &billingResp, nil
}
