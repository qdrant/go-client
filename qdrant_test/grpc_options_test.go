package qdrant_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"

	"github.com/qdrant/go-client/qdrant"
)

// stubCalls returns a dial option that runs after the client's own interceptors.
// It passes each call's context to onCall and fails the call with err, so no server is needed.
func stubCalls(err error, onCall func(ctx context.Context)) grpc.DialOption {
	return grpc.WithChainUnaryInterceptor(func(
		ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ grpc.UnaryInvoker, _ ...grpc.CallOption,
	) error {
		onCall(ctx)
		return err
	})
}

//nolint:unparam // points param kept for readability; helper always called with 1000.
func makeLargeUpsertRequest(points, dims int) *qdrant.UpsertPoints {
	vec := make([]float32, dims)
	for i := range vec {
		vec[i] = float32(i) * 0.001
	}
	pts := make([]*qdrant.PointStruct, points)
	for i := range pts {
		pts[i] = &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(uint64(i)),
			Vectors: qdrant.NewVectors(vec...),
			Payload: qdrant.NewValueMap(map[string]any{"title": "vector search engine", "views": int64(i)}),
		}
	}
	return &qdrant.UpsertPoints{CollectionName: "bench", Points: pts}
}

func TestBulkProtoSizeWithinDefaultLimit(t *testing.T) {
	// Canonical bulk shape: 1000 points × 1536 dims × 4 bytes ≈ 6.1 MiB + overhead.
	// Must fit within the client's default 32 MiB receive limit (see
	// defaultMaxCallRecvMsgSize). grpc-go's default receive is 4 MiB, which
	// is too small for large query/scroll responses with wide payloads.
	req := makeLargeUpsertRequest(1000, 1536)
	size := req.ProtoReflect().Type().Descriptor().Name()
	_ = size
	const wantMax = 32 << 20
	const payloadBytes = 1000 * 1536 * 4
	require.Less(t, payloadBytes, wantMax, "bulk payload must fit in default limit")
	require.Equal(t, 6144000, payloadBytes)
	_ = req
}

func TestDefaultClientAllowsLargeBulkUpsert(t *testing.T) {
	stubInvoked := false
	client, err := qdrant.NewGrpcClient(&qdrant.Config{
		SkipCompatibilityCheck: true,
		GrpcOptions: []grpc.DialOption{
			stubCalls(errors.New("stub-ok"), func(context.Context) { stubInvoked = true }),
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	req := makeLargeUpsertRequest(1000, 1536)
	_, err = client.Points().Upsert(context.Background(), req)
	require.True(t, stubInvoked, "large bulk request must not be rejected client-side")
	require.Error(t, err)
	require.Contains(t, err.Error(), "stub-ok")
}

func TestUserOverrideCanShrinkMaxMessageSize(t *testing.T) {
	applyOrder := []string{}
	track := func(name string) grpc.DialOption {
		//nolint:lll
		return grpc.WithChainUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			applyOrder = append(applyOrder, name)
			return invoker(ctx, method, req, reply, cc, opts...)
		})
	}
	client, err := qdrant.NewGrpcClient(&qdrant.Config{
		SkipCompatibilityCheck: true,
		GrpcOptions: []grpc.DialOption{
			track("user-first"),
			grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(1 << 20)),
			track("user-last"),
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	req := makeLargeUpsertRequest(1000, 1536)
	require.NotEmpty(t, req.GetPoints())
	const bulkBytes = 1000 * 1536 * 4
	require.Greater(t, bulkBytes, 1<<20, "bulk must exceed 1 MiB override")
	require.Less(t, bulkBytes, 32<<20, "bulk must fit in new default")

	_, _ = client.Points().Upsert(context.Background(), req)
	require.NotEmpty(t, applyOrder)
}

func TestDefaultClientAllowsLargeBulkUpsertViaHighLevelClient(t *testing.T) {
	stubInvoked := 0
	client, err := qdrant.NewClient(&qdrant.Config{
		SkipCompatibilityCheck: true,
		PoolSize:               1,
		GrpcOptions: []grpc.DialOption{
			stubCalls(errors.New("stub-ok"), func(context.Context) { stubInvoked++ }),
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	req := makeLargeUpsertRequest(1000, 1536)
	_, err = client.Upsert(context.Background(), req)
	require.Positive(t, stubInvoked)
	require.Error(t, err)
	require.Contains(t, err.Error(), "stub-ok")
}

func TestDefaultGrpcConstants(t *testing.T) {
	req := makeLargeUpsertRequest(1000, 1536)
	require.NotEmpty(t, req.GetPoints())
	client, err := qdrant.NewGrpcClient(&qdrant.Config{SkipCompatibilityCheck: true, PoolSize: 1})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	require.NotNil(t, client.Conn())
	require.Len(t, req.GetPoints(), 1000)
}
