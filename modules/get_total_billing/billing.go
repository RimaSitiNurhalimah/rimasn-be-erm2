package gettotalbilling

type BillingResponse struct {
	Tindakan         []TotalBilling `json:"tindakan"`
	Laboratorium     []TotalBilling `json:"laboratorium"`
	Radiologi        []TotalBilling `json:"radiologi"`
	BHP              []TotalBilling `json:"bhp"`
	AMHP             []TotalBilling `json:"amhp"`
	ObatRacikan      []TotalBilling `json:"obat_racikan"`
	ObatNonRacikan   []TotalBilling `json:"obat_non_racikan"`
	BarangNonFarmasi []TotalBilling `json:"barang_non_farmasi"`
	Summary          BillingSummary `json:"summary"`
}

type TotalBilling struct {
	TipeBilling      string  `json:"tipe_billing"`
	NoRegistrasi     string  `json:"no_registrasi"`
	NoSEP            string  `json:"no_sep"`
	DokterDPJP       string  `json:"dokter_dpjp"`
	NoRM             string  `json:"no_rm"`
	NamaPasien       string  `json:"nama_pasien"`
	UnitLayanan      string  `json:"unit_layanan"`
	NamaPetugasMedis *string `json:"nama_petugas_medis"`
	TipeLab          *string `json:"tipe_lab,omitempty"`
	Deskripsi        string  `json:"deskripsi"`
	JasaSarana       float64 `json:"jasa_sarana"`
	JasaPelayanan    float64 `json:"jasa_pelayanan"`
	Total            float64 `json:"total"`
}

type BillingSummary struct {
	TotalTindakan         float64 `json:"total_tindakan"`
	TotalLab              float64 `json:"total_lab"`
	TotalRadiologi        float64 `json:"total_radiologi"`
	TotalBHP              float64 `json:"total_bhp"`
	TotalAMHP             float64 `json:"total_amhp"`
	TotalObatRacikan      float64 `json:"total_obat_racikan"`
	TotalObatNonRacikan   float64 `json:"total_obat_non_racikan"`
	TotalBarangNonFarmasi float64 `json:"total_barang_non_farmasi"`
	GrandTotal            float64 `json:"grand_total"`
}

type FilterBilling struct {
	NoRegistrasi string `json:"no_registrasi"`
}
