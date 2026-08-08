package gateway

import (
	"context"

	"github.com/odysseia-greek/makedonia/alexandros/graph/model"
	hefaistionv1 "github.com/odysseia-greek/makedonia/hefaistion/gen/go/v1"
	"github.com/odysseia-greek/makedonia/hefaistion/philia"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (a *AlexandrosHandler) DictionaryMeta(ctx context.Context) (*model.DictionaryMeta, error) {
	outCtx, cancel, _ := a.outgoingCtx(ctx)
	defer cancel()

	var grpcResponse *hefaistionv1.DictionaryMetaResponse
	err := a.ExactClient.CallWithReconnect(func(client *philia.ExactClient) error {
		var innerErr error
		grpcResponse, innerErr = client.DictionaryMeta(outCtx, &emptypb.Empty{})
		return innerErr
	})
	if err != nil {
		return nil, err
	}

	return &model.DictionaryMeta{
		TotalRecords:   grpcResponse.TotalRecords,
		UpdatedRecords: grpcResponse.UpdatedRecords,
		LegacyRecords:  grpcResponse.LegacyRecords,
	}, nil
}

func (a *AlexandrosHandler) RandomExtendedWords(ctx context.Context, amount int32) (*model.RandomExtendedWords, error) {
	outCtx, cancel, _ := a.outgoingCtx(ctx)
	defer cancel()

	var grpcResponse *hefaistionv1.RandomExtendedWordsResponse
	err := a.ExactClient.CallWithReconnect(func(client *philia.ExactClient) error {
		var innerErr error
		grpcResponse, innerErr = client.RandomExtendedWords(outCtx, &hefaistionv1.RandomExtendedWordsRequest{Amount: amount})
		return innerErr
	})
	if err != nil {
		return nil, err
	}

	return &model.RandomExtendedWords{Greek: grpcResponse.Greek}, nil
}
