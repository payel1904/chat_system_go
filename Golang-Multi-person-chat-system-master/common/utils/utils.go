package utils

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"redis.demo/common/message"
)

func ReadPkg(conn net.Conn) (mes message.Message, err error) {
	buf := make([]byte, 4096)
	_, err = conn.Read(buf[:4])
	if err != nil {
		return
	}
	// Convert buf[:4] to a uint32
	pkgLen := binary.BigEndian.Uint32(buf[:4])

	// Read message content according to pkgLen
	n, err := conn.Read(buf[:pkgLen])
	if err != nil || n != int(pkgLen) {
		return
	}
	// Unmarshal pkgLen bytes into message.Message
	err = json.Unmarshal(buf[:pkgLen], &mes)
	if err != nil {
		return
	}
	return
}

func WritePkg(conn net.Conn, data []byte) (err error) {
	// First send the message length
	// Convert to byte array
	pkgLen := uint32(len(data))
	// uint32 is 4 bytes, so use a 4-byte array
	var bytes [4]byte
	binary.BigEndian.PutUint32(bytes[:], pkgLen)
	// Send length
	n, err := conn.Write(bytes[:])
	if err != nil {
		return err
	} else if n != 4 {
		return errors.New("WritePkg send byte error")
	}

	// Send message
	_, err = conn.Write(data)
	if err != nil {
		return err
	}
	return
}
