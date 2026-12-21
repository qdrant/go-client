package qdrant_test

import (
	"context"
	"testing"

	"github.com/qdrant/go-client/qdrant"
	"github.com/stretchr/testify/require"
)

func TestPointsClient(t *testing.T) {
	collectionName := t.Name()
	vectorSize := uint64(4)
	distance := qdrant.Distance_Cosine
	apiKey := "<POINTS_TEST>"

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	container, err := standaloneQdrant(ctx, apiKey)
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

	err = client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     vectorSize,
			Distance: distance,
		}),
	})
	require.NoError(t, err)

	wait := true

	result, err := client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
		CollectionName: collectionName,
		FieldName:      "key",
		FieldType:      qdrant.FieldType_FieldTypeKeyword.Enum(),
		Wait:           &wait,
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	testPointID := qdrant.NewID("ed7ac159-d8a7-41fb-9da3-66a14916330f")

	t.Run("UpsertPoints", func(t *testing.T) {
		points := []*qdrant.PointStruct{
			{
				Id:      testPointID,
				Vectors: qdrant.NewVectors(0.1, 0.2, 0.3, 0.4),
			},
		}
		res, err := client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: collectionName,
			Points:         points,
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)

		// Test with invalid vector size
		points[0].Vectors = qdrant.NewVectors(0.1, 0.2)
		res, err = client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: collectionName,
			Points:         points,
			Wait:           &wait,
		})
		require.Error(t, err)
		require.Nil(t, res)
	})

	t.Run("GetPoints", func(t *testing.T) {
		points, err := client.Get(ctx, &qdrant.GetPoints{
			CollectionName: collectionName,
			Ids: []*qdrant.PointId{
				testPointID,
			},
		})
		require.NoError(t, err)
		require.Len(t, points, 1)

		// Test with non-existent point ID
		points, err = client.Get(ctx, &qdrant.GetPoints{
			CollectionName: collectionName,
			Ids: []*qdrant.PointId{
				qdrant.NewIDNum(423),
			},
		})
		require.NoError(t, err)
		require.Empty(t, points)
	})

	t.Run("CountPoints", func(t *testing.T) {
		count, err := client.Count(ctx, &qdrant.CountPoints{
			CollectionName: collectionName,
		})
		require.NoError(t, err)
		require.Equal(t, uint64(1), count)
	})

	t.Run("ScrollPoints", func(t *testing.T) {
		points, err := client.Scroll(ctx, &qdrant.ScrollPoints{
			CollectionName: collectionName,
		})
		require.NoError(t, err)
		require.Len(t, points, 1)
	})

	t.Run("UpdateVectors", func(t *testing.T) {
		points := []*qdrant.PointVectors{
			{
				Id:      testPointID,
				Vectors: qdrant.NewVectors(0.4, 0.5, 0.6, 0.7),
			},
		}
		res, err := client.UpdateVectors(ctx, &qdrant.UpdatePointVectors{
			CollectionName: collectionName,
			Points:         points,
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)

		// Test with invalid vector size
		points[0].Vectors = qdrant.NewVectors(0.1, 0.2)
		res, err = client.UpdateVectors(ctx, &qdrant.UpdatePointVectors{
			CollectionName: collectionName,
			Points:         points,
			Wait:           &wait,
		})
		require.Error(t, err)
		require.Nil(t, res)
	})

	t.Run("QueryPoints", func(t *testing.T) {
		res, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
		})
		require.NoError(t, err)
		require.Len(t, res, 1)

		// Test with invalid query vector size
		res, err = client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Query:          qdrant.NewQuery(0.1, 0.2),
		})
		require.Error(t, err)
		require.Nil(t, res)
	})

	t.Run("QueryBatchPoints", func(t *testing.T) {
		res, err := client.QueryBatch(ctx, &qdrant.QueryBatchPoints{
			CollectionName: collectionName,
			QueryPoints: []*qdrant.QueryPoints{
				{
					CollectionName: collectionName,
					Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
				},
			},
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("QueryGroups", func(t *testing.T) {
		groups, err := client.QueryGroups(ctx, &qdrant.QueryPointGroups{
			CollectionName: collectionName,
			Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
			GroupBy:        "key",
		})
		require.NoError(t, err)
		require.Empty(t, groups)
	})

	t.Run("QueryFormula", func(t *testing.T) {
		score := qdrant.NewExpressionVariable("$score")
		res, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Prefetch: []*qdrant.PrefetchQuery{
				{Query: qdrant.NewQuery(0.1, 0.2, 0.3, 0.4)},
			},
			Query: qdrant.NewQueryFormula(&qdrant.Formula{
				Expression: qdrant.NewExpressionSum(&qdrant.SumExpression{
					Sum: []*qdrant.Expression{
						qdrant.NewExpressionMax(&qdrant.MaxExpression{
							Max: []*qdrant.Expression{score, qdrant.NewExpressionConstant(2)},
						}),
						qdrant.NewExpressionMin(&qdrant.MinExpression{
							Min: []*qdrant.Expression{score, qdrant.NewExpressionConstant(0)},
						}),
						qdrant.NewExpressionAcosh(qdrant.NewExpressionConstant(1)),
					},
				}),
			}),
		})
		require.NoError(t, err)
		require.Len(t, res, 1)
		require.InDelta(t, 2, res[0].GetScore(), 1e-6)
	})

	t.Run("QueryDBSF", func(t *testing.T) {
		res, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Prefetch: []*qdrant.PrefetchQuery{
				{Query: qdrant.NewQuery(0.1, 0.2, 0.3, 0.4)},
				{Query: qdrant.NewQuery(0.4, 0.3, 0.2, 0.1)},
			},
			Query: qdrant.NewQueryDBSF(&qdrant.Dbsf{
				Weights: []float32{1, 2},
			}),
		})
		require.NoError(t, err)
		require.Len(t, res, 1)
	})

	t.Run("QueryWithPrefetchScores", func(t *testing.T) {
		direct, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
		})
		require.NoError(t, err)
		require.Len(t, direct, 1)

		res, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Prefetch: []*qdrant.PrefetchQuery{
				{Query: qdrant.NewQuery(0.1, 0.2, 0.3, 0.4)},
			},
			Query:              qdrant.NewQueryFusion(qdrant.Fusion_RRF),
			WithPrefetchScores: qdrant.NewWithPrefetchScores(true),
		})
		require.NoError(t, err)
		require.Len(t, res, 1)
		require.Len(t, res[0].GetPrefetch(), 1)
		// The prefetch score is the score before fusion, i.e. the plain query score.
		require.InDelta(t, direct[0].GetScore(), res[0].GetPrefetch()[0].GetScore(), 1e-6)

		// Disabled: no prefetch results.
		res, err = client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: collectionName,
			Prefetch: []*qdrant.PrefetchQuery{
				{Query: qdrant.NewQuery(0.1, 0.2, 0.3, 0.4)},
			},
			Query:              qdrant.NewQueryFusion(qdrant.Fusion_RRF),
			WithPrefetchScores: qdrant.NewWithPrefetchScores(false),
		})
		require.NoError(t, err)
		require.Len(t, res, 1)
		require.Empty(t, res[0].GetPrefetch())
	})

	t.Run("QueryBatchOnErrorFailQuery", func(t *testing.T) {
		missingID := qdrant.NewIDNum(424242)
		queries := []*qdrant.QueryPoints{
			{
				CollectionName: collectionName,
				Query:          qdrant.NewQuery(0.1, 0.2, 0.3, 0.4),
			},
			{
				CollectionName: collectionName,
				Query: qdrant.NewQueryRecommend(&qdrant.RecommendInput{
					Positive: []*qdrant.VectorInput{qdrant.NewVectorInputID(missingID)},
				}),
			},
		}

		// Default (FailBatch): one bad query fails the whole batch.
		_, err := client.QueryBatch(ctx, &qdrant.QueryBatchPoints{
			CollectionName: collectionName,
			QueryPoints:    queries,
		})
		require.Error(t, err)

		res, err := client.QueryBatch(ctx, &qdrant.QueryBatchPoints{
			CollectionName: collectionName,
			QueryPoints:    queries,
			OnError:        qdrant.BatchErrorMode_FailQuery.Enum(),
		})
		require.NoError(t, err)
		require.Len(t, res, 2)
		require.Nil(t, res[0].GetError())
		require.Len(t, res[0].GetResult(), 1)
		require.NotNil(t, res[1].GetError())
		require.Equal(t, qdrant.QueryBatchErrorCode_PointNotFound, res[1].GetError().GetCode())
		require.Equal(t, missingID.GetNum(), res[1].GetError().GetPointId().GetNum())
	})

	t.Run("QuerySparseWithMaxSparseDims", func(t *testing.T) {
		name := collectionName + "_sparse"
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			SparseVectorsConfig: qdrant.NewSparseVectorsConfig(map[string]*qdrant.SparseVectorParams{
				"sparse": {},
			}),
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = client.DeleteCollection(ctx, name)
		})

		_, err = client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: name,
			Wait:           &wait,
			Points: []*qdrant.PointStruct{
				{
					Id: qdrant.NewIDNum(1),
					Vectors: qdrant.NewVectorsMap(map[string]*qdrant.Vector{
						"sparse": qdrant.NewVectorSparse([]uint32{1, 2, 3}, []float32{0.1, 0.2, 0.3}),
					}),
				},
			},
		})
		require.NoError(t, err)

		res, err := client.Query(ctx, &qdrant.QueryPoints{
			CollectionName: name,
			Query:          qdrant.NewQuerySparse([]uint32{1, 3}, []float32{1, 2}),
			Using:          qdrant.PtrOf("sparse"),
			Params: &qdrant.SearchParams{
				MaxSparseDims: qdrant.PtrOf(uint64(1)),
			},
		})
		require.NoError(t, err)
		require.Len(t, res, 1)
		// Only the largest query weight (index 3) is used.
		require.InDelta(t, 0.6, res[0].GetScore(), 1e-6)
	})

	t.Run("Facet", func(t *testing.T) {
		res, err := client.Facet(ctx, &qdrant.FacetCounts{
			CollectionName: collectionName,
			Key:            "key",
		})
		require.NoError(t, err)
		require.Empty(t, res)
	})

	t.Run("SearchMatrixPairs", func(t *testing.T) {
		sample := uint64(10)
		limit := uint64(10)
		res, err := client.SearchMatrixPairs(ctx, &qdrant.SearchMatrixPoints{
			CollectionName: collectionName,
			Sample:         &sample,
			Limit:          &limit,
		})
		require.NoError(t, err)
		require.Empty(t, res)
	})

	t.Run("SearchMatrixOffsets", func(t *testing.T) {
		sample := uint64(10)
		limit := uint64(10)
		res, err := client.SearchMatrixOffsets(ctx, &qdrant.SearchMatrixPoints{
			CollectionName: collectionName,
			Sample:         &sample,
			Limit:          &limit,
		})
		require.NoError(t, err)
		require.Empty(t, res)
	})

	t.Run("DeleteVectors", func(t *testing.T) {
		res, err := client.DeleteVectors(ctx, &qdrant.DeletePointVectors{
			CollectionName: collectionName,
			Vectors: &qdrant.VectorsSelector{
				// Delete the default/unnamed vector that we're using
				Names: []string{""},
			},
			PointsSelector: qdrant.NewPointsSelector(testPointID),
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("SetPayload", func(t *testing.T) {
		res, err := client.SetPayload(ctx, &qdrant.SetPayloadPoints{
			CollectionName: collectionName,
			PointsSelector: qdrant.NewPointsSelector(testPointID),
			Payload: qdrant.NewValueMap(map[string]any{
				"key":   "value",
				"key_2": 32,
				"key_3": false,
			}),
			Wait: &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("OverwritePayload", func(t *testing.T) {
		res, err := client.OverwritePayload(ctx, &qdrant.SetPayloadPoints{
			CollectionName: collectionName,
			PointsSelector: qdrant.NewPointsSelector(testPointID),
			Payload: qdrant.NewValueMap(map[string]any{
				"key": 10,
			}),
			Wait: &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("DeletePayload", func(t *testing.T) {
		res, err := client.DeletePayload(ctx, &qdrant.DeletePayloadPoints{
			CollectionName: collectionName,
			PointsSelector: qdrant.NewPointsSelector(testPointID),
			Keys:           []string{"key"},
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("ClearPayload", func(t *testing.T) {
		res, err := client.ClearPayload(ctx, &qdrant.ClearPayloadPoints{
			CollectionName: collectionName,
			Points:         qdrant.NewPointsSelector(testPointID),
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("CreateFieldIndex", func(t *testing.T) {
		res, err := client.CreateFieldIndex(ctx, &qdrant.CreateFieldIndexCollection{
			CollectionName: collectionName,
			FieldName:      "key",
			FieldType:      qdrant.FieldType_FieldTypeKeyword.Enum(),
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("DeleteFieldIndex", func(t *testing.T) {
		res, err := client.DeleteFieldIndex(ctx, &qdrant.DeleteFieldIndexCollection{
			CollectionName: collectionName,
			FieldName:      "key",
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("CreateVectorName", func(t *testing.T) {
		res, err := client.CreateVectorName(ctx, &qdrant.CreateVectorNameRequest{
			CollectionName: collectionName,
			VectorName:     "extra",
			VectorConfig: &qdrant.CreateVectorNameRequest_DenseConfig{
				DenseConfig: &qdrant.DenseVectorCreationConfig{
					Size:     vectorSize,
					Distance: distance,
				},
			},
			Wait: &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("DeleteVectorName", func(t *testing.T) {
		res, err := client.DeleteVectorName(ctx, &qdrant.DeleteVectorNameRequest{
			CollectionName: collectionName,
			VectorName:     "extra",
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("UpdateBatch", func(t *testing.T) {
		ops := []*qdrant.PointsUpdateOperation{
			qdrant.NewPointsUpdateDeletePayload(&qdrant.PointsUpdateOperation_DeletePayload{
				Keys:           []string{"key"},
				PointsSelector: qdrant.NewPointsSelector(testPointID),
			}),
		}
		res, err := client.UpdateBatch(ctx, &qdrant.UpdateBatchPoints{
			CollectionName: collectionName,
			Operations:     ops,
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("DeletePoints", func(t *testing.T) {
		res, err := client.Delete(ctx, &qdrant.DeletePoints{
			CollectionName: collectionName,
			Points:         qdrant.NewPointsSelector(testPointID),
			Wait:           &wait,
		})
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	err = client.DeleteCollection(ctx, collectionName)
	require.NoError(t, err)
}
