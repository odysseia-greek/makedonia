package gateway

import (
	"context"

	"github.com/odysseia-greek/agora/plato/logging"
	"github.com/odysseia-greek/makedonia/alexandros/graph/model"
	eukleidesv1 "github.com/odysseia-greek/makedonia/eukleides/gen/go/v1"
)

// noCountKey is a context key that suppresses eukleides counter increments.
// Use WithNoCount to set it; used for expand sub-queries inside the Exact resolver.
type noCountKey struct{}

// WithNoCount returns a context that signals pushToEukleides to skip counting.
func WithNoCount(ctx context.Context) context.Context {
	return context.WithValue(ctx, noCountKey{}, true)
}

func (a *AlexandrosHandler) pushToEukleides(ctx context.Context, update *eukleidesv1.CountCreationRequest) {
	if ctx.Value(noCountKey{}) != nil {
		return
	}

	var collector eukleidesv1.CountCreationRequestSet
	collector.Request = append(collector.Request, update)

	err := a.CounterStreamer.Send(&collector)
	if err != nil {
		logging.Error(err.Error())
	}
}

func (a *AlexandrosHandler) TopFive(ctx context.Context) (*model.EukleidesTopFiveResponse, error) {

	in := &eukleidesv1.TopFiveRequest{}
	response, err := a.Counter.RetrieveTopFive(ctx, in)

	if err != nil {
		return nil, err
	}

	var out model.EukleidesTopFiveResponse

	for _, resp := range response.TopFive {
		topFive := model.EukleidesTopFive{
			ServiceName: resp.ServiceName,
			Word:        resp.Word,
			LastUsed:    &resp.LastUsed,
			Count:       int32(resp.Count),
		}

		out.TopFive = append(out.TopFive, &topFive)
	}
	return &out, nil
}

func (a *AlexandrosHandler) TopFiveForSession(ctx context.Context, sessionId string) (*model.EukleidesTopFiveResponse, error) {

	in := &eukleidesv1.TopFiveSessionRequest{
		SessionId: sessionId,
	}
	response, err := a.Counter.RetrieveTopFiveForSession(ctx, in)

	if err != nil {
		return nil, err
	}

	var out model.EukleidesTopFiveResponse

	for _, resp := range response.TopFive {
		topFive := model.EukleidesTopFive{
			ServiceName: resp.ServiceName,
			Word:        resp.Word,
			LastUsed:    &resp.LastUsed,
			Count:       int32(resp.Count),
		}

		out.TopFive = append(out.TopFive, &topFive)
	}
	return &out, nil
}

func (a *AlexandrosHandler) TopFiveForService(ctx context.Context, name string) (*model.EukleidesTopFive, error) {

	in := &eukleidesv1.TopFiveServiceRequest{
		Name: name,
	}
	response, err := a.Counter.RetrieveTopFiveService(ctx, in)

	if err != nil {
		return nil, err
	}

	out := model.EukleidesTopFive{
		ServiceName: response.ServiceName,
		Word:        response.Word,
		LastUsed:    &response.LastUsed,
		Count:       int32(response.Count),
	}

	return &out, nil
}
