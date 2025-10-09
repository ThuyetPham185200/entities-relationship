package spmanager

import (
	"fmt"
	"spservice/internal/core/ergserviceclient"
	"spservice/internal/core/ergserviceclient/grpcerg/pb"
	algo "spservice/internal/core/srpalgorithm"
	"spservice/internal/core/srpalgorithm/algorithms"
	"spservice/internal/infra/redisclient"
	"spservice/internal/infra/store"
	"spservice/utils/workers"
	tasks "spservice/utils/workers/task"
)

type SPManager struct {
	algoManager *algo.SRPAlgorithmManager
	workerPool  *workers.WorkerPool
	redisClient *redisclient.RedisClient
	ergclient   *ergserviceclient.ERGGRPCClient
}

func NewSPManager(redisconfig *redisclient.RedisConfig,
	erggrpcaddress string,
	nworkers int,
	ntasks int,
	ergrapName string) *SPManager {
	sp := &SPManager{}
	ergrap := store.NewERGrap(redisconfig, ergrapName)
	sp.redisClient = ergrap.RedisClient
	sp.algoManager = algo.NewSRPAlgorithmManager(
		&algorithms.BaseAlgo{
			Graph: ergrap,
		},
		"BFS",
	)
	sp.workerPool = workers.NewWorkerPool(nworkers, ntasks)
	sp.ergclient = ergserviceclient.NewERGGRPCClient(erggrpcaddress)
	return sp
}

func (s *SPManager) Start() {
	s.ergclient.Start()
	s.workerPool.Start()
}

func (s *SPManager) Stop() {
	s.workerPool.Stop()
	s.ergclient.Stop()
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
	//
}
