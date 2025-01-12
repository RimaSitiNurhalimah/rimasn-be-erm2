package orderobatnonlist

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderObatNonListNatsServer interface {
	Init(svr chan string)
}

type orderObatNonListNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderObatNonListNatsServer(db *gorm.DB, nc *nats.Conn) OrderObatNonListNatsServer {
	return &orderObatNonListNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *orderObatNonListNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "order-obat-nonlist"
	}()

	orderObatService := NewOrderObatNonListNatsService(s.database)

	topics := "update-status-order-obat-non-list"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Printf("Tidak dapat berlangganan ke topik %s: %v", topics, err_subs)
		svr <- "order-obat-nonlist"
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderObatNonListMessage(msg, orderObatService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderObatNonListMessage(m *nats.Msg, orderObatService OrderObatNonListNatsService) {
	pl := PayloadFarmasi{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	orderObatService.UpdateStatus(pl)
}
