package grpc

import (
	userpb "github.com/procodezero/video-platform/pkg/protos/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type UserClient struct {
	conn *grpc.ClientConn
	svc  userpb.UserServiceClient
}

func NewUserClient(addr string) (*UserClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &UserClient{
		conn: conn,
		svc:  userpb.NewUserServiceClient(conn),
	}, err
}

func (c *UserClient) Close() error {
	return c.conn.Close()
}

func (c *UserClient) Service() userpb.UserServiceClient {
	return c.svc
}
