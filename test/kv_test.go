package test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/mamamiyear/treestore/pkg/kv"
	"github.com/mamamiyear/treestore/pkg/kv/types"
)

func TestSQLiteStore(t *testing.T) {
	dbPath := "./test.db"
	defer os.Remove(dbPath)

	store, err := kv.NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	ctx := context.Background()

	key := "part1.part2.part3"

	type payload struct {
		A int    `json:"a"`
		B string `json:"b"`
	}

	v1, err := store.Put(ctx, key, payload{A: 1, B: "v1"})
	if err != nil {
		t.Fatalf("Failed to put v1: %v", err)
	}
	if v1 != 1 {
		t.Fatalf("Expected version 1, got %d", v1)
	}

	_, _, err = store.Get(ctx, key)
	if err != types.ErrNoCurrentVersion {
		t.Fatalf("Expected ErrNoCurrentVersion, got %v", err)
	}

	if err := store.SetCurrentVersion(ctx, key, 1); err != nil {
		t.Fatalf("Failed to set current version: %v", err)
	}

	raw, cur, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("Failed to get current: %v", err)
	}
	if cur != 1 {
		t.Fatalf("Expected current version 1, got %d", cur)
	}

	var got payload
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	if got.A != 1 || got.B != "v1" {
		t.Fatalf("Unexpected payload: %+v", got)
	}

	v2, err := store.Put(ctx, key, payload{A: 2, B: "v2"})
	if err != nil {
		t.Fatalf("Failed to put v2: %v", err)
	}
	if v2 != 2 {
		t.Fatalf("Expected version 2, got %d", v2)
	}

	raw, cur, err = store.Get(ctx, key)
	if err != nil {
		t.Fatalf("Failed to get current after v2: %v", err)
	}
	if cur != 1 {
		t.Fatalf("Expected current version still 1, got %d", cur)
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	if got.A != 1 || got.B != "v1" {
		t.Fatalf("Unexpected payload after v2: %+v", got)
	}

	if err := store.SetCurrentVersion(ctx, key, 2); err != nil {
		t.Fatalf("Failed to set current version to 2: %v", err)
	}

	raw, cur, err = store.Get(ctx, key)
	if err != nil {
		t.Fatalf("Failed to get current after switch: %v", err)
	}
	if cur != 2 {
		t.Fatalf("Expected current version 2, got %d", cur)
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	if got.A != 2 || got.B != "v2" {
		t.Fatalf("Unexpected payload after switch: %+v", got)
	}

	versions, err := store.ListVersions(ctx, key)
	if err != nil {
		t.Fatalf("Failed to list versions: %v", err)
	}
	if len(versions) != 2 || versions[0].Version != 1 || versions[1].Version != 2 {
		t.Fatalf("Unexpected versions: %+v", versions)
	}

	raw, err = store.GetVersion(ctx, key, 1)
	if err != nil {
		t.Fatalf("Failed to get v1: %v", err)
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}
	if got.A != 1 || got.B != "v1" {
		t.Fatalf("Unexpected v1 payload: %+v", got)
	}
	children, err := store.ListChildren(ctx, "part1.part2")
	if err != nil {
		t.Fatalf("Failed to list children: %v", err)
	}
	if len(children) != 1 || children[0].Key != key || children[0].Name != "part3" {
		t.Fatalf("Unexpected children: %+v", children)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Failed to delete node: %v", err)
	}

	_, _, err = store.Get(ctx, key)
	if err != types.ErrNodeNotFound {
		t.Fatalf("Expected ErrNodeNotFound after delete, got %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Failed to close store: %v", err)
	}

	_, err = store.Put(ctx, key, payload{A: 3, B: "v3"})
	if err != types.ErrStoreClosed {
		t.Fatalf("Expected ErrStoreClosed, got %v", err)
	}

	_, _, err = store.Get(ctx, key)
	if err != types.ErrStoreClosed {
		t.Fatalf("Expected ErrStoreClosed, got %v", err)
	}

	err = store.Delete(ctx, key)
	if err != types.ErrStoreClosed {
		t.Fatalf("Expected ErrStoreClosed, got %v", err)
	}
}
