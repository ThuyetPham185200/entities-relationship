package repository

import (
	"fmt"
	dbclient "gatewayapi/internal/repository/postgresclient"
	"gatewayapi/internal/repository/postgresclient/tables"
	redisclient "gatewayapi/internal/repository/redisclient"
	gmodel "gatewayapi/model"
	"log"
	"os"
	"strconv"
)

type GateWayRepository struct {
	Redisrepo        *redisclient.RedisClient
	Postgresqlrepo   *dbclient.PostgresClient
	RateLimiterModel *gmodel.RateLimterModel
	Gmodel           gmodel.GatewayModel
}

func NewGateWayRepository() *GateWayRepository {
	repo := &GateWayRepository{}

	// -------- Redis Config from ENV --------
	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	redisdbnum := os.Getenv("GATEWAY_REDIS_DB_NUMBER")
	if redisHost == "" || redisPort == "" {
		panic("Missing REDIS_HOST or REDIS_PORT in environment variables")
	}
	dbNum, err := strconv.Atoi(redisdbnum)
	if err != nil {
		// handle error
		panic("Missing REDIS_HOST or REDIS_PORT in environment variables")
	}
	redisAddr := fmt.Sprintf("%s:%s", redisHost, redisPort)

	repo.Redisrepo = redisclient.InitSingleton(redisAddr, "", dbNum)

	// -------- Postgres Config from ENV --------
	pgHost := os.Getenv("POSTGRES_HOST")
	pgPort := os.Getenv("POSTGRES_PORT")
	pgUser := os.Getenv("POSTGRES_USER")
	pgPass := os.Getenv("POSTGRES_PASSWORD")
	pgDB := os.Getenv("POSTGRES_DB")

	if pgHost == "" || pgPort == "" || pgUser == "" || pgPass == "" || pgDB == "" {
		panic("Missing PostgreSQL environment variables")
	}

	repo.Postgresqlrepo = dbclient.NewPostgresClient(
		pgHost,
		pgPort,
		pgUser,
		pgPass,
		pgDB,
	)

	// -------- Rate Limiter Rules --------
	rulesTable := tables.NewRateLimiterRulesTable(repo.Postgresqlrepo)
	repo.Gmodel = *gmodel.NewGatewayModel()

	if !repo.Postgresqlrepo.SearchTable(rulesTable.TableName) {
		fmt.Printf("[GateWayRepository] %s NOT EXIST - CREATION PROCESS STARTING\n", rulesTable.TableName)
		rulesTable.CreateTable()
		rules := repo.RateLimitAdapt()
		rules = append(rules, map[string]interface{}{
			"action":           "max_requests",
			"limit_per_second": 10000,
		})
		rules = append(rules, map[string]interface{}{
			"action":           "requests_per_ip",
			"limit_per_second": 10,
		})
		for _, rule := range rules {
			rulesTable.Insert(rule)
		}
	} else {
		fmt.Printf("[GateWayRepository] %s EXISTED\n", rulesTable.TableName)
	}

	// Lấy tất cả rules
	rows, err := rulesTable.GetAll()
	if err != nil {
		log.Fatal(err)
	}
	for _, row := range rows {
		fmt.Println(row)
	}

	repo.Redisrepo.RemoveAllKeys()

	ret := rulesTable.GetRateLimitMap()

	repo.RateLimiterModel = gmodel.NewRateLimterModel(
		ret,
		ret["requests_per_ip"],
		ret["max_requests"],
	)

	return repo
}

func (r *GateWayRepository) RateLimitAdapt() []map[string]interface{} {
	var rules []map[string]interface{}
	for action, limit := range r.Gmodel.RateLimitMap {
		rules = append(rules, map[string]interface{}{
			"action":           action,
			"limit_per_second": limit,
		})
	}
	return rules
}

func (g *GateWayRepository) Close() {
	g.Postgresqlrepo.Close()
	g.Redisrepo.Close()
}
