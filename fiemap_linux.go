//go:build linux

package main

import (
	"syscall"
	"unsafe"
)

// FS_IOC_FIEMAP = _IOWR('f', 11, struct fiemap), struct fiemap is 32 bytes.
// Defined in the kernel's <linux/fs.h> (not <linux/fiemap.h>).
const fsIoCFiemap = 0xc020660b

const fiemapExtentLast = 0x00000001

const fiemapMaxExtents = 1000 // kernel caps a FIEMAP query to 1000 extents

type fiemapHdr struct {
	start         uint64
	length        uint64
	flags         uint32
	mappedExtents uint32
	extentCount   uint32
	reserved      uint32
}

type fiemapExtent struct {
	logical    uint64
	physical   uint64
	length     uint64
	reserved64 [2]uint64
	flags      uint32
	reserved   [3]uint32
}

// buildSparseMapFiemap rebuilds sparseMap from the FS_IOC_FIEMAP ioctl.
// Used as a fallback when lseek(SEEK_HOLE/SEEK_DATA) is not supported by
// the filesystem (e.g. CIFS); llseek returns ENXIO/EIO there.
// Returns true on success (mapReady is set), false on failure.
func buildSparseMapFiemap() bool {
	fd := int(reader.Fd())

	sparseMap = sparseMap[:0]

	lastEnd := int64(0)

	for q := int64(0); q < fileSize; {
		buf := make([]byte, unsafe.Sizeof(fiemapHdr{})+fiemapMaxExtents*unsafe.Sizeof(fiemapExtent{}))
		hdr := (*fiemapHdr)(unsafe.Pointer(&buf[0]))
		hdr.start = uint64(q)
		hdr.length = uint64(fileSize - q)
		hdr.extentCount = fiemapMaxExtents

		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(fsIoCFiemap), uintptr(unsafe.Pointer(hdr)))
		if errno != 0 {
			return false
		}

		exts := unsafe.Slice((*fiemapExtent)(unsafe.Pointer(&buf[unsafe.Sizeof(fiemapHdr{})])), fiemapMaxExtents)

		done := false
		for i := 0; i < int(hdr.mappedExtents); i++ {
			if exts[i].flags&fiemapExtentLast != 0 {
				done = true
			}
			if exts[i].length == 0 {
				continue
			}
			s := int64(exts[i].logical)
			e := s + int64(exts[i].length)
			if s > lastEnd {
				sparseMap = append(sparseMap, Range{lastEnd, s})
			}
			lastEnd = e
		}

		if done {
			break
		}
		if lastEnd <= q {
			break
		}
		q = lastEnd
	}

	if lastEnd < fileSize {
		sparseMap = append(sparseMap, Range{lastEnd, fileSize})
	}

	mapReady = true
	return true
}
