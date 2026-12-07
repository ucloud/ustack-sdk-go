package models

import (
	"encoding/json"
	"testing"
)

func TestPhysicalDiskSizesLargerThan32BitInteger(t *testing.T) {
	// 使用 Java SDK 报错中的接口容量，验证 32 位整数范围外的值可以正确解析。
	const capacity int64 = 477711302656

	var disk PhysicalDisk
	err := json.Unmarshal([]byte(`{"Size":477711302656,"Partitions":[{"Size":477711302656,"Used":477711302656}]}`), &disk)
	if err != nil {
		t.Fatalf("unmarshal physical disk response: %v", err)
	}
	if disk.Size == nil || *disk.Size != capacity {
		t.Fatalf("disk Size = %v, want %d", disk.Size, capacity)
	}
	if len(disk.Partitions) != 1 {
		t.Fatalf("got %d partitions, want 1", len(disk.Partitions))
	}
	partition := disk.Partitions[0]
	if partition.Size == nil || *partition.Size != capacity {
		t.Fatalf("partition Size = %v, want %d", partition.Size, capacity)
	}
	if partition.Used == nil || *partition.Used != capacity {
		t.Fatalf("partition Used = %v, want %d", partition.Used, capacity)
	}
}
