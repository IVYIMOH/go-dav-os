func ClusterTosectorPure(cluster uint16, dataStart uint32, secPerClust uint8) uint32 {
	if cluster < 2 {
		return 0
	}
	return dataStart + uint32(cluster-2)*uint32(secPerClust)
}


func ParseFileName(raw []byte) string {
	if len(raw) < 11 || raw[0] == 0x00 || raw[0] == 0xE5 {
		return ""
	}
	// Extract Base (8 chars)
	base := ""
	for i := 0; i < 8; i++ {
		if raw[i] != ' ' {
			base += string(raw[i])
		}
	}
	// Extract Extension (3 chars)
	ext := ""
	for i := 8; i < 11; i++ {
		if raw[i] != ' ' {
			ext += string(raw[i])
		}
	}
	if ext != "" {
		return base + "." + ext
	}
	return base
}

func readU32(buf []byte, off int) uint32 {
	return uint32(buf[off]) | uint32(buf[off+1])<<8 | uint32(buf[off+2])<<16 | uint32(buf[off+3])<<24
}

func writeU32(buf []byte, off int, val uint32) {
	buf[off] = byte(val)
	buf[off+1] = byte(val >> 8)
	buf[off+2] = byte(val >> 16)
	buf[off+3] = byte(val >> 24)
}