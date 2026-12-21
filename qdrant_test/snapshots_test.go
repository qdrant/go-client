package qdrant_test

import (
	"context"
	"testing"
	"time"

	"github.com/qdrant/go-client/qdrant"
	"github.com/stretchr/testify/require"
)

func TestSnapshotsClient(t *testing.T) {
	collectionName := t.Name()
	apiKey := "<SNAPSHOTS_TEST>"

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
			Size:     4,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	require.NoError(t, err)

	t.Run("CreateSnapshot", func(t *testing.T) {
		snapshot, err := client.CreateSnapshot(ctx, &qdrant.CreateSnapshotRequest{
			CollectionName: collectionName,
		})
		require.NoError(t, err)
		require.NotNil(t, snapshot)
	})

	t.Run("ListSnapshots", func(t *testing.T) {
		snapshots, err := client.ListSnapshots(ctx, collectionName)
		require.NoError(t, err)
		require.NotEmpty(t, snapshots)
	})

	t.Run("DeleteSnapshot", func(t *testing.T) {
		snapshots, err := client.ListSnapshots(ctx, collectionName)
		require.NoError(t, err)
		require.NotEmpty(t, snapshots)

		err = client.DeleteSnapshot(ctx, &qdrant.DeleteSnapshotRequest{
			CollectionName: collectionName,
			SnapshotName:   snapshots[0].GetName(),
		})
		require.NoError(t, err)
	})

	t.Run("CreateAndDeleteSnapshotNoWait", func(t *testing.T) {
		snapshot, err := client.CreateSnapshot(ctx, &qdrant.CreateSnapshotRequest{
			CollectionName: collectionName,
			Wait:           qdrant.PtrOf(false),
		})
		require.NoError(t, err)
		// Without waiting, the response has no snapshot description.
		require.Nil(t, snapshot)

		var snapshots []*qdrant.SnapshotDescription
		require.Eventually(t, func() bool {
			snapshots, err = client.ListSnapshots(ctx, collectionName)
			return err == nil && len(snapshots) > 0
		}, 10*time.Second, 100*time.Millisecond)

		err = client.DeleteSnapshot(ctx, &qdrant.DeleteSnapshotRequest{
			CollectionName: collectionName,
			SnapshotName:   snapshots[0].GetName(),
			Wait:           qdrant.PtrOf(false),
		})
		require.NoError(t, err)

		require.Eventually(t, func() bool {
			snapshots, err = client.ListSnapshots(ctx, collectionName)
			return err == nil && len(snapshots) == 0
		}, 10*time.Second, 100*time.Millisecond)
	})

	t.Run("CreateFullSnapshot", func(t *testing.T) {
		snapshot, err := client.CreateFullSnapshot(ctx, &qdrant.CreateFullSnapshotRequest{})
		require.NoError(t, err)
		require.NotNil(t, snapshot)
	})

	t.Run("ListFullSnapshots", func(t *testing.T) {
		snapshots, err := client.ListFullSnapshots(ctx)
		require.NoError(t, err)
		require.NotEmpty(t, snapshots)
	})

	t.Run("DeleteFullSnapshot", func(t *testing.T) {
		snapshots, err := client.ListFullSnapshots(ctx)
		require.NoError(t, err)
		require.NotEmpty(t, snapshots)

		err = client.DeleteFullSnapshot(ctx, &qdrant.DeleteFullSnapshotRequest{
			SnapshotName: snapshots[0].GetName(),
		})
		require.NoError(t, err)
	})

	t.Run("CreateAndDeleteFullSnapshotNoWait", func(t *testing.T) {
		before, err := client.ListFullSnapshots(ctx)
		require.NoError(t, err)

		snapshot, err := client.CreateFullSnapshot(ctx, &qdrant.CreateFullSnapshotRequest{
			Wait: qdrant.PtrOf(false),
		})
		require.NoError(t, err)
		require.Nil(t, snapshot)

		var snapshots []*qdrant.SnapshotDescription
		require.Eventually(t, func() bool {
			snapshots, err = client.ListFullSnapshots(ctx)
			return err == nil && len(snapshots) > len(before)
		}, 10*time.Second, 100*time.Millisecond)

		for _, s := range snapshots {
			err = client.DeleteFullSnapshot(ctx, &qdrant.DeleteFullSnapshotRequest{
				SnapshotName: s.GetName(),
				Wait:         qdrant.PtrOf(false),
			})
			require.NoError(t, err)
		}

		require.Eventually(t, func() bool {
			snapshots, err = client.ListFullSnapshots(ctx)
			return err == nil && len(snapshots) == 0
		}, 10*time.Second, 100*time.Millisecond)
	})

	err = client.DeleteCollection(ctx, collectionName)
	require.NoError(t, err)
}
