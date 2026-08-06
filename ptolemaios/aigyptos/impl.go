package aigyptos

import (
	"context"
	"fmt"
	"time"

	"github.com/odysseia-greek/agora/archytas"
	"github.com/odysseia-greek/agora/hesiodos"
	dionysiosv1 "github.com/odysseia-greek/alexandreia/dionysios/gen/go/v1"
	arv1 "github.com/odysseia-greek/attike/aristophanes/gen/go/v1"
	koinos "github.com/odysseia-greek/makedonia/filippos/gen/go/koinos/v1"
	v1 "github.com/odysseia-greek/makedonia/ptolemaios/gen/go/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ExtendedService interface {
	WaitForHealthyState() bool
	ExtendedSearch(ctx context.Context, request *v1.ExtendedSearch) (*v1.ExtendedSearchResponse, error)
}

const (
	DEFAULTADDRESS string = "localhost:50060"
)

type ExtendedServiceImpl struct {
	Version   string
	Dionysios *hesiodos.GenericGrpcClient[*DionysiosClient]
	Archytas  archytas.Client
	Streamer  arv1.TraceService_ChorusClient
	v1.UnimplementedPtolemaiosServiceServer
}

type DionysiosResearchClient interface {
	Research(ctx context.Context, request *dionysiosv1.ResearchRequest, opts ...grpc.CallOption) (*dionysiosv1.ResearchResponse, error)
}

type DionysiosClient struct {
	client DionysiosResearchClient
	conn   *grpc.ClientConn
}

func NewDionysiosClient(address string) (*DionysiosClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("create Dionysios client: %w", err)
	}
	return &DionysiosClient{
		client: dionysiosv1.NewDionysiosServiceClient(conn),
		conn:   conn,
	}, nil
}

func (d *DionysiosClient) Research(ctx context.Context, request *dionysiosv1.ResearchRequest, opts ...grpc.CallOption) (*dionysiosv1.ResearchResponse, error) {
	return d.client.Research(ctx, request, opts...)
}

func (d *DionysiosClient) Close() error {
	if d == nil || d.conn == nil {
		return nil
	}
	return d.conn.Close()
}

func (e *ExtendedServiceImpl) Close() error {
	if e.Dionysios != nil {
		if err := e.Dionysios.Client.Close(); err != nil {
			return err
		}
	}
	if e.Archytas != nil {
		return e.Archytas.Close()
	}
	return nil
}

type ExtendedServiceClient struct {
	Impl ExtendedService
}
type ExtendedClient struct {
	extended v1.PtolemaiosServiceClient
}

func NewPtolemaiosClient(address string) (*ExtendedClient, error) {
	if address == "" {
		address = DEFAULTADDRESS
	}
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to tracing service: %w", err)
	}
	client := v1.NewPtolemaiosServiceClient(conn)
	return &ExtendedClient{extended: client}, nil
}

func (e *ExtendedClient) WaitForHealthyState() bool {
	timeout := 30 * time.Second
	checkInterval := 1 * time.Second
	endTime := time.Now().Add(timeout)

	for time.Now().Before(endTime) {
		response, err := e.Health(context.Background(), &emptypb.Empty{})
		if err == nil && response.Healthy {
			return true
		}

		time.Sleep(checkInterval)
	}

	return false
}

func (e *ExtendedClient) Health(ctx context.Context, request *emptypb.Empty) (*koinos.HealthResponse, error) {
	return e.extended.Health(ctx, request)
}

func (e *ExtendedClient) ExtendedSearch(ctx context.Context, request *v1.ExtendedSearch) (*v1.ExtendedSearchResponse, error) {
	return e.extended.Search(ctx, request)
}
