package spmanager

import (
	"context"
	"encoding/json"
	"fmt"
	"spservice/internal/core/ergserviceclient"
	"spservice/internal/core/ergserviceclient/grpcerg/pb"
	"spservice/internal/core/kafkaclient"
	algo "spservice/internal/core/srpalgorithm"
	"spservice/internal/core/srpalgorithm/algorithms"
	"spservice/internal/infra/redisclient"
	"spservice/internal/infra/store"
	"spservice/internal/model"
	"spservice/utils/workers"
	tasks "spservice/utils/workers/task"
)

type SPManager struct {
	algoManager *algo.SRPAlgorithmManager
	workerPool  *workers.WorkerPool
	redisClient *redisclient.RedisClient
	ergclient   *ergserviceclient.ERGGRPCClient
	kafkaClient *kafkaclient.KafkaProducer
	spstore     *store.SPStore
}

func NewSPManager(redisconfig *redisclient.RedisConfig, kafkaConfig *kafkaclient.KafkaConfig,
	erggrpcaddress string,
	nworkers int,
	ntasks int,
	ergrapName string) *SPManager {
	sp := &SPManager{}
	kfcfg := kafkaclient.KafkaConfig{
		BootstrapServers: "localhost:19092",
		Topic:            "relationships",
		ExtraConfig: map[string]string{
			"group.id":          "group-1",
			"auto.offset.reset": "earliest",
		},
	}
	spstore := store.NewSPStore(redisconfig, kfcfg, ergrapName)
	sp.redisClient = spstore.Ergrap.RedisClient
	sp.algoManager = algo.NewSRPAlgorithmManager(
		&algorithms.BaseAlgo{
			Graph: spstore.Ergrap,
		},
		"BFS",
	)
	sp.workerPool = workers.NewWorkerPool(nworkers, ntasks)
	sp.ergclient = ergserviceclient.NewERGGRPCClient(erggrpcaddress)
	sp.kafkaClient = &kafkaclient.KafkaProducer{}
	sp.kafkaClient.Init(kafkaConfig)
	sp.spstore = spstore
	return sp
}

func (s *SPManager) Start() {
	err := s.kafkaClient.Open()
	if err != nil {
		fmt.Printf("Fail to open kafka producer : %v", err)
		return
	}
	if err := s.spstore.Start(); err != nil {
		fmt.Printf("Fail to start SPStore : %v", err)
		return
	}
	s.ergclient.Start()
	s.workerPool.Start()
}

func (s *SPManager) Stop() {
	s.workerPool.Stop()
	s.ergclient.Stop()
	if err := s.spstore.Stop(); err != nil {
		fmt.Printf("Fail to close SPStore : %v", err)
	}
	err := s.kafkaClient.Close()
	if err != nil {
		fmt.Printf("Fail to close kafka producer : %v", err)
	}
}

func (s *SPManager) Submit(requestID, start, end string) error {
	task := tasks.NewTask(s.sptask, requestID, start, end)
	ok := s.workerPool.Tasks.Push(task)
	if !ok {
		return fmt.Errorf("failed to queue shortest path task")
	}
	return nil
}

func (s *SPManager) sptask(requestID, start, end string) {
	// excute sp algorithm
	entities, err := s.algoManager.ShortestPath(start, end)
	if err != nil {

	}
	// make consecutive pairs to get relationships
	entitiesPairs := make([]*pb.Pair, 0)
	for i := 0; i < len(entities)-1; i++ {
		pair := &pb.Pair{
			EntitySrc: entities[i],
			EntityDst: entities[i+1],
		}
		entitiesPairs = append(entitiesPairs, pair)
	}
	// get entities infor
	entitiesInfo, err := s.ergclient.GetEntitiesDetails(context.Background(), entities)
	if err != nil {

	}
	// get relationships infor
	relationshipsInfo, err := s.ergclient.GetRelationshipsDetails(context.Background(), entitiesPairs)
	if err != nil {

	}

	spevent := model.SPEvent{
		RequestID:     requestID,
		Type:          model.SPEventTypeResult,
		Entities:      s.convertEntitiesList(entitiesInfo),
		Relationships: s.convertRelationshipsList(relationshipsInfo),
	}

	speventBytes, _ := json.Marshal(spevent)
	s.kafkaClient.Push(speventBytes)
}

// Convert single EntityInfo to EntityInformation
func (s *SPManager) convertEntityInfo(e *pb.EntityInfo) model.EntityInformation {
	return model.EntityInformation{
		Name:             e.Name,
		EntityType:       e.EntityType,
		ShortDescription: e.ShortDescription,
		RefLink:          e.RefLink,
	}
}

// Convert slice of *pb.EntityInfo to slice of EntityInformation
func (s *SPManager) convertEntitiesList(entities []*pb.EntityInfo) []model.EntityInformation {
	result := make([]model.EntityInformation, 0, len(entities))
	for _, e := range entities {
		result = append(result, s.convertEntityInfo(e))
	}
	return result
}

// Convert a single RelationshipInfo to RelationshipInformation
func (s *SPManager) convertRelationshipInfo(r *pb.RelationshipInfo) model.RelationshipInformation {
	return model.RelationshipInformation{
		EntitySrc:        r.EntitySrc,
		EntityDst:        r.EntityDst,
		RelationshipType: r.RelationshipType,
		ShortDescription: r.ShortDescription,
		RefLink:          r.RefLink,
	}
}

// Convert a slice of *RelationshipInfo to []RelationshipInformation
func (s *SPManager) convertRelationshipsList(relations []*pb.RelationshipInfo) []model.RelationshipInformation {
	result := make([]model.RelationshipInformation, 0, len(relations))
	for _, r := range relations {
		result = append(result, s.convertRelationshipInfo(r))
	}
	return result
}
