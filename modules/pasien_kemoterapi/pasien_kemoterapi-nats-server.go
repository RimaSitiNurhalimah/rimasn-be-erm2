package pasienkemoterapi

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienKemoterapiNatsServer interface {
    Init(svr chan string)
}

type pasienKemoterapiNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienKemoterapiNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienKemoterapiNatsServer {
    return &pasienKemoterapiNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienKemoterapiNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-kemoterapi"
    }()

    pasienKemoterapiNatsService := NewPasienKemoterapiNatsService(s.database, s.js)
    pasienKemoterapiNatsService.SubscribeToKemoterapi()

    topics := "pendaftaran-kemoterapi"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-kemoterapi"
    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienKemoterapiNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienKemoterapiNatsService PasienKemoterapiNatsService) {
    pl := PayloadPasienKemoterapi{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienKemoterapiNatsService.CreateKemoterapi(pl)
}
