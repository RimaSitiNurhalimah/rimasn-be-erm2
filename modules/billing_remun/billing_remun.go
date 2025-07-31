package billingremun

type RemunBpjsTindakan struct {
	NoRegistrasi      string  `json:"no_registrasi"`
	UnitLayanan       string  `json:"unit_layanan"`
	NoSep             string  `json:"no_sep"`
	TanggalRegistrasi string  `json:"tanggal_registrasi"`
	NoRm              string  `json:"no_rm"`
	NamaPasien        string  `json:"nama_pasien"`
	CaraBayar         string  `json:"cara_bayar"`
	Dpjp              string  `json:"dpjp"`
	DokterPengganti   *string `json:"dokter_pengganti"`
	DrLab             *string `json:"dr_lab"`
	DrRadiologi       *string `json:"dr_radiologi"`
	DrUtdrs           *string `json:"dr_utdrs"`
	NamaPetugasMedis1 *string `json:"nama_petugas_medis1"`
	NamaPetugasMedis2 *string `json:"nama_petugas_medis2"`
	TipePetugas1      *string `json:"tipe_petugas1"`
	TipePetugas2      *string `json:"tipe_petugas2"`
	DeskripsiTindakan *string `json:"deskripsi_tindakan"`
	JasaSarana        *int64  `json:"jasa_sarana"`
	JasaPelayanan     *int64  `json:"jasa_pelayanan"`
	Jumlah            *int64  `json:"jumlah"`
}

type RemunUmum struct {
	NoRegistrasi      string  `json:"no_registrasi"`
	UnitLayanan       string  `json:"unit_layanan"`
	NoSep             string  `json:"no_sep"`
	TanggalRegistrasi string  `json:"tanggal_registrasi"`
	NoRm              string  `json:"no_rm"`
	NamaPasien        string  `json:"nama_pasien"`
	CaraBayar         string  `json:"cara_bayar"`
	Dpjp              string  `json:"dpjp"`
	DokterPengganti   *string `json:"dokter_pengganti"`
	DrLab             *string `json:"dr_lab"`
	DrRadiologi       *string `json:"dr_radiologi"`
	DrUtdrs           *string `json:"dr_utdrs"`
	NamaPetugasMedis1 *string `json:"nama_petugas_medis1"`
	NamaPetugasMedis2 *string `json:"nama_petugas_medis2"`
	TipePetugas1      *string `json:"tipe_petugas1"`
	TipePetugas2      *string `json:"tipe_petugas2"`
	DeskripsiTindakan *string `json:"deskripsi_tindakan"`
	JasaSarana        *int64  `json:"jasa_sarana"`
	JasaPelayanan     *int64  `json:"jasa_pelayanan"`
	Jumlah            *int64  `json:"jumlah"`
}

type SpriToRanap struct {
	NoRegistrasi   string `json:"no_registrasi"`
	NoSepRanap     string `json:"no_sep_ranap"`
	TanggalSpri    string `json:"tanggal_spri"`
	NoRm           string `json:"no_rm"`
	NamaPasien     string `json:"nama_pasien"`
	CaraBayarRanap string `json:"cara_bayar_ranap"`
	CaraBayarAsal  string `json:"cara_bayar_asal"`
	KdInstalasi    int    `json:"kd_instalasi"`
	JenisInstalasi string `json:"jenis_instalasi"`
	NoregAsal      string `json:"noreg_asal"`
	SepAsal        string `json:"sep_asal"`
	NoSpri         string `json:"no_spri"`
}

type RemunFarmasi struct {
	NoRegistrasi      string   `json:"no_registrasi"`
	UnitLayanan       string   `json:"unit_layanan"`
	NoSep             string   `json:"no_sep"`
	TanggalRegistrasi string   `json:"tanggal_registrasi"`
	NoRm              string   `json:"no_rm"`
	NamaPasien        string   `json:"nama_pasien"`
	CaraBayar         string   `json:"cara_bayar"`
	Dpjp              string   `json:"dpjp"`
	DokterPengganti   *string  `json:"dokter_pengganti"`
	NamaPetugasMedis1 *string  `json:"nama_petugas_medis1"`
	NamaPetugasMedis2 *string  `json:"nama_petugas_medis2"`
	TipePetugas1      *string  `json:"tipe_petugas1"`
	TipePetugas2      *string  `json:"tipe_petugas2"`
	TipeOrder         string   `json:"tipe_order"`
	JasaSarana        *float64 `json:"jasa_sarana"`
	JasaPelayanan     *float64 `json:"jasa_pelayanan"`
	Jumlah            *float64 `json:"jumlah"`
}
