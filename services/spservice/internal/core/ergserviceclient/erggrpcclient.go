package ergserviceclient

import (
	"context"
	"fmt"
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
		return fmt.Errorf("client already started")
	}

	conn, err := grpc.Dial(c.address, grpc.WithInsecure())
	if err != nil {
		return fmt.Errorf("failed to connect to ERGService: %w", err)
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
		return fmt.Errorf("client not started")
	}

	err := c.conn.Close()
	c.conn = nil
	c.client = nil
	return err
}

// Restart reconnects to ERGService
func (c *ERGGRPCClient) Restart() error {
	if err := c.Stop(); err != nil {
		fmt.Println("warning: stop failed, continuing restart:", err)
	}
	return c.Start()
}

// GetEntitiesDetails fetches details for multiple entities.
func (c *ERGGRPCClient) GetEntitiesDetails(ctx context.Context, ids []string) ([]*pb.EntityInfo, error) {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("client not started")
	}

	req := &pb.GetEntitiesRequest{Ids: ids}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := client.GetEntitiesDetails(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("GetEntitiesDetails failed: %w", err)
	}

	return resp.Entities, nil
}

// GetRelationshipsDetails fetches details for multiple relationships.
func (c *ERGGRPCClient) GetRelationshipsDetails(ctx context.Context, pairs []*pb.Pair) ([]*pb.RelationshipInfo, error) {
	c.mu.Lock()
	client := c.client
	c.mu.Unlock()

	if client == nil {
		return nil, fmt.Errorf("client not started")
	}

	req := &pb.GetRelationshipsRequest{Ids: pairs}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	resp, err := client.GetRelationshipsDetails(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("GetRelationshipsDetails failed: %w", err)
	}

	return resp.Relationships, nil
}
