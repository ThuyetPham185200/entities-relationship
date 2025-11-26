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

func NewSPManager(redisconfig *redisclient.RedisConfig,
	asynkcfg kafkaclient.KafkaConfig,
	spkCfg kafkaclient.KafkaConfig,
	erggrpcaddress string,
	nworkers int,
	ntasks int,
	ergrapName string) *SPManager {
	sp := &SPManager{}
	spstore := store.NewSPStore(redisconfig, asynkcfg, ergrapName)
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
	sp.kafkaClient.Init(spkCfg)
	sp.spstore = spstore
	return sp
}

func (s *SPManager) Start() {
	err := s.kafkaClient.Open()
	if err != nil {
		fmt.Printf("[SPManager] Fail to open kafka producer : %v", err)
		return
	}
	if err := s.spstore.Start(); err != nil {
		fmt.Printf("[SPManager] Fail to start SPStore : %v", err)
		return
	}
	s.ergclient.Start()
	s.workerPool.Start()
}

func (s *SPManager) Stop() {
	s.workerPool.Stop()
	s.ergclient.Stop()
	if err := s.spstore.Stop(); err != nil {
		fmt.Printf("[SPManager] Fail to close SPStore : %v", err)
	}
	err := s.kafkaClient.Close()
	if err != nil {
		fmt.Printf("[SPManager] Fail to close kafka producer : %v", err)
	}
}

func (s *SPManager) Submit(requestID, start, end string) error {
	task := tasks.NewTask(s.sptask, requestID, start, end)
	ok := s.workerPool.Tasks.Push(task)
	fmt.Printf("[SPManager] current numbers of tasks: %d\n", s.workerPool.Tasks.Size())
	if !ok {
		return fmt.Errorf("[SPManager] failed to queue shortest path task")
	}
	return nil
}

func (s *SPManager) sptask(requestID, start, end string) {
	//fmt.Printf("[SPManager] sptask finding AllPaths with: %s - %s\n", start, end)
	//start = "56f247d7-fe75-4aa1-ac96-01f9fbfd3df8"
	//end = "5c06d6e5-2a16-42d4-b74f-30a682299061"
	fmt.Printf("[SPManager] sptask finding AllPaths with: %s - %s\n", start, end)

	allPaths, err := s.algoManager.AllPaths(start, end)
	if err != nil {
		fmt.Printf("[SPManager] error finding paths: %v\n", err)
		return
	}

	if len(allPaths) == 0 {
		fmt.Printf("[SPManager] no paths found between %s and %s\n", start, end)
		return
	}

	//entitiesCache := make(map[string]string)
	for pathIdx, entities := range allPaths {
		fmt.Printf("[SPManager] processing path #%d: %v\n", pathIdx+1, entities)

		// build consecutive pairs for relationships
		entitiesPairs := make([]*pb.Pair, 0)
		for i := 0; i < len(entities)-1; i++ {
			pair := &pb.Pair{
				EntitySrc: entities[i],
				EntityDst: entities[i+1],
			}
			entitiesPairs = append(entitiesPairs, pair)
		}

		// get entities info
		entitiesInfo, err := s.ergclient.GetEntitiesDetails(context.Background(), entities)
		if err != nil {
			fmt.Printf("[SPManager] error getting entities details: %v\n", err)
			continue
		} else {
			fmt.Println(entitiesInfo)
		}

		// get relationships info
		relationshipsInfo, err := s.ergclient.GetRelationshipsDetails(context.Background(), entitiesPairs)
		if err != nil {
			fmt.Printf("[SPManager] error getting relationships details: %v\n", err)
			continue
		} else {
			fmt.Println(relationshipsInfo)
		}

		// prepare and push event
		spevent := model.SPEvent{
			RequestID:     requestID,
			Type:          model.SPEventTypeResult,
			PathIndex:     int32(pathIdx + 1), // optional if your struct has this
			Entities:      s.convertEntitiesList(entitiesInfo),
			Relationships: s.convertRelationshipsList(relationshipsInfo),
		}

		fmt.Printf("[SPManager] pushing event for path %d\n", pathIdx+1)
		fmt.Println(spevent)
		speventBytes, _ := json.Marshal(spevent)
		s.kafkaClient.Push(speventBytes)
	}
}

// Convert single EntityInfo to EntityInformation
func (s *SPManager) convertEntityInfo(e *pb.EntityInfo) model.EntityInformation {
	return model.EntityInformation{
		Name:             e.Name,
		Id:               e.Id,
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
