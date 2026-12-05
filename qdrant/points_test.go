package qdrant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/qdrant/go-client/qdrant"
)

func TestVectorOutputGetMultiVectorLegacy(t *testing.T) {
	t.Run("valid divisible data", func(t *testing.T) {
		v := &qdrant.VectorOutput{
			Data:         []float32{1, 2, 3, 4, 5, 6},
			VectorsCount: qdrant.PtrOf(uint32(2)),
		}
		got := v.GetMultiVector()
		require.NotNil(t, got)
		require.Equal(t, []*qdrant.DenseVector{
			{Data: []float32{1, 2, 3}},
			{Data: []float32{4, 5, 6}},
		}, got.GetVectors())
	})

	t.Run("non-divisible data returns nil", func(t *testing.T) {
		v := &qdrant.VectorOutput{
			Data:         []float32{1, 2, 3, 4, 5},
			VectorsCount: qdrant.PtrOf(uint32(2)),
		}
		require.Nil(t, v.GetMultiVector())
	})

	t.Run("zero vectors count returns nil", func(t *testing.T) {
		v := &qdrant.VectorOutput{
			Data:         []float32{1, 2, 3, 4},
			VectorsCount: qdrant.PtrOf(uint32(0)),
		}
		require.Nil(t, v.GetMultiVector())
	})
}
