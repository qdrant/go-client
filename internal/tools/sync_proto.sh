#!/usr/bin/env bash

set -e

BRANCH=${BRANCH:-"master"}
PROJECT_ROOT="$(pwd)/$(dirname "$0")/../../"

# Set QDRANT_DIR to a local qdrant checkout to sync from it instead of cloning BRANCH.
if [[ -n "${QDRANT_DIR:-}" ]]; then
    PROTO_DIR="$(cd "$QDRANT_DIR" && pwd)/lib/api/src/grpc/proto"
else
    cd $(mktemp -d)

    git clone --sparse --branch $BRANCH --filter=blob:none --depth=1 https://github.com/qdrant/qdrant
    cd qdrant
    git sparse-checkout add lib/api/src/grpc/proto

    PROTO_DIR="$(pwd)/lib/api/src/grpc/proto"
fi

# Ensure current path is project root
cd $PROJECT_ROOT

CLIENT_DIR="internal/proto"

cp $PROTO_DIR/*.proto $CLIENT_DIR/

# Remove internal service proto files and their imports
rm -f $CLIENT_DIR/collections_internal_service.proto
rm -f $CLIENT_DIR/points_internal_service.proto
rm -f $CLIENT_DIR/qdrant_internal_service.proto
rm -f $CLIENT_DIR/raft_service.proto
rm -f $CLIENT_DIR/health_check.proto
rm -f $CLIENT_DIR/shard_snapshots_service.proto
rm -f $CLIENT_DIR/telemetry_internal.proto
rm -f $CLIENT_DIR/storage_read_service.proto
rm -f $CLIENT_DIR/quota_internal.proto
rm -f $CLIENT_DIR/indexing_service.proto
rm -f $CLIENT_DIR/indexing_task_service.proto

if [[ "$OSTYPE" == "darwin"* ]]; then
    sed -i '' '
        /collections_internal_service.proto/d;
        /points_internal_service.proto/d;
        /qdrant_internal_service.proto/d;
        /raft_service.proto/d;
        /health_check.proto/d;
        /shard_snapshots_service.proto/d;
        /telemetry_internal.proto/d;
        /storage_read_service.proto/d;
        /quota_internal.proto/d;
        /indexing_service.proto/d;
        /indexing_task_service.proto/d;
        ' $CLIENT_DIR/qdrant.proto

    # Remove csharp option from proto files
    sed -i '' '/option csharp_namespace = .*/d' $CLIENT_DIR/*.proto
else
    sed -i '
        /collections_internal_service.proto/d;
        /points_internal_service.proto/d;
        /qdrant_internal_service.proto/d;
        /raft_service.proto/d;
        /health_check.proto/d;
        /shard_snapshots_service.proto/d;
        /telemetry_internal.proto/d;
        /storage_read_service.proto/d;
        /quota_internal.proto/d;
        /indexing_service.proto/d;
        /indexing_task_service.proto/d;
        ' $CLIENT_DIR/qdrant.proto

    # Remove csharp option from proto files
    sed -i '/option csharp_namespace = .*/d' $CLIENT_DIR/*.proto
fi

./internal/tools/generate_proto_go.sh
