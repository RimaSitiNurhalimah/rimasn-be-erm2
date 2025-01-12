package orderobatracikan

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatRacikanNatsServer interface {
	Init(svr chan string)
}

type orderObatRacikanNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatRacikanNatsServer(db *gorm.DB, nc *nats.Conn) OrderObatRacikanNatsServer {
	return &orderObatRacikanNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *orderObatRacikanNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "order-obat-racikan"
	}()

	orderObatRacikanNatsService := NewOrderObatRacikanNatsService(s.database)

	topics := "update-status-order-obat-racikan"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Printf("Tidak dapat berlangganan ke topik %s: %v", topics, err_subs)
		svr <- "order-obat-racikan"
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderObatNonListMessage(msg, orderObatRacikanNatsService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderObatNonListMessage(m *nats.Msg, orderObatRacikanNatsService OrderObatRacikanNatsService) {
	pl := PayloadFarmasi{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	orderObatRacikanNatsService.UpdateStatus(pl)
}
