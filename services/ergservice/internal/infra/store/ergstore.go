package store

import dbclient "ergservice/internal/infra/postgresclient"

type ERGStore struct {
	DBclient *dbclient.PostgresClient
}

func NewERGStore(host, port, user, password, dbname string) *ERGStore {
	return &ERGStore{
		DBclient: dbclient.NewPostgresClient(host, port, user, password, dbname),
	}
}
