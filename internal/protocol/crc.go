// Package protocol implements the HONOR/Huawei MBB wire format used by the
// HONOR CHOICE Earbuds X8i over Bluetooth Classic RFCOMM SPP.
package protocol

// CRC16XMODEM computes the CRC-16/XMODEM checksum (polynomial 0x1021, initial
// value 0x0000, no reflection, no final XOR) used by MBB frames.
func CRC16XMODEM(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
