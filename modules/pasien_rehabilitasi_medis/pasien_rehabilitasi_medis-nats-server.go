package pasienrehabilitasimedis

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type PasienRehabilitasiMedisNatsServer interface {
    Init(svr chan string)
}

type pasienRehabilitasiMedisNatsServer struct {
    database *gorm.DB
    js       nats.JetStreamContext
}

func NewPasienRehabilitasiMedisNatsServer(db *gorm.DB, js nats.JetStreamContext) PasienRehabilitasiMedisNatsServer {
    return &pasienRehabilitasiMedisNatsServer{
        database: db,
        js:       js,
    }
}

func (s *pasienRehabilitasiMedisNatsServer) Init(svr chan string) {
    defer func() {
        if r := recover(); r != nil {
            log.Fatalf("Panic: %v", r)
        }
        svr <- "pasien-rehabilitasi-medis"
    }()

    pasienRehabilitasiMedisNatsService := NewPasienRehabilitasiMedisNatsService(s.database, s.js)
    pasienRehabilitasiMedisNatsService.SubscribeToRehabilitasiMedis()

    topics := "pendaftaran-rehabilitasi-medis"

    ch := make(chan *nats.Msg, 1024)
    sub, err := s.js.ChanSubscribe(topics, ch)
    if err != nil {
        log.Fatalf("can't subscribe to %s: %v", topics, err)
        svr <- "pasien-rehabilitasi-medis"

    }

    go func(topics string, ch chan *nats.Msg) {
        for msg := range ch {
            if err := msg.Ack(); err != nil {
                log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topics, err)
            }
            processMsg(msg, pasienRehabilitasiMedisNatsService)
        }
        sub.Unsubscribe()
    }(topics, ch)
}

func processMsg(m *nats.Msg, pasienRehabilitasiMedisNatsService PasienRehabilitasiMedisNatsService) {
    pl := PayloadPasienRehabilitasiMedis{}
    if err := json.Unmarshal(m.Data, &pl); err != nil {
        log.Printf("Error unmarshalling message: %v", err)
        return
    }
    pasienRehabilitasiMedisNatsService.CreateRehabilitasiMedis(pl)
}
