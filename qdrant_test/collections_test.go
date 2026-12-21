package qdrant_test

import (
	"context"
	"testing"

	"github.com/qdrant/go-client/qdrant"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCollectionsClient(t *testing.T) {
	collectionName := t.Name()
	vectorSize := uint64(384)
	distance := qdrant.Distance_Cosine
	apiKey := "<COLLECTIONS_TEST>"

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	container, err := distributedQdrant(ctx, apiKey)
	require.NoError(t, err)

	err = container.Start(ctx)
	require.NoError(t, err)

	t.Cleanup(func() {
		err := container.Terminate(ctx)
		require.NoError(t, err)
	})
	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "6334/tcp")
	require.NoError(t, err)

	client, err := qdrant.NewClient(&qdrant.Config{
		Host:   host,
		Port:   int(port.Num()),
		APIKey: apiKey,
	})
	require.NoError(t, err)

	t.Run("CreateCollection", func(t *testing.T) {
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: collectionName,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     vectorSize,
				Distance: distance,
			}),
			ShardingMethod: qdrant.ShardingMethod_Custom.Enum(),
		})
		require.NoError(t, err)

		_, err = client.GetCollectionInfo(ctx, collectionName)
		require.NoError(t, err)
	})

	t.Run("CollectionExists", func(t *testing.T) {
		exists, err := client.CollectionExists(ctx, collectionName)
		require.NoError(t, err)
		require.True(t, exists)
	})

	t.Run("GetCollection", func(t *testing.T) {
		collInfo, err := client.GetCollectionInfo(ctx, collectionName)
		require.NoError(t, err)
		require.Zero(t, collInfo.GetPointsCount())
	})

	t.Run("ListCollections", func(t *testing.T) {
		collections, err := client.ListCollections(ctx)
		require.NoError(t, err)
		require.Contains(t, collections, collectionName)
	})

	t.Run("UpdateCollection", func(t *testing.T) {
		threshold := uint64(1000)
		err := client.UpdateCollection(ctx, &qdrant.UpdateCollection{
			CollectionName: collectionName,
			OptimizersConfig: &qdrant.OptimizersConfigDiff{
				IndexingThreshold: &threshold,
			},
		})
		require.NoError(t, err)

		collInfo, err := client.GetCollectionInfo(ctx, collectionName)
		require.NoError(t, err)
		require.Equal(t, threshold, collInfo.GetConfig().GetOptimizerConfig().GetIndexingThreshold())
	})

	t.Run("CreateCollectionWithIndexingAndRescoring", func(t *testing.T) {
		name := collectionName + "_indexing_rescoring"
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     vectorSize,
				Distance: distance,
			}),
			HnswConfig: &qdrant.HnswConfigDiff{
				IndexingAlgorithm: qdrant.IndexingAlgorithm_IndexingAlgorithmHnsw.Enum(),
				IndexingEffort:    qdrant.IndexingEffort_IndexingEffortHigh.Enum(),
			},
			RescoringStrategy: qdrant.RescoringStrategy_RescoringBySegment.Enum(),
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = client.DeleteCollection(ctx, name)
		})

		collInfo, err := client.GetCollectionInfo(ctx, name)
		require.NoError(t, err)
		hnsw := collInfo.GetConfig().GetHnswConfig()
		require.Equal(t, qdrant.IndexingAlgorithm_IndexingAlgorithmHnsw, hnsw.GetIndexingAlgorithm())
		require.Equal(t, qdrant.IndexingEffort_IndexingEffortHigh, hnsw.GetIndexingEffort())
		require.Equal(t, qdrant.RescoringStrategy_RescoringBySegment, collInfo.GetConfig().GetRescoringStrategy())

		err = client.UpdateCollection(ctx, &qdrant.UpdateCollection{
			CollectionName:    name,
			RescoringStrategy: qdrant.RescoringStrategy_RescoringByShard.Enum(),
		})
		require.NoError(t, err)

		collInfo, err = client.GetCollectionInfo(ctx, name)
		require.NoError(t, err)
		require.Equal(t, qdrant.RescoringStrategy_RescoringByShard, collInfo.GetConfig().GetRescoringStrategy())
	})

	t.Run("StrictModeRequireTenantFilter", func(t *testing.T) {
		name := collectionName + "_tenant_filter"
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     vectorSize,
				Distance: distance,
			}),
			StrictModeConfig: &qdrant.StrictModeConfig{
				Enabled:             qdrant.PtrOf(true),
				RequireTenantFilter: qdrant.PtrOf(true),
			},
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = client.DeleteCollection(ctx, name)
		})

		collInfo, err := client.GetCollectionInfo(ctx, name)
		require.NoError(t, err)
		require.True(t, collInfo.GetConfig().GetStrictModeConfig().GetRequireTenantFilter())

		_, err = client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
			CollectionName:   name,
			FieldName:        "tenant",
			FieldType:        qdrant.FieldType_FieldTypeKeyword.Enum(),
			FieldIndexParams: qdrant.NewPayloadIndexParamsKeyword(&qdrant.KeywordIndexParams{IsTenant: qdrant.PtrOf(true)}),
			Wait:             qdrant.PtrOf(true),
		})
		require.NoError(t, err)

		query := make([]float32, vectorSize)
		query[0] = 1

		// No tenant condition: rejected by strict mode.
		_, err = client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: name,
			Query:          qdrant.NewQueryDense(query),
		})
		require.Error(t, err)

		_, err = client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: name,
			Query:          qdrant.NewQueryDense(query),
			Filter: &qdrant.Filter{
				Must: []*qdrant.Condition{qdrant.NewMatch("tenant", "a")},
			},
		})
		require.NoError(t, err)
	})

	t.Run("CollectionClusterInfoShardHistory", func(t *testing.T) {
		name := collectionName + "_shard_history"
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     vectorSize,
				Distance: distance,
			}),
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = client.DeleteCollection(ctx, name)
		})

		info, err := client.GetCollectionClusterInfo(ctx, name)
		require.NoError(t, err)
		require.NotEmpty(t, info.GetLocalShards())
		for _, shard := range info.GetLocalShards() {
			// The server only reports history in distributed mode, which this container runs in.
			require.NotNil(t, shard.GetHistory())
		}
	})

	t.Run("CreateCollectionWithIdTracker", func(t *testing.T) {
		name := collectionName + "_id_tracker"
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     vectorSize,
				Distance: distance,
			}),
			IdTracker: &qdrant.IdTrackerParams{
				Memory: qdrant.Memory_Cached.Enum(),
			},
		})
		require.NoError(t, err)

		collInfo, err := client.GetCollectionInfo(ctx, name)
		require.NoError(t, err)
		require.Equal(t, qdrant.Memory_Cached, collInfo.GetConfig().GetParams().GetIdTracker().GetMemory())
		require.NotNil(t, collInfo.GetCreatedAt())

		err = client.DeleteCollection(ctx, name)
		require.NoError(t, err)
	})

	t.Run("AliasOperations", func(t *testing.T) {
		aliasName := "test_alias"
		newAliasName := "new_test_alias"

		t.Run("CreateAlias", func(t *testing.T) {
			err := client.CreateAlias(ctx, aliasName, collectionName)
			require.NoError(t, err)

			aliases, err := client.ListCollectionAliases(ctx, collectionName)
			require.NoError(t, err)
			require.Contains(t, aliases, aliasName)
		})

		t.Run("ListCollectionAliases", func(t *testing.T) {
			aliases, err := client.ListCollectionAliases(ctx, collectionName)
			require.NoError(t, err)
			require.Contains(t, aliases, aliasName)
		})

		t.Run("ListAliases", func(t *testing.T) {
			allAliases, err := client.ListAliases(ctx)
			require.NoError(t, err)
			require.NotEmpty(t, allAliases)
		})

		t.Run("RenameAlias", func(t *testing.T) {
			err := client.RenameAlias(ctx, aliasName, newAliasName)
			require.NoError(t, err)

			aliases, err := client.ListCollectionAliases(ctx, collectionName)
			require.NoError(t, err)
			require.Contains(t, aliases, newAliasName)
			require.NotContains(t, aliases, aliasName)
		})

		t.Run("DeleteAlias", func(t *testing.T) {
			err := client.DeleteAlias(ctx, newAliasName)
			require.NoError(t, err)

			aliases, err := client.ListCollectionAliases(ctx, collectionName)
			require.NoError(t, err)
			require.NotContains(t, aliases, newAliasName)
		})
	})

	t.Run("ShardKeyOperations", func(t *testing.T) {
		shardKey := "test_shard_key"

		t.Run("CreateShardKey", func(t *testing.T) {
			err := client.CreateShardKey(ctx, collectionName, &qdrant.CreateShardKey{
				ShardKey: qdrant.NewShardKey(shardKey),
			})
			require.NoError(t, err)
		})

		t.Run("DeleteShardKey", func(t *testing.T) {
			err := client.DeleteShardKey(ctx, collectionName, &qdrant.DeleteShardKey{
				ShardKey: qdrant.NewShardKey(shardKey),
			})
			require.NoError(t, err)
		})
	})

	t.Run("DeleteCollection", func(t *testing.T) {
		err := client.DeleteCollection(ctx, collectionName)
		require.NoError(t, err)

		exists, err := client.CollectionExists(ctx, collectionName)
		require.NoError(t, err)
		require.False(t, exists)
	})

	t.Run("CreateCollectionWithInvalidParams", func(t *testing.T) {
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: "",
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     0,
				Distance: qdrant.Distance_Cosine,
			}),
		})
		require.Error(t, err)
	})

	t.Run("UpdateNonExistentCollection", func(t *testing.T) {
		err := client.UpdateCollection(ctx, &qdrant.UpdateCollection{
			CollectionName: "non_existent_collection",
			OptimizersConfig: &qdrant.OptimizersConfigDiff{
				IndexingThreshold: new(uint64),
			},
		})
		require.Error(t, err)
	})

	t.Run("DeleteNonExistentCollection", func(t *testing.T) {
		err := client.DeleteCollection(ctx, "non_existent_collection")
		require.Error(t, err)
		require.Equal(t, codes.NotFound, status.Code(err))
	})
}
