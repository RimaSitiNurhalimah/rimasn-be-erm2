package pasienradioterapi

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRadioterapiNatsServer interface {
    Init(svr chan string)
}

type pasienRadioterapiNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienRadioterapiNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienRadioterapiNatsServer {
    return &pasienRadioterapiNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienRadioterapiNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-radioterapi"
    }()

    pasienRadioterapiNatsService := NewPasienRadioterapiNatsService(s.database, s.js)
    pasienRadioterapiNatsService.SubscribeToRadioterapi()

    topics := "pendaftaran-radioterapi"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-radioterapi"

    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienRadioterapiNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienRadioterapiNatsService PasienRadioterapiNatsService) {
    pl := PayloadPasienRadioterapi{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienRadioterapiNatsService.CreateRadioterapi(pl)
}
