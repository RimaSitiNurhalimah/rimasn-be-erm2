package orderobat

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatNonRacikanNatsServer interface {
	Init(svr chan string)
}

type orderObatNonRacikanNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatNonRacikanNatsServer(db *gorm.DB, nc *nats.Conn) OrderObatNonRacikanNatsServer {
	return &orderObatNonRacikanNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *orderObatNonRacikanNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "order-obat-nonracikan"
	}()

	orderObatService := NewOrderObatNonRacikanService(s.database)

	topics := "update-status-order-obat-nonracikan"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Printf("Tidak dapat berlangganan ke topik %s: %v", topics, err_subs)
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderObatNonRacikanMessage(msg, orderObatService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderObatNonRacikanMessage(m *nats.Msg, orderObatService OrderObatNonRacikanService) {
	pl := PayloadFarmasi{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	orderObatService.UpdateStatus(pl)
}
