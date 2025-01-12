package pasienmcu

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienMCUNatsServer interface {
    Init(svr chan string)
}

type pasienMCUNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienMCUNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienMCUNatsServer {
    return &pasienMCUNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienMCUNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-mcu"
    }()

    pasienMCUNatsService := NewPasienMCUNatsService(s.database, s.js)
    pasienMCUNatsService.SubscribeToMCU()

    topics := "pendaftaran-mcu"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-mcu"

    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienMCUNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienMCUNatsService PasienMCUNatsService) {
    pl := PayloadPasienMcu{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienMCUNatsService.CreateMCU(pl)
}