package pasienrawatinap

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRawatInapNatsServer interface {
	Init(svr chan string)
}

type pasienRawatInapNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewPasienRawatInapNatsServer(db *gorm.DB, ver string, nc *nats.Conn) PasienRawatInapNatsServer {
	return &pasienRawatInapNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *pasienRawatInapNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "pasien-rawatinap"
	}()

	pasienInapNatsService := NewPasienRawatInapNatsService(s.database)
	//pasienInapNatsService.SubscribeToRawatInap()

	antrianInapNatsControl := NewPasienRawatInapNatsController(pasienInapNatsService)

	topics := "adm-layanan-rawatinap"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Fatalf("can't subscribe to %s: %v", topics, err_subs)
		svr <- "pasien-rawatinap"

	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processMsg(msg, antrianInapNatsControl)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processMsg(m *nats.Msg, antrianInapNatsControl PasienRawatInapNatsController) {
	pl := PayloadPasienRawatInap{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	antrianInapNatsControl.CreateRawatInap(pl)
}
