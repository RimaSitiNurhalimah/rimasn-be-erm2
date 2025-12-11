package modules

import (
	"be-erm/helper"
	"be-erm/modules/adime"
	allpasien "be-erm/modules/all_pasien"
	asesmenawaligd "be-erm/modules/asesmen_awal_igd"
	asesmen_keperawatan "be-erm/modules/asesmen_awal_keperawatan_gawat_darurat"
	asesmenawalkeperawatanrawatinapjantung "be-erm/modules/asesmen_awal_keperawatan_rawat_inap_jantung"
	asesmenawalmedisdpjp "be-erm/modules/asesmen_awal_medis_dpjp"
	"be-erm/modules/asesmen_awal_medis_kebidanan"
	asesmendokterpolitht "be-erm/modules/asesmen_dokter_poli_tht"
	"be-erm/modules/asesmen_kefarmasian"
	asesmenlanjutanrawatjalandokter "be-erm/modules/asesmen_lanjutan_rawat_jalan_dokter"
	asesmenlanjutanrawatjalanperawat "be-erm/modules/asesmen_lanjutan_rawat_jalan_perawat"
	asesmenlanjutanrjpsikologi "be-erm/modules/asesmen_lanjutan_rj_psikologi"
	asesmenpopulasikhususgangguanemosional "be-erm/modules/asesmen_populasi_khusus_gangguan_emosional"
	asesmenpopulasitertentu "be-erm/modules/asesmen_populasi_tertentu"
	"be-erm/modules/askep_hemodialisa"
	assesmenawalmedis "be-erm/modules/assesmen_awal_medis"
	assesmenawalrehabmedis "be-erm/modules/assesmen_awal_rehab_medis"
	barthelindeksmcu "be-erm/modules/barthel_indeks_mcu"
	berkasdigital "be-erm/modules/berkas_digital"
	billingbarang "be-erm/modules/billing_barang"
	billingrekammedis "be-erm/modules/billing_rekam_medik"
	billingremun "be-erm/modules/billing_remun"
	billingsarana "be-erm/modules/billing_sarana"
	blankorujukanrsLainJantung "be-erm/modules/blanko_rujukan_rs_lain_jantung"
	catatan_edukasi "be-erm/modules/catatan_edukasi_gizi"
	catatanedukasiterintegrasipasien "be-erm/modules/catatan_edukasi_terintegrasi_pasien"
	catatankegiatanpasieninstalasiradioterapi "be-erm/modules/catatan_kegiatan_pasien_instalasi_radioterapi"
	catatanperkembanganpasienterintegrasi "be-erm/modules/catatan_perkembangan_pasien_terintegrasi"
	ceklistKeselamatanPasienJantung "be-erm/modules/ceklist_keselamatan_pasien_jantung"
	cheklist "be-erm/modules/cheklist_planning_brakhiterapi"
	"be-erm/modules/cppt"
	dokterpenanggungjawabpelayanandpjpjantung "be-erm/modules/dokter_penanggung_jawab_pelayanan_dpjp_jantung"
	edukasi_pasien "be-erm/modules/edukasi_pasien_gizi"
	evaluasipraanestesijantung "be-erm/modules/evaluasi_pra_anestesi_jantung"
	formrekonsiliasijantung "be-erm/modules/form_rekonsiliasi_obat_jantung"
	formulirPembatalanOperasiInstalasiBedahSentralJantung "be-erm/modules/formulir_pembatalan_operasi_instalasi_bedah_sentral_jantung"
	formulirrawatjalanlayanankedokteranfisikmcu "be-erm/modules/formulir_rawat_jalan_layanan_kedokteran_fisik_mcu"
	"be-erm/modules/formulir_rujukan_pindah_penderitaan_tb"
	hasilpemeriksaanbedahmcu "be-erm/modules/hasil_pemeriksaaan_bedah_mcu"
	hasilpemeriksaangigimcu "be-erm/modules/hasil_pemeriksaan_gigi_mcu"
	"be-erm/modules/hasil_pemeriksaan_laboratorium"
	hasilpemeriksaanmantouxtestmcu "be-erm/modules/hasil_pemeriksaan_mantoux_test_mcu"
	"be-erm/modules/hasil_pemeriksaan_mcu"
	hasilpemeriksaanobgynmcu "be-erm/modules/hasil_pemeriksaan_obgyn_mcu"
	screeningtbanak "be-erm/modules/hasil_pemeriksaan_screaning_tb_anak"
	informedconsent "be-erm/modules/informed_consent"
	keterangandokterthtmcu "be-erm/modules/keterangan_dokter_tht_mcu"
	"be-erm/modules/laporan_icd_10"
	laporan_igd_sirs "be-erm/modules/laporan_igd_sirs"
	laporanindekspenyakit "be-erm/modules/laporan_indeks_penyakit"
	laporankematianpenyakit "be-erm/modules/laporan_kematian_penyakit"
	laporankemenkes "be-erm/modules/laporan_kemenkes"
	laporanOperasiJantung "be-erm/modules/laporan_operasi_jantung"
	laporanoperasilokalanestesijantung "be-erm/modules/laporan_operasi_lokal_anestesi_jantung"
	laporanranapsirs "be-erm/modules/laporan_ranap_sirs"
	laporanrl36 "be-erm/modules/laporan_rl_36"
	laporanrl37 "be-erm/modules/laporan_rl_37"
	laporanruangan "be-erm/modules/laporan_ruangan"
	laporantindakankhusus "be-erm/modules/laporan_tindakan_khusus"
	"be-erm/modules/mini_nutrional_assessment"
	"be-erm/modules/order_ambulance"
	orderamhp "be-erm/modules/order_amhp"
	orderbhp "be-erm/modules/order_bhp"
	"be-erm/modules/order_cathlab"
	order_forensik_v01 "be-erm/modules/order_forensik"
	order_lab "be-erm/modules/order_lab_pk"
	billingdarah "be-erm/modules/order_transfusi_darah"
	parusitologi "be-erm/modules/paru_sitologi"
	"be-erm/modules/pasien_cathlab"
	pasieninsentivecare "be-erm/modules/pasien_insentive_care"
	pasienkonsul "be-erm/modules/pasien_konsul"
	"be-erm/modules/pasien_operasi"
	pasienrawatbersama "be-erm/modules/pasien_rawat_bersama"
	pemeriksaanbronkoskopi "be-erm/modules/pemeriksaan_bronkoskopi"
	pemeriksaanfungsi_faal_paru "be-erm/modules/pemeriksaan_fungsi_faal_paru"
	permintaan_makanan "be-erm/modules/permintaan_makanan_gizi"
	permohonanlaboratoriumtb "be-erm/modules/permohonan_laboratorium_tb"
	skrining_gizi_mst "be-erm/modules/skrining_gizi_mst"
	skrininglanjutan "be-erm/modules/skrining_lanjutan"
	"be-erm/modules/skrining_risiko_malnutrisi"
	"strings"

	// pengkajianawalpsikiatri "be-erm/modules/pengkajian_awal_psikiatri"
	laporanbrakhiterapiovoid "be-erm/modules/laporan_brakhiterapi_ovoid"
	lembarobservasijantung "be-erm/modules/lembar_observasi_jantung"
	pengkajianasesmenawalrjpsikologi "be-erm/modules/pengkajian_asesmen_awal_rj_psikologi"
	pengkajianawalpsikiatri "be-erm/modules/pengkajian_awal_psikiatri"
	pengkajianharianpasienradiasi "be-erm/modules/pengkajian_harian_pasien_radiasi"
	pengkajiankebutuhanedukasi "be-erm/modules/pengkajian_kebutuhan_edukasi"
	pengkajianpasientiroid "be-erm/modules/pengkajian_pasien_tiroid"
	pengkajianrawatjalanmata "be-erm/modules/pengkajian_rawat_jalan_mata"
	pengkajiansebelumsedasijantung "be-erm/modules/pengkajian_sebelum_sedasi_jantung"
	"be-erm/modules/peresepan_hemodialisa"
	rencanakeperawatanjantung "be-erm/modules/rencana_keperawatan_jantung"
	"be-erm/modules/rencana_kontrol"
	"be-erm/modules/rencana_kontrol_pasien_umum"
	resepkacamata "be-erm/modules/resep_kaca_mata"
	resumemedishemodialisa "be-erm/modules/resume_medis_hemodialisa"
	resumemedisrawatinap "be-erm/modules/resume_medis_rawat_inap"
	"be-erm/modules/riwayat_kunjungan"
	"be-erm/modules/surat_rujukan"
	"be-erm/modules/thallasemia"
	tindakanbrakhiterapiintrakaviter "be-erm/modules/tindakan_brakhiterapi_intrakaviter"
	tindakanKeperawatanKebutuhanDasarManusiaJantung "be-erm/modules/tindakan_keperawatan_kebutuhan_dasar_manuasia_jantung"
	tindakanKeperawatanKeseimbanganCairanJantung "be-erm/modules/tindakan_keperawatan_keseimbangan_cairan_jantung"
	tindakankeperawatankolaborasicpojantung "be-erm/modules/tindakan_keperawatan_kolaborasi_cpo_jantung"
	tindakankeperawatantandavitaljantung "be-erm/modules/tindakan_keperawatan_tanda_vital_jantung"

	verifikasiclaimbpjs "be-erm/modules/verifikasi_claim_bpjs"
	"log"

	// "be-erm/modules/order_lab_mi"
	// "be-erm/modules/order_lab_pa"
	asesmenawalkeperawatanrawatjalan "be-erm/modules/asesmen_awal_keperawatan_rawat_jalan"
	asesmenkeperawataninstalasigawatdarurat "be-erm/modules/asesmen_keperawatan_instalasi_gawat_darurat"
	asesmenulangpenatalaksanaannyeri "be-erm/modules/asesmen_ulang_penatalaksanaan_nyeri"
	catatanedukasiterintegrasipasienkeluarga "be-erm/modules/catatan_edukasi_terintegrasi_pasien_keluarga"
	catatankeperawatanperioperatif "be-erm/modules/catatan_keperawatan_peri_operatif"
	catatanpemindahanpasienantarruangan "be-erm/modules/catatan_pemindahan_pasien_antar_ruangan"
	cheklistkeselamatanpasien "be-erm/modules/cheklist_keselamatan_pasien"
	formpenandalokasioperasipria "be-erm/modules/form_penanda_lokasi_operasi_pria"
	formulirgeneralconsent "be-erm/modules/formulir_general_consent"
	formulirpembatalanoperasi "be-erm/modules/formulir_pembatalan_operasi"
	formulir_rj_fisik_rehab "be-erm/modules/formulir_rj_fisik_rehab"
	formulirtandaterimaleaflet "be-erm/modules/formulir_tanda_terima_leaflet"
	hasilpemeriksaanekgmcu "be-erm/modules/hasil_pemeriksaan_ekg_mcu"
	hasilpemeriksaankulitkelaminmcu "be-erm/modules/hasil_pemeriksaan_kulit_kelamin_mcu"
	hasilpemeriksaanspirometrimcu "be-erm/modules/hasil_pemeriksaan_spirometri_mcu"
	laporanpengujiankesehatanmcu "be-erm/modules/laporan_pengujian_kesehatan_mcu"
	lembarkonsultasi "be-erm/modules/lembar_konsultasi"
	order_obat_v02 "be-erm/modules/order_obat_v02"
	"be-erm/modules/order_operasi"
	order_radiologi "be-erm/modules/order_radiologi"
	pasienhemodialisa "be-erm/modules/pasien_hemodialisa"
	pasienigd "be-erm/modules/pasien_igd"
	pasienkemoterapi "be-erm/modules/pasien_kemoterapi"
	pasienmcu "be-erm/modules/pasien_mcu"
	pasienradiologi "be-erm/modules/pasien_radiologi"
	pasienradioterapi "be-erm/modules/pasien_radioterapi"
	pasienrawatinap "be-erm/modules/pasien_rawat_inap"
	"be-erm/modules/pasien_rawat_jalan"
	pasienrehabilitasimedis "be-erm/modules/pasien_rehabilitasi_medis"
	pemeriksaanklinisneuorologimcu "be-erm/modules/pemeriksaan_klinis_neuorologi_mcu"
	pemeriksaanlabmkmcu "be-erm/modules/pemeriksaan_lab_mk_mcu"
	pengkajiananak "be-erm/modules/pengkajian_anak"
	pengkajianawalhemodialisa "be-erm/modules/pengkajian_awal_hemodialisa"
	pengkajianawalkeperawatanrawatinapjantung "be-erm/modules/pengkajian_awal_keperawatan_rawat_inap_jantung"
	pengkajianbedah "be-erm/modules/pengkajian_bedah"
	pengkajianbidan "be-erm/modules/pengkajian_bidan"
	"be-erm/modules/pengkajian_non_bedah"
	pengkajiannyerikomprehensif "be-erm/modules/pengkajian_nyeri_komprehensif"
	pengkajianobgin "be-erm/modules/pengkajian_obgin"
	pengkajianrisikojatuhdewasa "be-erm/modules/pengkajian_risiko_jatuh_dewasa"
	permintaanlaboratorium "be-erm/modules/permintaan_laboratorium"
	permintaanlaboratoriummcu "be-erm/modules/permintaan_laboratorium_mcu"
	permintaanpemeriksaanradiologi "be-erm/modules/permintaan_pemeriksaan_radiologi"
	permintaanpemeriksaanradiologijantung "be-erm/modules/permintaan_pemeriksaan_radiologi_jantung"
	permintaanpemeriksaanradiologimcu "be-erm/modules/permintaan_pemeriksaan_radiologi_mcu"
	permintaanpemeriksaansitologimcu "be-erm/modules/permintaan_pemeriksaan_sitologi_mcu"
	resumemedisjantung "be-erm/modules/resume_medis_jantung"
	ringkasanmasukkeluarpasienrawatinap "be-erm/modules/ringkasan_masuk_keluar_pasien_rawat_inap"
	"be-erm/modules/spri"
	statusanestesijantung "be-erm/modules/status_anestesi_jantung"
	statuspasieninstalasiRadioterapi "be-erm/modules/status_pasien_instalasi_radioterapi"
	suratketeranganhasilpemeriksaanmatamcu "be-erm/modules/surat_keterangan_hasil_pemeriksaan_mata_mcu"
	suratketeranganscreeningtbanakmcu "be-erm/modules/surat_keterangan_screening_tb_anak_mcu"
	suratkontrol "be-erm/modules/surat_kontrol"
	suratmasukkeperawatan "be-erm/modules/surat_masuk_keperawatan"
	suratpemeriksaanmata "be-erm/modules/surat_pemeriksaan_mata"
	suratpengembalianpasienselesairadiasi "be-erm/modules/surat_pengembalian_pasien_selesai_radiasi"
	"be-erm/modules/tindakan"
	tindakan_perawat_v01 "be-erm/modules/tindakan_perawat_v01"
	triase_v01 "be-erm/modules/triase_v01"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type Modules interface {
	Init()
}

type modules struct {
	router  *gin.Engine
	db      *gorm.DB
	nc      *nats.Conn
	version string
	config  *helper.Config
}

func NewModules(router *gin.Engine, db *gorm.DB, nc *nats.Conn, version string, config *helper.Config) Modules {
	if nc == nil || !nc.IsConnected() {
		log.Fatal("NATS connection is not established")
	}
	return &modules{
		router:  router,
		db:      db,
		nc:      nc,
		version: version,
		config:  config,
	}
}

func (m *modules) Init() {
	api := m.router.Group("/")
	cppt.NewCpptServer(api, m.db, m.nc).Init()
	adime.NewAdimeServer(api, m.db, m.nc).Init()
	tindakan.NewTindakanServer(api, m.db, m.nc).Init()
	tindakan_perawat_v01.NewTindakanPerawatServer(api, m.db, m.nc, m.version).Init()
	spri.NewSpriServer(api, m.db, m.nc).Init()
	suratkontrol.NewSuratKontrolServer(api, m.db, m.nc).Init()
	triase_v01.NewTriaseServer(api, m.db, m.nc, m.version, m.config).Init()
	pengkajiananak.NewPengkajianAnakServer(api, m.db).Init()
	pengkajianawalhemodialisa.NewPengkajianAwalHemodialisaServer(api, m.db).Init()
	pengkajian_non_bedah.NewPengkajianNonBedahServer(api, m.db).Init()
	pengkajianbidan.NewPengkajianBidanServer(api, m.db, m.version).Init()
	pengkajianbedah.NewPengkajianBedahServer(api, m.db).Init()
	order_radiologi.NewOrderRadiologiServer(api, m.db, m.nc, m.version).Init()
	order_obat_v02.NewOrderObatServer(api, m.db, m.nc, m.version).Init()
	order_operasi.NewOrderOperasiServer(api, m.db, m.nc, m.version).Init()
	// order_lab_mi.NewOrderLabMiServer(api, m.db, m.nc, m.version).Init()
	// order_lab_pa.NewOrderLabPaServer(api, m.db, m.nc, m.version).Init()
	order_lab.NewOrderLabPkServer(api, m.db, m.nc, m.version).Init()
	order_ambulance.NewOrderAmbuServer(api, m.db, m.nc, m.version).Init()
	pasien_rawat_jalan.NewPasienRawatJalanServer(api, m.db, m.nc, m.config).Init()
	pasienrehabilitasimedis.NewPasienRehabilitasiMedisServer(api, m.db, m.nc, m.config).Init()
	pasienmcu.NewPasienMCUServer(api, m.db, m.nc).Init()
	pasienradiologi.NewPasienRadiologiServer(api, m.db, m.nc).Init()
	pasienrawatinap.NewPasienRawatInapServer(api, m.db, m.nc, m.config).Init()
	pasienradioterapi.NewPasienRadioterapiServer(api, m.db, m.nc, m.config).Init()
	pasienkemoterapi.NewPasienKemoterapiServer(api, m.db, m.nc, m.config).Init()
	pasienhemodialisa.NewPasienHemodialisaServer(api, m.db, m.nc, m.config).Init()
	pasienigd.NewPasienIGDServer(api, m.db, m.nc, m.config).Init()
	billingbarang.NewBillingBarangServer(api, m.db).Init()
	billingsarana.NewBillingSaranaServer(api, m.db).Init()
	pasienkonsul.NewPasienKonsulServer(api, m.db, m.version, m.nc).Init()
	pasienrawatbersama.NewPasienRawatBersamaServer(api, m.db, m.version, m.nc).Init()
	orderbhp.NewOrderBhpServer(api, m.db, m.nc, m.version).Init()
	orderamhp.NewOrderAmhpServer(api, m.db, m.nc, m.version).Init()
	pasien_operasi.NewPasienOperasiServer(api, m.db, m.nc, m.version).Init()
	billingdarah.NewOrderTransfusiDarahServer(api, m.db, m.nc, m.version).Init()
	asesmen_keperawatan.NewAsesmenAwalKeperawatanGawatDaruratServer(api, m.db).Init()
	assesmenawalmedis.NewAsesmenAwalMedisServer(api, m.db).Init()
	asesmenawaligd.NewAsesmenAwalIgdServer(api, m.db).Init()
	billingrekammedis.NewBillingRekamMedikServer(api, m.db, m.version).Init()
	askep_hemodialisa.NewAskepHdServer(api, m.db).Init()
	peresepan_hemodialisa.NewPeresepanHemodialisaServer(api, m.db).Init()
	resumemedisrawatinap.NewResumeMedisRawatInapServer(api, m.db).Init()
	rencana_kontrol.NewRencanaKontrolServer(api, m.db, m.nc).Init()
	laporankemenkes.NewLaporanKemenkesServer(api, m.db, m.nc).Init()
	berkasdigital.NewBerkasDigitalServer(api, m.db).Init()
	asesmenawalmedisdpjp.NewAsesmenAwalMedisDpjpServer(api, m.db).Init()
	order_cathlab.NewOrderCathlabServer(api, m.db, m.nc, m.version).Init()
	pasien_cathlab.NewPasienCathlabServer(api, m.db, m.nc, m.version).Init()
	asesmen_awal_medis_kebidanan.NewAsesmenAwalMedisKebidananServer(api, m.db).Init()
	pasieninsentivecare.NewPasienInsentiveCareServer(api, m.db, m.nc, m.config).Init()
	assesmenawalrehabmedis.NewAsesmenAwalRehabMedisServer(api, m.db).Init()
	verifikasiclaimbpjs.NewVerifikasiClaimBPJSServer(api, m.db).Init()
	order_forensik_v01.NewOrderForensikServer(api, m.db, m.nc, m.version).Init()
	surat_rujukan.NewSuratRujukanServer(api, m.db, m.nc).Init()
	suratpengembalianpasienselesairadiasi.NewSuratPengembalianPasienSelesaiRadiasiServer(api, m.db).Init()
	rencana_kontrol_pasien_umum.NewRencanaKontrolPasienUmumServer(api, m.db, m.nc).Init()
	riwayat_kunjungan.NewRiwayatKunjunganServer(api, m.db).Init()
	thallasemia.NewThallasemiaServer(api, m.db).Init()
	pengkajianawalpsikiatri.NewPengkajianAwalPsikiatriServer(api, m.db).Init()
	pengkajianasesmenawalrjpsikologi.NewPengkajianAwalRJPsiologiServer(api, m.db).Init()
	asesmenlanjutanrjpsikologi.NewAsesmenLanjutanRJPsikologiServer(api, m.db).Init()
	asesmenlanjutanrawatjalanperawat.NewAsesmenLanjutanRawatJalanPerawatServer(api, m.db).Init()
	asesmenlanjutanrawatjalandokter.NewAsesmenLanjutanRawatJalanDokterServer(api, m.db).Init()
	resepkacamata.NewResepKacaMataServer(api, m.db).Init()
	pengkajiankebutuhanedukasi.NewPengkajianKebutuhanEdukasiServer(m.router, m.db).Init()
	laporanindekspenyakit.NewLaporanIndeksPenyakitServer(api, m.db, m.nc, m.config).Init()
	laporankematianpenyakit.NewLaporanKematianPenyakitServer(api, m.db).Init()
	billingremun.NewBillingRemunServer(m.router, m.db).SetupRoutes(m.router)
	resumemedishemodialisa.NewResumeMedisHemodialisaServer(api, m.db).Init()
	pengkajianpasientiroid.NewPengkajianPasienTiroidServer(api, m.db, m.nc).Init()
	informedconsent.NewInformedConsentServer(api, m.db, m.nc, m.version).Init()
	cheklist.NewCheklistPlanningBrakhiterapiServer(api, m.db, m.nc).Init()
	pengkajianharianpasienradiasi.NewPengkajianHarianPasienRadiasiServer(api, m.db, m.nc).Init()
	asesmenpopulasitertentu.NewAsesmenPopulasiTertentuServer(api, m.db).Init()
	tindakanbrakhiterapiintrakaviter.NewTindakanBrakhiterapiIntrakaviterServer(api, m.db).Init()
	laporanbrakhiterapiovoid.NewLaporanBrakhiterapiOvoidServer(api, m.db).Init()
	statuspasieninstalasiRadioterapi.NewStatusPasienInstalasiRadioterapiServer(api, m.db).Init()
	asesmen_kefarmasian.NewAsesmenKefarmasianServer(api, m.db).Init()
	allpasien.NewAllPasienServer(api, m.db, m.nc, m.config).Init()
	laporanruangan.NewLaporanRuanganServer(api, m.db, m.nc).Init()
	skrininglanjutan.NewSkriningLanjutanServer(api, m.db).Init()
	skrining_gizi_mst.NewSkriningGiziMSTServer(api, m.db).Init()
	formulir_rujukan_pindah_penderitaan_tb.NewFormulirRujukanPindahPenderitaanTBServer(api, m.db).Init()
	hasil_pemeriksaan_laboratorium.NewHasilPemeriksaanLaboratoriumServer(api, m.db).Init()
	permohonanlaboratoriumtb.NewPermohonanLaboratoriumTBServer(api, m.db).Init()
	pemeriksaanbronkoskopi.NewPemeriksaanBronkoskopiServer(api, m.db, m.version, m.nc).Init()
	parusitologi.NewPemeriksaanParuSitologiServer(api, m.db, m.version, m.nc).Init()
	pemeriksaanfungsi_faal_paru.NewPemeriksaanFungsiFaalParuServer(api, m.db, m.version, m.nc).Init()
	screeningtbanak.NewScreeningTbAnakServer(api, m.db, m.version, m.nc).Init()
	mini_nutrional_assessment.NewMiniNutritionalAssessmentServer(api, m.db).Init()
	catatankegiatanpasieninstalasiradioterapi.NewCatatanKegiatanPasienInstalasiRadioterapiServer(api, m.db, m.nc).Init()
	catatanedukasiterintegrasipasien.NewCatatanEdukasiTerintegrasiPasienServer(api, m.db, m.nc, m.version).Init()
	catatanperkembanganpasienterintegrasi.NewCatatanPerkembanganPasienTerintegrasiServer(api, m.db, m.nc).Init()
	asesmenawalkeperawatanrawatjalan.NewAsesmenAwalKeperawatanRawatJalanServer(api, m.db).Init()
	catatan_edukasi.NewCatatanEdukasiServer(api, m.db).Init()
	edukasi_pasien.NewEdukasiPasienServer(api, m.db).Init()
	skrining_risiko_malnutrisi.NewSkriningRisikoMalnutrisiServer(api, m.db).Init()
	suratpemeriksaanmata.NewSuratPemeriksaanMataServer(api, m.db).Init()
	permintaan_makanan.NewPermintaanMakananServer(api, m.db, m.nc).Init()
	laporan_icd_10.NewLaporanIcd10Server(api, m.db, m.config).Init()
	pengkajianobgin.NewPengkajianObginServer(api, m.db).Init()
	pengkajianrawatjalanmata.NewPengkajianRawatJalanMataServer(api, m.db, m.nc).Init()
	asesmenpopulasikhususgangguanemosional.NewAsesmenPopulasiKhususGangguanEmosionalServer(api, m.db).Init()
	permintaanpemeriksaanradiologi.NewPermintaanPemeriksaanRadiologiServer(api, m.db).Init()
	asesmendokterpolitht.NewAsesmenDokterPoliThtServer(api, m.db, m.nc).Init()
	blankorujukanrsLainJantung.NewBlankoRujukanRsLainJantungServer(api, m.db, m.nc).Init()
	formulirPembatalanOperasiInstalasiBedahSentralJantung.NewFormulirPembatalanOperasiInstalasiBedahSentralJantungServer(api, m.db, m.nc).Init()
	ceklistKeselamatanPasienJantung.NewCeklistKeselamatanPasienJantungServer(api, m.db, m.nc).Init()
	laporanOperasiJantung.NewLaporanOperasiJantungServer(api, m.db, m.nc).Init()
	pengkajiansebelumsedasijantung.NewPengkajianSebelumSedasiJantungServer(api, m.db, m.nc).Init()
	statusanestesijantung.NewStatusAnestesiJantungServer(api, m.db, m.nc).Init()
	laporanoperasilokalanestesijantung.NewLaporanOperasiLokalAnestesiJantungServer(api, m.db, m.nc).Init()
	formrekonsiliasijantung.NewFormRekonsiliasiObatJantungServer(api, m.db, m.nc, m.version).Init()
	evaluasipraanestesijantung.NewEvaluasiPraAnestesiJantungServer(api, m.db, m.nc, m.version).Init()
	tindakanKeperawatanKeseimbanganCairanJantung.NewTindakanKeperawatanKeseimbanganCairanJantungServer(api, m.db, m.nc, m.version).Init()
	tindakanKeperawatanKebutuhanDasarManusiaJantung.NewTindakanKeperawatanKebutuhanDasarManusiaJantungServer(api, m.db, m.nc, m.version).Init()
	tindakankeperawatankolaborasicpojantung.NewTindakanKeperawatanKolaborasiCPOJantungServer(api, m.db, m.nc, m.version).Init()
	lembarobservasijantung.NewLembarObservasiJantungServer(api, m.db, m.nc, m.version).Init()
	tindakankeperawatantandavitaljantung.NewTindakanKeperawatanTandaVitalJantungServer(api, m.db, m.nc, m.version).Init()
	rencanakeperawatanjantung.NewRencanaKeperawatanJantungServer(api, m.db, m.nc).Init()
	asesmenawalkeperawatanrawatinapjantung.NewAsesmenAwalKeperawatanRawatInapJantungServer(api, m.db, m.nc, m.version).Init()
	dokterpenanggungjawabpelayanandpjpjantung.NewDokterPenanggungJawabPelayananDpjpJantungServer(api, m.db, m.nc, m.version).Init()
	laporan_igd_sirs.NewLaporanIgdSirsServer(api, m.db, m.nc).Init()
	laporanranapsirs.NewLaporanRanapSirsServer(api, m.db, m.nc).Init()
	laporantindakankhusus.NewLaporanTindakanKhususServer(api, m.db, m.nc).Init()
	laporanrl36.NewLaporanRL36Server(api, m.db, m.nc).Init()
	laporanrl37.NewLaporanRL37Server(api, m.db, m.nc).Init()
	pengkajianawalkeperawatanrawatinapjantung.NewPengkajianAwalKeperawatanRawatInapJantungServer(api, m.db, m.nc).Init()
	permintaanpemeriksaanradiologijantung.NewPermintaanPemeriksaanRadiologiJantungServer(api, m.db, m.nc).Init()
	pengkajiannyerikomprehensif.NewPengkajianNyeriKomprehensifServer(api, m.db).Init()
	ringkasanmasukkeluarpasienrawatinap.NewRingkasanMasukKeluarPasienRawatInapServer(api, m.db).Init()
	pengkajianrisikojatuhdewasa.NewPengkajianRisikoJatuhDewasaServer(api, m.db).Init()
	formulirgeneralconsent.NewFormulirGeneralConsentServer(api, m.db).Init()
	suratmasukkeperawatan.NewSuratMasukKeperawatanServer(api, m.db).Init()
	lembarkonsultasi.NewLembarKonsultasiServer(api, m.db).Init()
	catatanedukasiterintegrasipasienkeluarga.NewCatatanEdukasiTerintegrasiPasienKeluargaServer(api, m.db).Init()
	formulirpembatalanoperasi.NewFormulirPembatalanOperasiServer(api, m.db).Init()
	catatankeperawatanperioperatif.NewCatatanKeperawatanPeriOperatifServer(api, m.db).Init()
	cheklistkeselamatanpasien.NewCheklistKeselamatanPasienServer(api, m.db).Init()
	formulirtandaterimaleaflet.NewFormulirTandaTerimaLeafletServer(api, m.db).Init()
	asesmenulangpenatalaksanaannyeri.NewAsesmenUlangPenatalaksanaanNyeriServer(api, m.db).Init()
	catatanpemindahanpasienantarruangan.NewCatatanPemindahanPasienAntarRuanganServer(api, m.db).Init()
	permintaanlaboratorium.NewPermintaanLaboratoriumServer(api, m.db).Init()
	formpenandalokasioperasipria.NewFormPenandaLokasiOperasiPriaServer(api, m.db).Init()
	resumemedisjantung.NewResumeMedisJantungServer(api, m.db).Init()
	asesmenkeperawataninstalasigawatdarurat.NewAsesmenKeperawatanInstalasiGawatDaruratServer(api, m.db).Init()
	hasilpemeriksaanspirometrimcu.NewHasilPemeriksaanSpirometriMCUServer(api, m.db).Init()
	hasilpemeriksaanobgynmcu.NewHasilPemeriksaanObgynMcuServer(api, m.db, m.nc).Init()
	hasilpemeriksaanbedahmcu.NewHasilPemeriksaanBedahMcuServer(api, m.db, m.nc).Init()
	formulir_rj_fisik_rehab.NewLayananKedokteranFisikDanRehabilitasiMcuServer(api, m.db).Init()
	hasilpemeriksaankulitkelaminmcu.NewHasilPemeriksaanKulitKelaminMCUServer(api, m.db).Init()
	suratketeranganhasilpemeriksaanmatamcu.NewSuratKeteranganHasilPemeriksaanMataMCUServer(api, m.db).Init()
	permintaanpemeriksaanradiologimcu.NewPermintaanPemeriksaanRadiologiMCUServer(api, m.db).Init()
	permintaanpemeriksaansitologimcu.NewPermintaanPemeriksaanSitologiMcuServer(api, m.db, m.nc).Init()
	pemeriksaanlabmkmcu.NewPemeriksaanLabMkMcuServer(api, m.db, m.nc).Init()
	hasilpemeriksaangigimcu.NewHasilPemeriksaanGigiMcuServer(api, m.db, m.nc, m.version).Init()
	hasilpemeriksaanmantouxtestmcu.NewHasilPemeriksaanMantouxTestMcuServer(api, m.db, m.nc, m.version).Init()
	permintaanlaboratoriummcu.NewPermintaanLaboratoriumMcuServer(api, m.db, m.nc, m.version).Init()
	formulirrawatjalanlayanankedokteranfisikmcu.NewFormulirRawatJalanLayananKedokteranFisikMcuServer(api, m.db, m.nc, m.version).Init()
	hasilpemeriksaanekgmcu.NewHasilPemeriksaanEKGMCUServer(api, m.db).Init()
	laporanpengujiankesehatanmcu.NewLaporanPengujianKesehatanMCUServer(api, m.db).Init()
	barthelindeksmcu.NewBarthelIndeksMcuServer(api, m.db, m.nc, m.version).Init()
	keterangandokterthtmcu.NewKeteranganDokterThtMcuServer(api, m.db, m.nc, m.version).Init()
	suratketeranganscreeningtbanakmcu.NewSuratKeteranganScreeningTBAnakMCUServer(api, m.db).Init()
	pemeriksaanklinisneuorologimcu.NewPemeriksaanKlinisNeuorologiMCUServer(api, m.db).Init()
	hasil_pemeriksaan_mcu.NewHasilPemeriksaanMCUServer(api, m.db).Init()
}

type Version interface {
	Run()
}

type version struct {
	config *helper.Config
	router *gin.Engine
	db     *gorm.DB
	nc     *nats.Conn
}

func NewVersion(config *helper.Config, router *gin.Engine, nc *nats.Conn) Version {
	db := helper.OpenDBResolverWithReplica(config.DB, strings.Split(config.DbCluster, ","), "erm")
	return &version{
		config: config,
		router: router,
		db:     db,
		nc:     nc,
	}
}

func (v *version) Run() {
	if v.config.AutoMigrate == "on" {
		v.db.Exec("CREATE SCHEMA IF NOT EXISTS " + v.config.SCHEMA)
		v.db.Exec("SET search_path TO " + v.config.SCHEMA)

		err := v.db.AutoMigrate(
			&spri.Spri{},
			&tindakan.Tindakan{},
			&cppt.Cppt{},
			&adime.Adime{},
			&pasien_rawat_jalan.PasienRawatJalan{},
			&pasienrawatinap.PasienRawatInap{},
			&pasienigd.PasienIgd{},
			&pengkajiananak.PengkajianAnak{},
			&pengkajian_non_bedah.PengkajianNonBedah{},
			&order_radiologi.OrderRadiologi{},
			&order_radiologi.TindakanOrderRadiologi{},
			&thallasemia.Thallasemia{},
			&pengkajianasesmenawalrjpsikologi.PengkajianAwalAsesmenRJPsikologi{},
			&asesmenlanjutanrjpsikologi.AsesmenLanjutanRJPsikologi{},
			&pengkajiankebutuhanedukasi.PengkajianKebutuhanEdukasi{},
			&pengkajianpasientiroid.PengkajianPasienTiroid{},
			&informedconsent.InformedConsent{},
			&cheklist.CheklistPlanningBrakhiterapi{},
			&pengkajianharianpasienradiasi.PengkajianHarianPasienRadiasi{},
			&asesmenpopulasitertentu.AsesmenPopulasiTertentu{},
			&tindakanbrakhiterapiintrakaviter.TindakanBrakhiterapiIntrakaviter{},
			&laporanbrakhiterapiovoid.LaporanBrakhiterapiOvoid{},
			&statuspasieninstalasiRadioterapi.StatusPasienInstalasiRadioterapi{},
			&mini_nutrional_assessment.MiniNutritionalAssessment{},
			&catatankegiatanpasieninstalasiradioterapi.CatatanKegiatanPasienInstalasiRadioterapi{},
			&catatanedukasiterintegrasipasien.CatatanEdukasiTerintegrasiPasien{},
			&catatanperkembanganpasienterintegrasi.CatatanPerkembanganPasienTerintegrasi{},
			&suratpengembalianpasienselesairadiasi.SuratPengembalianPasienSelesaiRadiasi{},
			&asesmenawalkeperawatanrawatjalan.AsesmenAwalKeperawatanRawatJalan{},
			&suratpemeriksaanmata.SuratPemeriksaanMata{},
			&pengkajianobgin.PengkajianObgin{},
			&pengkajianrawatjalanmata.PengkajianRawatJalanMata{},
			&asesmenpopulasikhususgangguanemosional.AsesmenPopulasiKhususGangguanEmosional{},
			&permintaanpemeriksaanradiologi.PermintaanPemeriksaanRadiologi{},
			&asesmendokterpolitht.AsesmenDokterPoliTht{},
			&blankorujukanrsLainJantung.BlankoRujukanRsLainJantung{},
			&pengkajiannyerikomprehensif.PengkajianNyeriKomprehensif{},
			&ringkasanmasukkeluarpasienrawatinap.RingkasanMasukKeluarPasienRawatInap{},
			&pengkajianrisikojatuhdewasa.PengkajianRisikoJatuhDewasa{},
			&formulirgeneralconsent.FormulirGeneralConsent{},
			&asesmendokterpolitht.AsesmenDokterPoliTht{},
			&blankorujukanrsLainJantung.BlankoRujukanRsLainJantung{},
			&formulirPembatalanOperasiInstalasiBedahSentralJantung.FormulirPembatalanOperasiInstalasiBedahSentralJantung{},
			&ceklistKeselamatanPasienJantung.CeklistKeselamatanPasienJantung{},
			&laporanOperasiJantung.LaporanOperasiJantung{},
			&pengkajiansebelumsedasijantung.PengkajianSebelumSedasiJantung{},
			&statusanestesijantung.StatusAnestesiJantung{},
			&laporanoperasilokalanestesijantung.LaporanOperasiLokalAnestesiJantung{},
			&formrekonsiliasijantung.RekonsiliasiObatTransfer{},
			&evaluasipraanestesijantung.EvaluasiPraAnestesiJantung{},
			&tindakanKeperawatanKeseimbanganCairanJantung.TindakanKeperawatanKeseimbanganCairanJantung{},
			&tindakankeperawatankolaborasicpojantung.TindakanKeperawatanKolaborasiCPOJantung{},
			&lembarobservasijantung.LembarObservasiJantung{},
			&tindakankeperawatantandavitaljantung.TindakanKeperawatanTandaVitalJantung{},
			&rencanakeperawatanjantung.RencanaKeperawatanJantung{},
			&asesmenawalkeperawatanrawatinapjantung.AsesmenAwalKeperawatanRawatInapJantung{},
			&dokterpenanggungjawabpelayanandpjpjantung.DokterPenanggungJawabPelayananDpjpJantung{},
			&pengkajianawalkeperawatanrawatinapjantung.PengkajianAwalKeperawatanRawatInapJantung{},
			&permintaanpemeriksaanradiologijantung.PermintaanPemeriksaanRadiologiJantung{},
			&suratmasukkeperawatan.SuratMasukKeperawatan{},
			&lembarkonsultasi.LembarKonsultasi{},
			&catatanedukasiterintegrasipasienkeluarga.CatatanEdukasiTerintegrasiPasienKeluarga{},
			&formulirpembatalanoperasi.FormulirPembatalanOperasi{},
			&catatankeperawatanperioperatif.CatatanKeperawatanPeriOperatif{},
			&cheklistkeselamatanpasien.CheklistKeselamatanPasien{},
			&formulirtandaterimaleaflet.FormulirTandaTerimaLeaflet{},
			&asesmenulangpenatalaksanaannyeri.AsesmenUlangPenatalaksanaanNyeri{},
			&catatanpemindahanpasienantarruangan.CatatanPemindahanPasienAntarRuangan{},
			&permintaanlaboratorium.PermintaanLaboratorium{},
			&formpenandalokasioperasipria.FormPenandaLokasiOperasiPria{},
			&asesmenkeperawataninstalasigawatdarurat.AsesmenKeperawatanInstalasiGawatDarurat{},
			&resumemedisjantung.ResumeMedisJantung{},
			&hasilpemeriksaanspirometrimcu.HasilPemeriksaanSpirometriMCU{},
			&hasilpemeriksaanobgynmcu.HasilPemeriksaanObgynMcu{},
			&hasilpemeriksaanbedahmcu.HasilPemeriksaanBedahMcu{},
			&formulir_rj_fisik_rehab.LayananKedokteranFisikDanRehabilitasiMcu{},
			&hasilpemeriksaankulitkelaminmcu.HasilPemeriksaanKulitKelaminMCU{},
			&suratketeranganhasilpemeriksaanmatamcu.SuratKeteranganHasilPemeriksaanMataMCU{},
			&permintaanpemeriksaanradiologimcu.PermintaanPemeriksaanRadiologiMCU{},
			&permintaanpemeriksaansitologimcu.PermintaanPemeriksaanSitologiMcu{},
			&pemeriksaanlabmkmcu.PemeriksaanLabMkMcu{},
			&hasilpemeriksaangigimcu.HasilPemeriksaanGigiMcu{},
			&hasilpemeriksaanmantouxtestmcu.HasilPemeriksaanMantouxTestMcu{},
			&permintaanlaboratoriummcu.PermintaanLaboratoriumMcu{},
			&formulirrawatjalanlayanankedokteranfisikmcu.FormulirRawatJalanLayananKedokteranFisikMcu{},
			&hasilpemeriksaanekgmcu.HasilPemeriksaanEKGMCU{},
			&laporanpengujiankesehatanmcu.LaporanPengujianKesehatanMCU{},
			&barthelindeksmcu.BarthelIndeksMcu{},
			&keterangandokterthtmcu.KeteranganDokterThtMcu{},
			&suratketeranganscreeningtbanakmcu.SuratKeteranganScreeningTBAnakMCU{},
			&pemeriksaanklinisneuorologimcu.PemeriksaanKlinisNeuorologiMCU{},
		)
		if err != nil {
			log.Printf("Failed to auto migrate: %v", err)
		}
	}

	NewModules(v.router, v.db, v.nc, "v1.0", v.config).Init()
}
