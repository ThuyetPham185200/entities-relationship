package ergserviceclient

import (
	"context"
	"fmt"
	"io"
	"spservice/internal/core/ergserviceclient/grpcerg/pb"
	"sync"
	"time"

	"google.golang.org/grpc"
)

type ERGGRPCClient struct {
	address string
	conn    *grpc.ClientConn
	client  pb.ERGServiceClient
	mu      sync.Mutex
}

// NewERGGRPCClient creates a new instance (not yet connected)
func NewERGGRPCClient(address string) *ERGGRPCClient {
	return &ERGGRPCClient{
		address: address,
	}
}

// Start initializes the gRPC connection
func (c *ERGGRPCClient) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return fmt.Errorf("[ERGGRPCClient] client already started")
	}

	conn, err := grpc.Dial(c.address, grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("[ERGGRPCClient] failed to connect to ERGService: %w", err)
	}

	c.conn = conn
	c.client = pb.NewERGServiceClient(conn)
	return nil
}

// Stop closes the gRPC connection
func (c *ERGGRPCClient) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("[ERGGRPCClient] client not started")
	}

	err := c.conn.Close()
	c.conn = nil
	c.client = nil
	return err
}

// Restart reconnects to ERGService
func (c *ERGGRPCClient) Restart() error {
	if err := c.Stop(); err != nil {
		fmt.Println("[ERGGRPCClient] warning: stop failed, continuing restart:", err)
	}
	return c.Start()
}

// GetEntitiesDetails fetches details for multiple entities via server streaming.
func (c *ERGGRPCClient) GetEntitiesDetails(ctx context.Context, ids []string) ([]*pb.EntityInfo, error) {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("[ERGGRPCClient] client not started")
	}

	req := &pb.GetEntitiesRequest{Ids: ids}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	stream, err := client.GetEntitiesDetails(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("[ERGGRPCClient] GetEntitiesDetails failed: %w", err)
	}

	var entities []*pb.EntityInfo
	for {
		entity, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("[ERGGRPCClient] stream.Recv failed: %w", err)
		}
		entities = append(entities, entity)
	}

	return entities, nil
}

// GetRelationshipsDetails fetches details for multiple relationships via server streaming.
func (c *ERGGRPCClient) GetRelationshipsDetails(ctx context.Context, pairs []*pb.Pair) ([]*pb.RelationshipInfo, error) {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("[ERGGRPCClient] client not started")
	}

	req := &pb.GetRelationshipsRequest{Ids: pairs}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	stream, err := client.GetRelationshipsDetails(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("[ERGGRPCClient] GetRelationshipsDetails failed: %w", err)
	}

	var relationships []*pb.RelationshipInfo
	for {
		info, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("[ERGGRPCClient] stream.Recv failed: %w", err)
		}
		relationships = append(relationships, info)
	}

	return relationships, nil
}
