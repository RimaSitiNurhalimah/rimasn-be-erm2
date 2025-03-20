package simrs_client

import (
	"encoding/json"
	"fmt"
)

type BillingResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    []struct {
		KirimKasir    string `json:"kirim_kasir"`
		StatusBilling string `json:"status_billing"`
	} `json:"data"`
}

func (c *Client) GetBillingStatus(noRegistrasi string) (*BillingResponse, error) {
	endpoint := fmt.Sprintf("/v1.0/adm-layanan/unit-billing/get-by-no-registrasi/%s", noRegistrasi)

	resp, err := c.httpClient.R().Get(c.baseURL + endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to get billing status: %w", err)
	}

	var billingResp BillingResponse
	if err := json.Unmarshal(resp.Body(), &billingResp); err != nil {
		return nil, fmt.Errorf("failed to decode billing response: %w", err)
	}

	return &billingResp, nil
}
