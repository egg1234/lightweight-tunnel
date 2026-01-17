package tunnel

import "testing"

func buildFECShardPacket(dataShards, parityShards, shardIndex, dataLen, shardDataLen int) []byte {
	totalShards := dataShards + parityShards
	packet := make([]byte, 1+FECShardHeaderSize+shardDataLen)
	packet[0] = PacketTypeFECShard
	packet[1] = byte((dataShards << 4) | (parityShards & 0x0F))
	packet[2] = 0
	packet[3] = 0
	packet[4] = 0
	packet[5] = 1
	packet[6] = byte(shardIndex >> 8)
	packet[7] = byte(shardIndex)
	packet[8] = byte(totalShards >> 8)
	packet[9] = byte(totalShards)
	packet[10] = byte(dataLen >> 8)
	packet[11] = byte(dataLen)
	return packet
}

func TestIsLikelyFECShardPacketValid(t *testing.T) {
	packet := buildFECShardPacket(2, 1, 0, 16, 8)
	if !isLikelyFECShardPacket(packet) {
		t.Fatalf("expected packet to be detected as FEC shard")
	}
}

func TestIsLikelyFECShardPacketInvalidHeader(t *testing.T) {
	packet := buildFECShardPacket(2, 1, 0, 40, 8)
	if isLikelyFECShardPacket(packet) {
		t.Fatalf("expected oversized data length to be rejected")
	}

	packet[0] = PacketTypeData
	if isLikelyFECShardPacket(packet) {
		t.Fatalf("expected non-FEC packet to be rejected")
	}
}
