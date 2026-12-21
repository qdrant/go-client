package qdrant

import (
	"context"
)

// Creates a snapshot of a specific collection.
// Snapshots are read-only copies of the collection data, which can be used for backup and restore purposes.
// The collection stays usable while the snapshot is created.
//
// Parameters:
//   - ctx: The context for the request
//   - request: The collection to snapshot. By default the call waits until the snapshot is created;
//     set Wait to false to create it in the background.
//
// Returns:
//   - *SnapshotDescription: Description of the created snapshot. Nil if Wait is false.
//   - error: Any error encountered during the snapshot creation
func (c *Client) CreateSnapshot(ctx context.Context, request *CreateSnapshotRequest) (*SnapshotDescription, error) {
	resp, err := c.GetSnapshotsClient().Create(ctx, request)
	if err != nil {
		return nil, newQdrantErr(err, "CreateSnapshot", request.GetCollectionName())
	}
	return resp.GetSnapshotDescription(), nil
}

// Retrieves a list of all snapshots for a specific collection.
//
// Parameters:
//   - ctx: The context for the request
//   - collection: The name of the collection to list snapshots for
//
// Returns:
//   - []*SnapshotDescription: A slice of snapshot descriptions
//   - error: Any error encountered while listing snapshots
func (c *Client) ListSnapshots(ctx context.Context, collection string) ([]*SnapshotDescription, error) {
	resp, err := c.GetSnapshotsClient().List(ctx, &ListSnapshotsRequest{
		CollectionName: collection,
	})
	if err != nil {
		return nil, newQdrantErr(err, "ListSnapshots")
	}
	return resp.GetSnapshotDescriptions(), nil
}

// Removes a specific snapshot of a collection.
//
// Parameters:
//   - ctx: The context for the request
//   - request: The collection and the name of the snapshot to delete. By default the call waits
//     until the snapshot is deleted; set Wait to false to delete it in the background.
//
// Returns:
//   - error: Any error encountered while deleting the snapshot
func (c *Client) DeleteSnapshot(ctx context.Context, request *DeleteSnapshotRequest) error {
	_, err := c.GetSnapshotsClient().Delete(ctx, request)
	if err != nil {
		return newQdrantErr(err, "DeleteSnapshot", request.GetCollectionName())
	}
	return nil
}

// Creates a snapshot of the entire storage, including all collections.
// This operation is useful for creating full backups of the Qdrant instance.
//
// Parameters:
//   - ctx: The context for the request
//   - request: Options of the snapshot. By default the call waits until the snapshot is created;
//     set Wait to false to create it in the background.
//
// Returns:
//   - *SnapshotDescription: Description of the created full snapshot. Nil if Wait is false.
//   - error: Any error encountered during the full snapshot creation
func (c *Client) CreateFullSnapshot(
	ctx context.Context,
	request *CreateFullSnapshotRequest,
) (*SnapshotDescription, error) {
	resp, err := c.GetSnapshotsClient().CreateFull(ctx, request)
	if err != nil {
		return nil, newQdrantErr(err, "CreateFullSnapshot")
	}
	return resp.GetSnapshotDescription(), nil
}

// ListFullSnapshots retrieves a list of all full snapshots of the storage.
//
// Parameters:
//   - ctx: The context for the request
//
// Returns:
//   - []*SnapshotDescription: A slice of full snapshot descriptions
//   - error: Any error encountered while listing full snapshots
func (c *Client) ListFullSnapshots(ctx context.Context) ([]*SnapshotDescription, error) {
	resp, err := c.GetSnapshotsClient().ListFull(ctx, &ListFullSnapshotsRequest{})
	if err != nil {
		return nil, newQdrantErr(err, "ListFullSnapshots")
	}
	return resp.GetSnapshotDescriptions(), nil
}

// Removes a specific full snapshot of the storage.
//
// Parameters:
//   - ctx: The context for the request
//   - request: The name of the full snapshot to delete. By default the call waits until the
//     snapshot is deleted; set Wait to false to delete it in the background.
//
// Returns:
//   - error: Any error encountered while deleting the full snapshot
func (c *Client) DeleteFullSnapshot(ctx context.Context, request *DeleteFullSnapshotRequest) error {
	_, err := c.GetSnapshotsClient().DeleteFull(ctx, request)
	if err != nil {
		return newQdrantErr(err, "DeleteFullSnapshot")
	}
	return nil
}
