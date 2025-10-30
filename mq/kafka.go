package mq

import (
	"context"
	"encoding/json"
	models "job-proc-models"
	"log"
	"sync"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KafkaMQImpl struct {
	client  *kgo.Client
	produce string
	consume []string
	wg      *sync.WaitGroup
	ctx     context.Context
	cancel  context.CancelFunc
}

func (k *KafkaMQImpl) PutJob(job models.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	record := &kgo.Record{
		Topic: k.produce,
		Value: data,
	}

	return k.client.ProduceSync(k.ctx, record).FirstErr()
}

func (k *KafkaMQImpl) ReadResult(res chan<- models.Job) {
	k.wg.Add(1)
	defer k.wg.Done()

Loop:
	for {
		select {
		case <-k.ctx.Done():
			break Loop
		default:
			fetches := k.client.PollFetches(k.ctx)
			if errs := fetches.Errors(); len(errs) > 0 {
				log.Printf("Error reading: %v\n", errs[0].Err)
			}

			iter := fetches.RecordIter()
			for !iter.Done() {
				record := iter.Next()
				job := models.Job{}

				if err := json.Unmarshal(record.Value, &job); err != nil {
					log.Println(err.Error())
					continue
				} else {
					select {
					case res <- job:
						continue
					case <-time.After(time.Second):
						continue
					}
				}
			}
		}
	}
}

func (k *KafkaMQImpl) Stop() {
	k.cancel()
	k.wg.Wait()
}

func NewKafkaMQImpl(produce string, consume ...string) (*KafkaMQImpl, error) {
	cl, err := kgo.NewClient(
		kgo.ConsumeTopics(consume...),
		kgo.DefaultProduceTopicAlways(),
		kgo.DefaultProduceTopic(produce),
	)

	if err != nil {
		return nil, err
	}

	if err := cl.Ping(context.Background()); err != nil {
		return nil, err
	}

	adm := kadm.NewClient(cl)
	topics := append(consume, produce)
	_, err = adm.CreateTopics(context.Background(), 1, 1, nil, topics...)
	if err != nil {
		log.Println(err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &KafkaMQImpl{client: cl, produce: produce, consume: consume, ctx: ctx, cancel: cancel, wg: &sync.WaitGroup{}}, nil
}
