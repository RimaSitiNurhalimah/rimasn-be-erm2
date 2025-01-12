package pasien_rawat_jalan

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRajalNatsServer interface {
	Init(svr chan string)
}

type pasienRajalNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewPasienRajalNatsServer(db *gorm.DB, ver string, nc *nats.Conn) PasienRajalNatsServer {
	return &pasienRajalNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *pasienRajalNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "pasien-rajal"
	}()

	pasienRajalNatsService := NewPasienRajalNatsService(s.database)
	//pasienRajalNatsService.SubscribeToAntrian()

	antrianRajalNatsControl := NewPasienRajalNatsController(pasienRajalNatsService)

	topics := "adm-rawat-jalan"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Fatalf("can't subscribe to %s: %v", topics, err_subs)
		svr <- "pasien-rajal"

	}

	go func(topic string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topic, err)
			}
			processMsg(msg, antrianRajalNatsControl)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processMsg(m *nats.Msg, antrianRajalNatsControl PasienRajalNatsController) {
	pl := PayloadPasienRawatJalan{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	antrianRajalNatsControl.CreateAntrian(pl)
}
