package order_radiologi

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderRadiologiNatsServer interface {
	Init(svr chan string)
}

type orderRadiologiNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderRadiologiNatsServer(db *gorm.DB, nc *nats.Conn) OrderRadiologiNatsServer {
	return &orderRadiologiNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *orderRadiologiNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "order-radiologi"
	}()

	orderRadiologiNatsService := NewOrderRadiologiNatsService(s.database)

	topics := "update-status-order-radiologi"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Printf("Tidak dapat berlangganan ke topik %s: %v", topics, err_subs)
		svr <- "order-radiologi"
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderRadiologiMessage(msg, orderRadiologiNatsService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderRadiologiMessage(m *nats.Msg, orderRadiologiNatsService OrderRadiologiNatsService) {
	pl := PayloadRadiologi{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	orderRadiologiNatsService.UpdateStatus(pl)
}
