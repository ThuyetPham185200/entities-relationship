package cdcmanager

import (
	"ergservice/internal/core/cdcmanager/cdc"
	"ergservice/internal/core/kafkaclient"
	"log"

	"github.com/jackc/pglogrepl"
)

type CDCManager struct {
	cdcclient   *cdc.CDCClient
	relProducer *kafkaclient.KafkaProducer
	entProducer *kafkaclient.KafkaProducer
}

func NewCDCManager(cfgcd *cdc.CDCConfig, cfgrelpro kafkaclient.KafkaConfig, cfgentpro kafkaclient.KafkaConfig) *CDCManager {
	cdcclient := cdc.NewCDCClient(cfgcd)
	relp := &kafkaclient.KafkaProducer{}
	relp.Init(cfgrelpro)
	entp := &kafkaclient.KafkaProducer{}
	entp.Init(cfgentpro)
	return &CDCManager{
		cdcclient:   cdcclient,
		relProducer: relp,
		entProducer: entp,
	}
}

func (c *CDCManager) Open() error {
	c.cdcclient.RegisterHandler(c.msgHandler)
	if err := c.relProducer.Open(); err != nil {
		return err
	}
	if err := c.entProducer.Open(); err != nil {
		return err
	}

	if err := c.cdcclient.Open(); err != nil {
		return err
	}
	return nil
}

func (c *CDCManager) Close() error {
	if err := c.cdcclient.Close(); err != nil {
		return err
	}
	if err := c.relProducer.Close(); err != nil {
		return err
	}
	if err := c.entProducer.Close(); err != nil {
		return err
	}
	return nil
}

func (c *CDCManager) msgHandler(logicalMsg pglogrepl.Message) {
	switch m := logicalMsg.(type) {
	case *pglogrepl.RelationMessage:
		// Remember table schema
		event.columns = make([]string, len(m.Columns))
		for i, col := range m.Columns {
			event.columns[i] = col.Name
		}
		event.relation = m.Namespace + "." + m.RelationName
		log.Printf("[Relation] %s", event.relation)

	case *pglogrepl.InsertMessage:
		s.printChange("INSERT", m.Tuple)

	case *pglogrepl.UpdateMessage:
		s.printChange("UPDATE", m.NewTuple)

	case *pglogrepl.DeleteMessage:
		s.printChange("DELETE", m.OldTuple)

	case *pglogrepl.TruncateMessage:
		log.Printf("[TRUNCATE] RelationIDs=%v", m.RelationIDs)
	}
}
