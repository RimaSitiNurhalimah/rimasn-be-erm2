package modules

import (
	"be-erm/helper"
	// "log"
	// "time"

	// "time"

	"be-erm/modules/order_lab"
	orderobat "be-erm/modules/order_obat"
	orderobatnonlist "be-erm/modules/order_obat_non_list"
	orderobatracikan "be-erm/modules/order_obat_racikan"
	"be-erm/modules/order_radiologi"
	"be-erm/modules/tindakan"

	// pasienhemodialisa "be-erm/modules/pasien_hemodialisa"
	pasienigd "be-erm/modules/pasien_igd"
	// pasienkemoterapi "be-erm/modules/pasien_kemoterapi"
	// pasienmcu "be-erm/modules/pasien_mcu"
	// pasienradiologi "be-erm/modules/pasien_radiologi"
	// pasienradioterapi "be-erm/modules/pasien_radioterapi"
	pasienrawatinap "be-erm/modules/pasien_rawat_inap"
	"be-erm/modules/pasien_rawat_jalan"

	// pasienrehabilitasimedis "be-erm/modules/pasien_rehabilitasi_medis"
	// "be-erm/modules/tindakan"
	triase_v01 "be-erm/modules/triase_v01"
	// "log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type ModulesNats interface {
	Run(nc *nats.Conn, db *gorm.DB)
}

type modulesnats struct {
	configEnv helper.Config
}

func NewModulesNats(configEnv helper.Config) *modulesnats {
	return &modulesnats{
		configEnv: configEnv,
	}
}

func (s *modulesnats) Run(nc *nats.Conn, db *gorm.DB) {
	db_010 := helper.PostgresConn()
	svr_chn := make(chan string)

	pasien_rajal_nats_svr := pasien_rawat_jalan.NewPasienRajalNatsServer(db_010, "v1.0", nc)
	go pasien_rajal_nats_svr.Init(svr_chn)

	pasien_rawat_inap_svr := pasienrawatinap.NewPasienRawatInapNatsServer(db_010, "v1.0", nc)
	go pasien_rawat_inap_svr.Init(svr_chn)

	triase_svr := triase_v01.NewTriaseNatsServer(db_010, "v1.0", nc)
	go triase_svr.Init(svr_chn)

	pasien_igd_nats_svr := pasienigd.NewPasienIGDNatsServer(db_010, nc)
	go pasien_igd_nats_svr.Init(svr_chn)

	// pasien_radiologi_svr := pasienradiologi.NewPasienRadiologiNatsServer(db_010, js)
	// go pasien_radiologi_svr.Init(svr_chn)

	// pasien_radioterapi_svr := pasienradioterapi.NewPasienRadioterapiNatsServer(db_010, js)
	// go pasien_radioterapi_svr.Init(svr_chn)

	// pasien_kemoterapi_svr := pasienkemoterapi.NewPasienKemoterapiNatsServer(db_010, js)
	// go pasien_kemoterapi_svr.Init(svr_chn)

	// pasien_hemodialisa_svr := pasienhemodialisa.NewPasienHemodialisaNatsServer(db_010, js)
	// go pasien_hemodialisa_svr.Init(svr_chn)

	// pasien_rehabilitasi_medis_svr := pasienrehabilitasimedis.NewPasienRehabilitasiMedisNatsServer(db_010, js)
	// go pasien_rehabilitasi_medis_svr.Init(svr_chn)

	// pasien_mcu_svr := pasienmcu.NewPasienMCUNatsServer(db_010, js)
	// go pasien_mcu_svr.Init(svr_chn)

	tindakan_svr := tindakan.NewTindakanNatsServer(db_010, nc)
	go tindakan_svr.Init(svr_chn)

	order_obat_non_racikan_svr := orderobat.NewOrderObatNonRacikanNatsServer(db_010, nc)
	go order_obat_non_racikan_svr.Init(svr_chn)

	order_obat_racikan_svr := orderobatracikan.NewOrderObatRacikanNatsServer(db_010, nc)
	go order_obat_racikan_svr.Init(svr_chn)

	order_obat_non_list_svr := orderobatnonlist.NewOrderObatNonListNatsServer(db_010, nc)
	go order_obat_non_list_svr.Init(svr_chn)

	order_radiologi_svr := order_radiologi.NewOrderRadiologiNatsServer(db_010, nc)
	go order_radiologi_svr.Init(svr_chn)

	orderlab_svr := order_lab.NewOrderLabNatsServer(db_010, nc)
	go orderlab_svr.Init(svr_chn)

	// for i := 0; i < 15; i++ {
	// 	select {
	// 	case svr := <-svr_chn:
	// 		log.Printf("Server %s initialized", svr)
	// 	case <-time.After(10 * time.Second):
	// 		log.Println("Timeout waiting for NATS server initialization")
	// 	}
	// }

	for svr := range svr_chn {
		switch svr {
		case "pasien-rajal":
			go pasien_rajal_nats_svr.Init(svr_chn)
		case "pasien-rawatinap":
			go pasien_rawat_inap_svr.Init(svr_chn)
		case "pendaftaran-igd-triase":
			go triase_svr.Init(svr_chn)
		case "pasien-igd":
			go pasien_igd_nats_svr.Init(svr_chn)
		// case "pasien-radiologi":
		// 	go pasien_radiologi_svr.Init(svr_chn)
		// case "pasiend-radioterapi":
		// 	go pasien_radioterapi_svr.Init(svr_chn)
		// case "pasien-kemoterapi":
		// 	go pasien_kemoterapi_svr.Init(svr_chn)
		// case "pasien-rehabilitasi-medis":
		// 	go pasien_rehabilitasi_medis_svr.Init(svr_chn)
		// case "pasien-hemodialisa":
		// 	go pasien_hemodialisa_svr.Init(svr_chn)
		// case "pasien-mcu":
		// 	go pasien_mcu_svr.Init(svr_chn)
		case "tindakan":
			go tindakan_svr.Init(svr_chn)
		case "order-lab":
			go orderlab_svr.Init(svr_chn)
		case "order-obat-nonracikan":
			go order_obat_non_racikan_svr.Init(svr_chn)
		case "order-obat-nonlist":
			go order_obat_non_list_svr.Init(svr_chn)
		case "order-obat-racikan":
			go order_obat_racikan_svr.Init(svr_chn)
		case "order-radiologi":
			go order_radiologi_svr.Init(svr_chn)

		}
	}
}
