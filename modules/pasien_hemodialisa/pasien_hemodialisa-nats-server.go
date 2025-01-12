package pasienhemodialisa

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienHemodialisaNatsServer interface {
    Init(svr chan string)
}

type pasienHemodialisaNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienHemodialisaNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienHemodialisaNatsServer {
    return &pasienHemodialisaNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienHemodialisaNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-hemodialisa"
    }()

    pasienHemodialisaNatsService := NewPasienHemodialisaNatsService(s.database, s.js)
    pasienHemodialisaNatsService.SubscribeToHemodialisa()

    topics := "pendaftaran-hemodialisa"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-hemodialisa"

    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienHemodialisaNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienHemodialisaNatsService PasienHemodialisaNatsService) {
    pl := PayloadPasienHemodialisa{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienHemodialisaNatsService.CreateHemodialisa(pl)
}
