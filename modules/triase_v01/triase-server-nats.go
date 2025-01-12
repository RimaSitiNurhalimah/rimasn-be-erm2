package triase_v01

import (
	"encoding/json"
	"log"

	"github.com/nats-io/nats.go"
	"gorm.io/gorm"
)

type TriaseNatsServer interface {
	Init(svr chan string)
}

type triaseNatsServer struct {
	database *gorm.DB
	nc       *nats.Conn
}

func NewTriaseNatsServer(db *gorm.DB, ver string, nc *nats.Conn) TriaseNatsServer {
	return &triaseNatsServer{
		database: db,
		nc:       nc,
	}
}

func (s *triaseNatsServer) Init(svr chan string) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic in NATS server: %v", r)
		}
		svr <- "pendaftaran-igd-triase"
	}()

	triaseNatsService := NewTriaseNatsService(s.database)
	//triaseNatsService.SubscribeToTriase(svr)

	triaseNatsControl := NewTriaseNatsController(triaseNatsService)

	topics := "pendaftaran-igd-triase"

	ch := make(chan *nats.Msg, 1024)
	sub, err_subs := s.nc.ChanSubscribe(topics, ch)
	if err_subs != nil {
		log.Fatalf("can't subscribe to %s: %v", topics, err_subs)
		svr <- "pendaftaran-igd-triase"
	}

	go func(topic string, ch chan *nats.Msg) {
		for msg := range ch {
			if err := msg.Ack(); err != nil {
				log.Printf("gagal mengirimkan ACK untuk pesan di topik %s: %v", topic, err)
			}
			processMsg(msg, triaseNatsControl)
		}
		sub.Unsubscribe()
	}(topics, ch)
}

func processMsg(m *nats.Msg, triaseNatsControl TriaseNatsController) {
	pl := PayloadTriase{}
	if err := json.Unmarshal(m.Data, &pl); err != nil {
		log.Printf("Error unmarshalling message: %v\nPayload: %s", err, string(m.Data))
		return
	}
	triaseNatsControl.CreateTriase(pl)
}
