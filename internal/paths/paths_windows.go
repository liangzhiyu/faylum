package paths

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Known Folder API respects folder redirection, including OneDrive Documents.
type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

func knownFolder(id guid) (string, error) {
	shell := syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
	free := syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")
	var ptr *uint16
	hr, _, _ := shell.Call(uintptr(unsafe.Pointer(&id)), 0, 0, uintptr(unsafe.Pointer(&ptr)))
	if int32(hr) < 0 {
		return "", fmt.Errorf("Known Folder lookup failed: %x", hr)
	}
	defer free.Call(uintptr(unsafe.Pointer(ptr)))
	data := unsafe.Slice(ptr, 32768)
	n := 0
	for n < len(data) && data[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(data[:n]), nil
}
func documentsBase() (string, error) {
	return knownFolder(guid{0xFDD39AD0, 0x238F, 0x46AF, [8]byte{0xAD, 0xB4, 0x6C, 0x85, 0x48, 0x03, 0x69, 0xC7}})
}
func stateBase() (string, error) {
	return knownFolder(guid{0xF1B32785, 0x6FBA, 0x4FCF, [8]byte{0x9D, 0x55, 0x7B, 0x8E, 0x7F, 0x15, 0x70, 0x91}})
}
