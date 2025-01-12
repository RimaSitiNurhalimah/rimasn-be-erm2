package pasienradiologi

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadiologiNatsServer interface {
    Init(svr chan string)
}

type pasienRadiologiNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienRadiologiNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienRadiologiNatsServer {
    return &pasienRadiologiNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienRadiologiNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-radiologi"
    }()

    pasienRadiologiNatsService := NewPasienRadiologiNatsService(s.database, s.js)
    pasienRadiologiNatsService.SubscribeToRadiologi()

    topics := "pendaftaran-radiologi"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-radiologi"

    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienRadiologiNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienRadiologiNatsService PasienRadiologiNatsService) {
    pl := PayloadPasienRadiologi{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienRadiologiNatsService.CreateRadiologi(pl)
}