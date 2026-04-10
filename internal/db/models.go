package db

import "gorm.io/gorm"

type kvNode struct {
	gorm.Model
	Namespace      string `gorm:"not null;index:idx_kv_nodes_namespace_path,unique"`
	Path           string `gorm:"not null;index:idx_kv_nodes_namespace_path,unique"`
	ParentID       *uint  `gorm:"index"`
	Depth          int    `gorm:"not null;index"`
	LatestVersion  uint64 `gorm:"not null;default:0"`
	CurrentVersion uint64 `gorm:"not null;default:0"`
}

func (kvNode) TableName() string { return "kv_nodes" }

type kvNodeVersion struct {
	gorm.Model
	NodeID    uint   `gorm:"not null;index:idx_kv_node_versions_node_version,unique"`
	Version   uint64 `gorm:"not null;index:idx_kv_node_versions_node_version,unique"`
	ValueJSON []byte `gorm:"not null"`
}

func (kvNodeVersion) TableName() string { return "kv_node_versions" }
