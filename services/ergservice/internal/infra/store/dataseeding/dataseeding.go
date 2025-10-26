package dataseeding

import (
	"ergservice/internal/core/kafkaclient"
	"ergservice/internal/infra/postgresclient/tables"
)

type DataSeeding struct {
	EntitiesSeeding      *EntitiesDBSeeding
	RelationshipsSeeding *RelationshipsDBSeeding
}

func NewDataSeeding(consCfgR kafkaclient.KafkaConfig, tr *tables.RelationshipsTable, consCfgE kafkaclient.KafkaConfig, te *tables.EntitiesTable) *DataSeeding {
	return &DataSeeding{
		EntitiesSeeding:      NewEntitiesDBSeeding(consCfgE, te),
		RelationshipsSeeding: NewRelationshipsDBSeeding(consCfgR, tr),
	}
}

func (s *DataSeeding) Open() error {
	if err := s.EntitiesSeeding.Open(); err != nil {
		return err
	}
	if err := s.RelationshipsSeeding.Open(); err != nil {
		return err
	}
	return nil
}

func (s *DataSeeding) Close() error {
	if err := s.EntitiesSeeding.Close(); err != nil {
		return err
	}
	if err := s.RelationshipsSeeding.Close(); err != nil {
		return err
	}
	return nil
}
