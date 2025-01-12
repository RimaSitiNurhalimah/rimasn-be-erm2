package tindakan

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TindakanNatsServer interface {
	Init(svr chan string)
}

type tindakanNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewTindakanNatsServer(db *gorm.DB, nc *nats.Conn) TindakanNatsServer {
	return &tindakanNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *tindakanNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "tindakan"
	}()

	tindakanNatsService := NewTindakanNatsService(s.database, s.nc)

	topics := "perintah-publish"

	ch := make(chan *nats.Msg, 1024)
	sub, err := s.nc.ChanSubscribe(topics, ch)
	if err != nil {
		log.Fatalf("Tidak dapat berlangganan ke topik %s: %v", topics, err)
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderObatNonRacikanMessage(msg, tindakanNatsService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderObatNonRacikanMessage(m *nats.Msg, tindakanNatsService TindakanNatsService) {
	pl := PayloadAdm{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	tindakanNatsService.UpdateStatus(pl)
}
