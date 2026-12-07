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

func TestOtherCapacityFieldsLargerThan32BitInteger(t *testing.T) {
	// 验证其他服务端 64 位容量字段可以解析超出 32 位整数范围的值。
	const capacity int64 = 477711302656

	var osd OSDStat
	if err := json.Unmarshal([]byte(`{"Size":477711302656,"Used":477711302656}`), &osd); err != nil {
		t.Fatalf("unmarshal OSD response: %v", err)
	}
	if osd.Size == nil || *osd.Size != capacity || osd.Used == nil || *osd.Used != capacity {
		t.Fatalf("OSD capacities = (%v, %v), want (%d, %d)", osd.Size, osd.Used, capacity, capacity)
	}

	var logicalVolume LogicalVolume
	if err := json.Unmarshal([]byte(`{"LVMSize":477711302656}`), &logicalVolume); err != nil {
		t.Fatalf("unmarshal logical volume response: %v", err)
	}
	if logicalVolume.LVMSize == nil || *logicalVolume.LVMSize != capacity {
		t.Fatalf("logical volume size = %v, want %d", logicalVolume.LVMSize, capacity)
	}

	var file FileInfo
	if err := json.Unmarshal([]byte(`{"Size":477711302656}`), &file); err != nil {
		t.Fatalf("unmarshal file response: %v", err)
	}
	if file.Size == nil || *file.Size != capacity {
		t.Fatalf("file size = %v, want %d", file.Size, capacity)
	}

	var location Location
	if err := json.Unmarshal([]byte(`{"Size":477711302656}`), &location); err != nil {
		t.Fatalf("unmarshal disk location response: %v", err)
	}
	if location.Size == nil || *location.Size != capacity {
		t.Fatalf("location size = %v, want %d", location.Size, capacity)
	}
}

func TestLargeImageAndBackupFileSizes(t *testing.T) {
	// ISO 镜像和备份文件大小均使用 int64 字节数，验证超过 2 GiB 的响应值。
	const fileSize int64 = 5368709120

	var media OSMediaInfoV2
	if err := json.Unmarshal([]byte(`{"FileSize":5368709120}`), &media); err != nil {
		t.Fatalf("unmarshal OS media response: %v", err)
	}
	if media.FileSize == nil || *media.FileSize != fileSize {
		t.Fatalf("OS media file size = %v, want %d", media.FileSize, fileSize)
	}

	var backup DBSBackupInfo
	if err := json.Unmarshal([]byte(`{"Size":5368709120}`), &backup); err != nil {
		t.Fatalf("unmarshal backup response: %v", err)
	}
	if backup.Size == nil || *backup.Size != fileSize {
		t.Fatalf("backup size = %v, want %d", backup.Size, fileSize)
	}
}
