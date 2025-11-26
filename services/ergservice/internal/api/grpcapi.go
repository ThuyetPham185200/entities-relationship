package api

import (
	"database/sql"
	pb "ergservice/internal/api/grpcerg/pb"
	"ergservice/internal/infra/store"
	"fmt"
)

type ERGGrpcAPI struct {
	pb.UnimplementedERGServiceServer
	store *store.ERGStore
}

func NewERGGrpcAPI(store *store.ERGStore) *ERGGrpcAPI {
	return &ERGGrpcAPI{store: store}
}

func (s *ERGGrpcAPI) Open() error {
	return s.store.Open()
}

func (s *ERGGrpcAPI) Close() error {
	return s.store.Close()
}

func (s *ERGGrpcAPI) GetEntitiesDetails(req *pb.GetEntitiesRequest, stream pb.ERGService_GetEntitiesDetailsServer) error {
	fmt.Printf("[ERGGrpcAPI] GetEntitiesDetails Received: ")
	fmt.Println(req.Ids)
	for _, id := range req.Ids {
		entity, err := s.store.GetEntityByID(id)
		if err != nil {
			fmt.Println(err)
			continue
		}

		resp := &pb.EntityInfo{
			Name:             entity.Name,
			Id:               id,
			EntityType:       "",
			ShortDescription: nullToString(entity.ShortDescription),
			RefLink:          nullToString(entity.RefLink),
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
	return nil
}

func (s *ERGGrpcAPI) GetRelationshipsDetails(req *pb.GetRelationshipsRequest, stream pb.ERGService_GetRelationshipsDetailsServer) error {
	fmt.Printf("[ERGGrpcAPI] GetRelationshipsDetails Received: ")
	fmt.Println(req.Ids)
	for _, pair := range req.Ids {
		rel, err := s.store.GetRelationship(pair.EntitySrc, pair.EntityDst)
		if err != nil {
			fmt.Println(err)
			continue
		}

		resp := &pb.RelationshipInfo{
			EntitySrc:        rel.EntitySrc,
			EntityDst:        rel.EntityDst,
			RelationshipType: "",
			ShortDescription: nullToString(rel.ShortDescription),
			RefLink:          nullToString(rel.RefLink),
		}

		if err := stream.Send(resp); err != nil {
			return err
		}
	}
	return nil
}

func nullToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}
