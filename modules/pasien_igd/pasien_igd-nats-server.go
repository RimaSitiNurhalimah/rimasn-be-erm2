package pasienigd

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienIGDNatsServer interface {
	Init(svr chan string)
}

type pasienIGDNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewPasienIGDNatsServer(db *gorm.DB, nc *nats.Conn) PasienIGDNatsServer {
	return &pasienIGDNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *pasienIGDNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "pasien-igd"
	}()

	pasienIGDNatsService := NewPasienIGDNatsService(s.database)
	//pasienIGDNatsService.SubscribeToIGD(svr)
	//pasienIGDNatsService.SubscribeToPasienIgdTriase(svr)

	topics := "pendaftaran-igd-pasien"
	topics2 := "pendaftaran-igd-triase"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs1 := s.nc.ChanSubscribe(topics, ch)
	if err_subs1 != nil {
		log.Printf("can't subscribe to %s: %v", topics, err_subs1)
		svr <- "pasien-igd"
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processIGDMessage(msg, pasienIGDNatsService)
		}
		sub.Unsubscribe()
	}(topics, ch)

	ch2 := make(chan *nats.Msg, 1024)
	sub2, err_subs2 := s.nc.ChanSubscribe(topics2, ch2)
	if err_subs2 != nil {
		log.Fatalf("can't subscribe to %s: %v", topics2, err_subs2)
		svr <- "pasien-igd"
	}

	go func(topics2 string, ch2 chan *nats.Msg) {
		for msg := range ch2 {
			if err := msg.Ack(); err != nil {
				log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics2, err)
			}
			processTriaseMessage(msg, pasienIGDNatsService)
		}
		sub2.Unsubscribe()
	}(topics2, ch2)
}

func processIGDMessage(m *nats.Msg, pasienIGDNatsService PasienIGDNatsService) {
	pl := PayloadPasienIgd{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling IGD message: %v", err)
		return
	}
	pasienIGDNatsService.CreateIGD(pl)
}

func processTriaseMessage(m *nats.Msg, pasienIGDNatsService PasienIGDNatsService) {
	pl := PayloadPasienIgd{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling Triase message: %v", err)
		return
	}
	pasienIGDNatsService.CreatePasienTriase(pl)
}
