package tunnel

import (
	"encoding/binary"
	"testing"
)

func buildFECShardPacket(dataShards, parityShards, shardIndex, dataLen, shardDataLen int, groupID uint32) []byte {
	totalShards := dataShards + parityShards
	packet := make([]byte, 1+FECShardHeaderSize+shardDataLen)
	packet[0] = PacketTypeFECShard
	packet[1] = byte((dataShards << 4) | (parityShards & 0x0F))
	packet[2] = byte(groupID >> 24)
	packet[3] = byte(groupID >> 16)
	packet[4] = byte(groupID >> 8)
	packet[5] = byte(groupID)
	binary.BigEndian.PutUint16(packet[6:8], uint16(shardIndex))
	binary.BigEndian.PutUint16(packet[8:10], uint16(totalShards))
	binary.BigEndian.PutUint16(packet[10:12], uint16(dataLen))
	return packet
}

func TestIsLikelyFECShardPacketValid(t *testing.T) {
	packet := buildFECShardPacket(2, 1, 0, 16, 8, 1)
	if !isLikelyFECShardPacket(packet) {
		t.Fatalf("expected packet to be detected as FEC shard")
	}
}

func TestIsLikelyFECShardPacketInvalidHeader(t *testing.T) {
	packet := buildFECShardPacket(2, 1, 0, 40, 8, 1)
	if isLikelyFECShardPacket(packet) {
		t.Fatalf("expected oversized data length to be rejected")
	}

	packet[0] = PacketTypeData
	if isLikelyFECShardPacket(packet) {
		t.Fatalf("expected non-FEC packet to be rejected")
	}
}
