package aigyptos

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/odysseia-greek/agora/plato/config"
	"github.com/odysseia-greek/agora/plato/logging"
	"github.com/odysseia-greek/agora/plato/service"
	dionysiosv1 "github.com/odysseia-greek/alexandreia/dionysios/gen/go/v1"
	"github.com/odysseia-greek/attike/aristophanes/comedy"
	arv1 "github.com/odysseia-greek/attike/aristophanes/gen/go/v1"
	koinos "github.com/odysseia-greek/makedonia/filippos/gen/go/koinos/v1"
	v1 "github.com/odysseia-greek/makedonia/ptolemaios/gen/go/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (e *ExtendedServiceImpl) Health(ctx context.Context, request *emptypb.Empty) (*koinos.HealthResponse, error) {
	return &koinos.HealthResponse{
		Healthy:        true,
		Time:           time.Now().String(),
		DatabaseHealth: nil,
		Version:        e.Version,
	}, nil
}

func (e *ExtendedServiceImpl) Search(ctx context.Context, request *v1.ExtendedSearch) (*v1.ExtendedSearchResponse, error) {
	requestId := CurrentRequestID(ctx, config.DefaultTracingName, service.HeaderKey)

	analyseResult := &v1.ExtendedSearchResponse{}

	cacheItem, _ := e.Archytas.Get(request.Word)
	if cacheItem != nil {
		err := json.Unmarshal(cacheItem, &analyseResult)
		if err != nil {
			return nil, err
		}

		logging.Debug(fmt.Sprintf("found in cache: %s number of results: %d", request.Word, len(analyseResult.FoundInText.Texts)))

		go comedy.CacheSpan(string(cacheItem), request.Word, ctx, e.Streamer)
		return analyseResult, nil
	}

	dionysiosSpan := &arv1.ObserveRequest{
		Kind: &arv1.ObserveRequest_Action{Action: &arv1.ObserveAction{
			Action: "researchText",
			Status: fmt.Sprintf("querying Dionysios for word: %s", request.Word),
		}},
	}

	comedy.ServiceToServiceSpanWithCtx(ctx, dionysiosSpan, e.Streamer)

	if e.Dionysios == nil {
		return nil, fmt.Errorf("Dionysios research client is not configured")
	}

	researchCtx, cancel := createRequestHeader(ctx, requestId, "")
	defer cancel()

	var source *dionysiosv1.ResearchResponse
	err := e.Dionysios.CallWithReconnect(func(client *DionysiosClient) error {
		var researchErr error
		source, researchErr = client.Research(researchCtx, &dionysiosv1.ResearchRequest{
			Rootword: request.Word,
			Limit:    5,
		})
		return researchErr
	})
	if err != nil {
		if isDionysiosNoResults(err) {
			logging.Debug(fmt.Sprintf("Dionysios found no text results for: %s", request.Word))
			analyseResult.FoundInText = emptyAnalyzeTextResponse(request.Word)
		} else {
			return nil, fmt.Errorf("Dionysios research failed: %w", err)
		}
	} else {
		analyseResult.FoundInText = mapDionysiosResearch(source)
	}

	analyseResultJson, _ := json.Marshal(analyseResult)

	standardDuration := time.Minute * 10
	err = e.Archytas.SetBytesWithTTL(request.Word, analyseResultJson, standardDuration)
	if err != nil {
		logging.Error(err.Error())
	}

	logging.Debug(fmt.Sprintf("found in Dionysios: %s number of results: %d", request.Word, len(analyseResult.FoundInText.Texts)))

	return analyseResult, nil
}

func emptyAnalyzeTextResponse(rootword string) *v1.AnalyzeTextResponse {
	return &v1.AnalyzeTextResponse{
		Rootword:     rootword,
		Conjugations: []*v1.Conjugations{},
		Texts:        []*v1.AnalyzeResult{},
	}
}

func isDionysiosNoResults(err error) bool {
	if err == nil {
		return false
	}

	grpcStatus, ok := status.FromError(err)
	if !ok {
		return false
	}
	if grpcStatus.Code() == codes.NotFound {
		return true
	}

	return grpcStatus.Code() == codes.InvalidArgument &&
		strings.Contains(strings.ToLower(grpcStatus.Message()), "no hits for rootword")
}

func mapDionysiosResearch(source *dionysiosv1.ResearchResponse) *v1.AnalyzeTextResponse {
	result := emptyAnalyzeTextResponse("")
	if source == nil {
		return result
	}

	result.Rootword = source.GetRootword()
	result.PartOfSpeech = source.GetPartOfSpeech()
	for _, conjugation := range source.GetConjugations() {
		result.Conjugations = append(result.Conjugations, &v1.Conjugations{
			Word: conjugation.GetWord(),
			Rule: conjugation.GetRule(),
		})
	}
	for _, text := range source.GetResults() {
		mapped := &v1.AnalyzeResult{
			ReferenceLink: text.GetReferenceLink(),
			Author:        text.GetAuthor(),
			Book:          text.GetBook(),
			Reference:     text.GetReference(),
		}
		if text.GetText() != nil {
			mapped.Text = &v1.Rhema{
				Greek:        text.GetText().GetGreek(),
				Translations: text.GetText().GetTranslations(),
				Section:      text.GetText().GetSection(),
			}
		}
		result.Texts = append(result.Texts, mapped)
	}

	return result
}

func createRequestHeader(ctx context.Context, requestID, sessionID string) (context.Context, context.CancelFunc) {
	requestCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	md := metadata.New(map[string]string{
		config.HeaderKey:    requestID,
		config.SessionIdKey: sessionID,
	})
	return metadata.NewOutgoingContext(requestCtx, md), cancel
}

func CurrentRequestID(ctx context.Context, ctxKey any, headerKey string) string {
	if v := ctx.Value(ctxKey); v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get(headerKey); len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}
