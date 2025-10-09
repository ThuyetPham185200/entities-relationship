package api

import (
	pb "ergservice/internal/api/grpcerg/pb"
)

type ERGGrpcServer struct {
	pb.UnimplementedERGServiceServer
	store ERGStore
}

func NewERGGrpcServer(store ERGStore) *ERGGrpcServer {
	return &ERGGrpcServer{store: store}
}

func (s *ERGGrpcServer) GetEntitiesDetails(req *pb.GetEntitiesRequest, stream pb.ERGService_GetEntitiesDetailsServer) error {
	for _, id := range req.Ids {
		entity, err := s.store.GetEntityByID(id)
		if err != nil {
			continue
		}
		resp := &pb.EntityInfo{
			Name:             entity.Name,
			EntityType:       entity.EntityType,
			ShortDescription: entity.ShortDescription,
			RefLink:          entity.RefLink,
		}
		if err := stream.Send(resp); err != nil {
			return err
		}
	}
	return nil
}

func (s *ERGGrpcServer) GetRelationshipsDetails(req *pb.GetRelationshipsRequest, stream pb.ERGService_GetRelationshipsDetailsServer) error {
	for _, pair := range req.Ids {
		rel, err := s.store.GetRelationship(pair.EntitySrc, pair.EntityDst)
		if err != nil {
			continue
		}
		resp := &pb.RelationshipInfo{
			EntitySrc:        rel.EntitySrc,
			EntityDst:        rel.EntityDst,
			RelationshipType: rel.RelType,
			ShortDescription: rel.ShortDescription,
			RefLink:          rel.RefLink,
		}
		if err := stream.Send(resp); err != nil {
			return err
		}
	}
	return nil
}
