package redis

import (
	"github.com/infracost/go-proto/pkg/tree/resource"
	"github.com/infracost/go-proto/pkg/tree/value"
)

type Cluster struct {
	resource.Resource      `tree:"-"`
	NodeType               value.Value[ClusterNodeType] `tree:"node_type"`
	ShardCount             value.Int                    `tree:"shard_count"`
	ReplicaCount           value.Int                    `tree:"replica_count"`
	PersistenceMode        value.String                 `tree:"persistence_mode"`
	AutomatedBackupEnabled value.Bool                   `tree:"automated_backup_enabled"`
}

type ClusterNodeType uint32

const (
	ClusterNodeTypeUnknown ClusterNodeType = iota
	ClusterNodeTypeSharedCoreNano
	ClusterNodeTypeStandardSmall
	ClusterNodeTypeHighmemMedium
	ClusterNodeTypeHighmemXLarge
)
