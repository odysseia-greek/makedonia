package geometrias

import (
	"context"
	"io"
	"time"

	v1 "github.com/odysseia-greek/makedonia/eukleides/gen/go/v1"
)

func (c *CounterServiceImpl) Health(ctx context.Context, request *v1.HealthRequest) (*v1.HealthResponse, error) {
	return &v1.HealthResponse{
		Healthy: true,
		Time:    time.Now().String(),
		Version: c.Version,
	}, nil
}

// Server-side implementations (barebones) for Eukleides service
// CreateNewEntry receives a stream of CountCreationRequestSet and returns an ack.
func (c *CounterServiceImpl) CreateNewEntry(stream v1.Eukleides_CreateNewEntryServer) error {
	for {
		in, err := stream.Recv()
		if err == io.EOF {
			return stream.SendAndClose(&v1.CountStreamResponse{Ack: "Received"})
		}
		if err != nil {
			return err
		}

		go c.createOrUpdate(in)
	}
}

func (c *CounterServiceImpl) createOrUpdate(request *v1.CountCreationRequestSet) {
	now := time.Now().UTC()
	for _, req := range request.Request {
		c.store.Inc(req.SessionId, req.ServiceName, req.Word, now)
	}
}

// RetrieveTopFive returns an empty TopFiveResponse for now (to be implemented later).
func (c *CounterServiceImpl) RetrieveTopFive(ctx context.Context, in *v1.TopFiveRequest) (*v1.TopFiveResponse, error) {
	return &v1.TopFiveResponse{TopFive: c.store.TopFiveGlobal()}, nil
}

// RetrieveTopFiveService returns an empty TopFive placeholder (to be implemented later).
func (c *CounterServiceImpl) RetrieveTopFiveService(ctx context.Context, in *v1.TopFiveServiceRequest) (*v1.TopFive, error) {
	top := c.store.TopFiveByService(in.Name)
	if len(top) == 0 {
		return &v1.TopFive{}, nil
	}
	return top[0], nil
}

// RetrieveTopFiveForSession returns an empty TopFiveResponse for the given session (to be implemented later).
func (c *CounterServiceImpl) RetrieveTopFiveForSession(ctx context.Context, in *v1.TopFiveSessionRequest) (*v1.TopFiveResponse, error) {
	return &v1.TopFiveResponse{TopFive: c.store.TopFiveForSession(in.SessionId)}, nil
}
