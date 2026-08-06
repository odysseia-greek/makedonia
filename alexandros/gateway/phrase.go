package gateway

import (
	"context"

	"github.com/odysseia-greek/makedonia/alexandros/graph/model"
	eukleidesv1 "github.com/odysseia-greek/makedonia/eukleides/gen/go/v1"
	koinos "github.com/odysseia-greek/makedonia/filippos/gen/go/koinos/v1"
	parmenionv1 "github.com/odysseia-greek/makedonia/parmenion/gen/go/v1"
	"github.com/odysseia-greek/makedonia/parmenion/strategos"
)

func (a *AlexandrosHandler) Phrase(ctx context.Context, request *koinos.SearchQuery) (*model.SearchResponse, error) {
	outCtx, cancel, sessionId := a.outgoingCtx(ctx)
	defer cancel()

	eukleidesUpdate := eukleidesv1.CountCreationRequest{
		Word:        request.Word,
		ServiceName: "phrase",
		SearchType:  "phrase",
		SessionId:   sessionId,
	}

	go a.pushToEukleides(ctx, &eukleidesUpdate)

	var grpcResponse *parmenionv1.SearchResponse

	err := a.PhraseClient.CallWithReconnect(func(client *strategos.PhraseClient) error {
		var innerErr error
		grpcResponse, innerErr = client.Search(outCtx, request)
		return innerErr
	})
	if err != nil {
		return nil, err
	}

	lemmas := parseResults(grpcResponse.Results)

	resp := &model.SearchResponse{
		Results: lemmas, // if you ever build this from scratch, prefer [] over nil
		PageInfo: &model.PageInfo{
			Page:  grpcResponse.PageInfo.Page,
			Size:  grpcResponse.PageInfo.Size,
			Total: grpcResponse.PageInfo.Total,
		},
	}

	return resp, nil
}
