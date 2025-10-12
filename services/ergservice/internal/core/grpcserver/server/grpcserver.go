package server

import (
	"log"
	"net"

	"google.golang.org/grpc"
)

type RegisterGRPCAPI func(*grpc.Server)

type GRPCServer struct {
	BaseServerProcessor
	server   *grpc.Server
	listener net.Listener
}

func NewGRPCServer(addr string, register RegisterGRPCAPI) *GRPCServer {
	grpcs := grpc.NewServer()
	lis, err := net.Listen("tcp", addr)

	register(grpcs)

	if err != nil {
		log.Fatalf("[GRPCServer] failed to listen: %v", err)
		return nil
	}
	s := &GRPCServer{
		server:   grpcs,
		listener: lis,
	}
	s.Init(s)
	return s
}

// RunningTask implement từ ServerProcessor
func (s *GRPCServer) RunningTask() error {
	return s.server.Serve(s.listener)
}

// Override Stop để shutdown http.Server
func (s *GRPCServer) Stop() error {
	log.Println("⏹️ Shutting down HTTP server...")
	s.server.Stop()
	return nil
}
