package gateway

import (
	"context"
	"testing"

	eukleidesv1 "github.com/odysseia-greek/makedonia/eukleides/gen/go/v1"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/metadata"
)

// mockCounterStream is a minimal in-memory implementation of
// eukleidesv1.Eukleides_CreateNewEntryClient used only in tests.
type mockCounterStream struct {
	sent []*eukleidesv1.CountCreationRequestSet
}

func (m *mockCounterStream) Send(req *eukleidesv1.CountCreationRequestSet) error {
	m.sent = append(m.sent, req)
	return nil
}
func (m *mockCounterStream) CloseAndRecv() (*eukleidesv1.CountStreamResponse, error) { return nil, nil }
func (m *mockCounterStream) Header() (metadata.MD, error)                            { return nil, nil }
func (m *mockCounterStream) Trailer() metadata.MD                                    { return nil }
func (m *mockCounterStream) CloseSend() error                                        { return nil }
func (m *mockCounterStream) Context() context.Context                                { return context.Background() }
func (m *mockCounterStream) SendMsg(v interface{}) error                             { return nil }
func (m *mockCounterStream) RecvMsg(v interface{}) error                             { return nil }

func TestPushToEukleides_NormalContext_SendsCounts(t *testing.T) {
	mock := &mockCounterStream{}
	handler := &AlexandrosHandler{CounterStreamer: mock}

	handler.pushToEukleides(context.Background(), &eukleidesv1.CountCreationRequest{
		Word:        "λόγος",
		ServiceName: "exact",
		SearchType:  "exact",
	})

	assert.Equal(t, 1, len(mock.sent))
	assert.Equal(t, "λόγος", mock.sent[0].Request[0].Word)
	assert.Equal(t, "exact", mock.sent[0].Request[0].ServiceName)
}

func TestPushToEukleides_NoCountContext_SkipsSend(t *testing.T) {
	mock := &mockCounterStream{}
	handler := &AlexandrosHandler{CounterStreamer: mock}

	noCountCtx := WithNoCount(context.Background())
	handler.pushToEukleides(noCountCtx, &eukleidesv1.CountCreationRequest{
		Word:        "λόγος",
		ServiceName: "fuzzy",
		SearchType:  "fuzzy",
	})

	assert.Equal(t, 0, len(mock.sent),
		"expand sub-query must not increment eukleides counters")
}

func TestWithNoCount_PreservesParentValues(t *testing.T) {
	type testKey struct{}
	parent := context.WithValue(context.Background(), testKey{}, "keep-me")
	ctx := WithNoCount(parent)

	assert.Equal(t, "keep-me", ctx.Value(testKey{}), "parent values must survive WithNoCount")
	assert.NotNil(t, ctx.Value(noCountKey{}), "noCountKey must be set")
}
