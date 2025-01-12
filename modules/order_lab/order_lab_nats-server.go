package order_lab

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type OrderLabNatsServer interface {
	Init(svr chan string)
}

type orderLabNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewOrderLabNatsServer(db *gorm.DB, nc *nats.Conn) OrderLabNatsServer {
	return &orderLabNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *orderLabNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Fatalf("Panic: %v", r)
		}
		svr <- "order-lab"
	}()

	orderLabNatsService := NewOrderLabNatsService(s.database)

	topics := "update-status-order-lab"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Printf("Tidak dapat berlangganan ke topik %s: %v", topics, err_subs)
		svr <- "order-lab"
	}

	go func(topics string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("Gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
			}
			processOrderLabMessage(msg, orderLabNatsService)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processOrderLabMessage(m *nats.Msg, orderLabNatsService OrderLabNatsService) {
	pl := PayloadLab{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v", err)
		return
	}
	orderLabNatsService.UpdateStatus(pl)
}
