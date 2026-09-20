/*
 *  Copyright (c) 2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package bb

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"unicode/utf8"
)

const (
	packSize                 = math.MaxUint16
	maxChunkSize             = 16 << 20
	maxConsecutiveEmptyReads = 100
)

type Buffer struct {
	buf []byte
	pos int
}

func FromBytes(b []byte) *Buffer {
	if b == nil {
		b = make([]byte, 0, 1024)
	}
	return &Buffer{
		buf: b,
		pos: len(b),
	}
}

func New(size int) *Buffer {
	if size <= 0 {
		size = 1024
	}

	return &Buffer{
		buf: make([]byte, 0, size),
		pos: 0,
	}
}

const maxSize = 100000

func (v *Buffer) Reset() {
	if cap(v.buf) > maxSize {
		v.buf = v.buf[:0:maxSize]
	} else {
		v.buf = v.buf[:0]
	}

	v.pos = 0
}

func (v *Buffer) Bytes() []byte {
	result := make([]byte, len(v.buf[:]))
	copy(result[:], v.buf[:])
	return result
}

func (v *Buffer) String() string {
	return string(v.buf[:])
}

func (v *Buffer) Size() int {
	return len(v.buf)
}

func (v *Buffer) Len() int {
	return len(v.buf) - v.pos
}

func (v *Buffer) Index() int {
	return v.pos
}

func (v *Buffer) Truncate(c int) {
	if c <= 0 {
		return
	}

	n := v.Size() - c
	if n <= 0 {
		v.Reset()
		return
	}

	for i := 0; i < utf8.UTFMax && n > 0 && !utf8.RuneStart(v.buf[n]); i++ {
		n--
	}

	v.buf = v.buf[:n]

	if v.pos > n {
		v.pos = n
	}
}

func (v *Buffer) Write(p []byte) (int, error) {
	pl := len(p)
	if pl == 0 {
		return 0, nil
	}

	bl := len(v.buf) - v.pos
	if bl < pl {
		v.buf = append(v.buf, make([]byte, pl-bl)...)
	}

	copy(v.buf[v.pos:], p)
	v.pos += pl

	return len(p), nil
}

func (v *Buffer) WriteString(s string) (int, error) {
	return v.Write([]byte(s))
}

func (v *Buffer) WriteByte(b byte) error {
	bl := len(v.buf) - v.pos
	if bl < 1 {
		v.buf = append(v.buf, make([]byte, 1)...)
	}

	v.buf[v.pos] = b
	v.pos++

	return nil
}

func (v *Buffer) WriteRune(r rune) (n int, err error) {
	return v.Write(utf8.AppendRune(nil, r))
}

func (v *Buffer) WriteTo(w io.Writer) (n int64, err error) {
	return v.WriteToN(w, packSize)
}

func validateChunkSize(size int) error {
	if size <= 0 {
		return fmt.Errorf("invalid chunk size: %d", size)
	}
	if size > maxChunkSize {
		return fmt.Errorf("chunk size exceeds maximum: %d", size)
	}
	return nil
}

func (v *Buffer) WriteToN(w io.Writer, size int) (n int64, err error) {
	if err := validateChunkSize(size); err != nil {
		return 0, err
	}

	if v.Len() <= 0 {
		return 0, nil
	}

	b := make([]byte, size)

	for {
		rn, re := v.Read(b)
		if rn > 0 {
			wn, we := w.Write(b[:rn])
			if wn > rn || wn <= 0 {
				v.Seek(int64(-rn), SeekCurr) //nolint: errcheck
				err = fmt.Errorf("invalid write result")
				break
			}

			if wn != rn {
				v.Seek(int64(-rn+wn), SeekCurr) //nolint: errcheck
			}

			n += int64(wn)

			if we != nil {
				if !errors.Is(we, io.EOF) {
					err = we
				}
				break
			}
		}

		if re != nil {
			if !errors.Is(re, io.EOF) {
				err = re
			}
			break
		}
	}

	return
}

func (v *Buffer) WriteAt(b []byte, off int64) (int, error) {
	if off < 0 {
		off = 0
	}
	maxInt := int64(^uint(0) >> 1)
	if off > maxInt || int64(len(b)) > maxInt-off {
		return 0, fmt.Errorf("write offset out of range")
	}

	intOff := int(off)
	if add := len(b) + intOff - v.Size(); add > 0 {
		v.buf = append(v.buf, make([]byte, add)...)
	}

	copy(v.buf[intOff:], b)

	return len(b), nil
}

func (v *Buffer) ReadFrom(r io.Reader) (int64, error) {
	return v.ReadFromN(r, packSize)
}

func (v *Buffer) ReadFromN(r io.Reader, size int) (int64, error) {
	if err := validateChunkSize(size); err != nil {
		return 0, err
	}

	return v.readFromN(r, size, -1)
}

// ReadFromLimit appends at most limit bytes from r. A zero limit performs no read.
func (v *Buffer) ReadFromLimit(r io.Reader, limit int64) (int64, error) {
	if limit < 0 {
		return 0, fmt.Errorf("invalid read limit: %d", limit)
	}

	return v.readFromN(r, packSize, limit)
}

func (v *Buffer) readFromN(r io.Reader, size int, limit int64) (int64, error) {
	if limit == 0 {
		return 0, nil
	}

	n := int64(0)
	b := make([]byte, size)
	emptyReads := 0

	for {
		readBuffer := b
		if limit > 0 {
			remaining := limit - n
			if remaining < int64(len(readBuffer)) {
				readBuffer = readBuffer[:int(remaining)]
			}
		}

		m, err := r.Read(readBuffer)
		if m < 0 {
			return n, fmt.Errorf("negative read bytes")
		}
		if m > len(readBuffer) {
			return n, fmt.Errorf("reader returned invalid byte count")
		}

		if m > 0 {
			emptyReads = 0
			n += int64(m)
			v.buf = append(v.buf, readBuffer[:m]...)
		} else if err == nil {
			emptyReads++
			if emptyReads >= maxConsecutiveEmptyReads {
				return n, io.ErrNoProgress
			}
		}

		if err != nil {
			if errors.Is(err, io.EOF) {
				return n, nil
			}
			return n, err
		}
		if limit > 0 && n >= limit {
			return n, nil
		}
	}
}

func (v *Buffer) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, fmt.Errorf("got zero buffer")
	}

	if v.Len() == 0 {
		return 0, io.EOF
	}

	n := copy(p[:], v.buf[v.pos:])
	v.pos += n
	return n, nil
}

func (v *Buffer) ReadAt(p []byte, off int64) (int, error) {
	maxInt := int64(^uint(0) >> 1)
	if off < 0 || off > maxInt || off >= int64(v.Size()) {
		if len(p) == 0 && off == int64(v.Size()) {
			return 0, nil
		}
		return 0, io.EOF
	}
	if len(p) == 0 {
		return 0, nil
	}

	n := copy(p, v.buf[int(off):])
	if n < len(p) {
		return n, io.EOF
	}

	return n, nil
}

func (v *Buffer) Discard(n int) int {
	if n <= 0 {
		return 0
	}

	cp := v.pos
	v.Seek(int64(n), SeekCurr) //nolint: errcheck
	np := v.pos

	cp = cp - np
	if cp < 0 {
		cp *= -1
	}

	return cp
}

func (v *Buffer) Resume(n int) int {
	if n <= 0 {
		return 0
	}

	cp := v.pos
	v.Seek(-int64(n), SeekCurr) //nolint: errcheck
	np := v.pos

	cp = cp - np
	if cp < 0 {
		cp *= -1
	}

	return cp
}

func (v *Buffer) Next(n int) []byte {
	if n <= 0 {
		return nil
	}

	m := v.Len()
	if m == 0 {
		return nil
	}

	if n > m {
		n = m
	}

	b := make([]byte, n)
	v.pos += copy(b[:], v.buf[v.pos:])

	return b
}

func (v *Buffer) ReadByte() (byte, error) {
	if v.Len() == 0 {
		return 0, io.EOF
	}

	b := v.buf[v.pos]
	v.pos++

	return b, nil
}

func (v *Buffer) UnreadByte() error {
	if v.pos <= 0 {
		return fmt.Errorf("at beginning")
	}

	v.pos--

	return nil
}

func (v *Buffer) ReadRune() (rune, int, error) {
	if v.Len() == 0 {
		return 0, 0, io.EOF
	}

	r, n := utf8.DecodeRune(v.buf[v.pos:])
	v.pos += n

	return r, n, nil
}

func (v *Buffer) UnreadRune() error {
	if v.pos <= 0 {
		return fmt.Errorf("at beginning")
	}

	n := v.pos

	for i := 1; i <= 4 && n-i >= 0; i++ {
		off := n - i

		if utf8.RuneStart(v.buf[off]) {
			v.pos = off
			break
		}
	}

	return nil
}

func (v *Buffer) ReadBytes(delim byte) ([]byte, error) {
	if v.Len() == 0 {
		return nil, io.EOF
	}

	i := bytes.IndexByte(v.buf[v.pos:], delim)
	end := v.pos + i + 1
	if i < 0 {
		end = v.Size()
	}

	b := v.buf[v.pos:end]
	v.pos = end

	return b, nil
}

func (v *Buffer) ReadNextBytes(delim []byte) ([]byte, error) {
	if len(delim) == 0 {
		return nil, fmt.Errorf("empty delimiter")
	}
	if v.Len() == 0 {
		return nil, io.EOF
	}

	i := bytes.Index(v.buf[v.pos:], delim)
	end := v.pos + i + len(delim)

	if i < 0 {
		end = v.Size()
	}

	b := v.buf[v.pos:end]
	v.pos = end

	return b, nil
}

func (v *Buffer) NextField(sep string) (field []byte, err error) {
	if sep == "" {
		return nil, fmt.Errorf("empty separator")
	}
	if v.Len() == 0 {
		return nil, io.EOF
	}

	i := bytes.Index(v.buf[v.pos:], []byte(sep))
	if i < 0 {
		i = v.Size()
	}

	end := v.pos + i
	if end > v.Size() {
		end = v.Size()
	}

	field = v.buf[v.pos:end]
	v.pos = end + len(sep)

	if v.pos > v.Size() {
		v.pos = v.Size()
	}

	return
}

func (v *Buffer) ReadString(delim byte) (string, error) {
	b, err := v.ReadBytes(delim)
	if err != nil {
		return "", err
	}

	return string(b), nil
}

func (v *Buffer) ReadNextString(delim string) (string, error) {
	b, err := v.ReadNextBytes([]byte(delim))
	if err != nil {
		return "", err
	}

	return string(b), nil
}

const (
	SeekStart int = io.SeekStart
	SeekCurr  int = io.SeekCurrent
	SeekEnd   int = io.SeekEnd
)

func (v *Buffer) Seek(offset int64, whence int) (int64, error) {
	size := v.Size()
	switch whence {
	case SeekStart:
		if offset <= 0 {
			v.pos = 0
		} else if offset >= int64(size) {
			v.pos = size
		} else {
			v.pos = int(offset)
		}
	case SeekCurr:
		if offset <= -int64(v.pos) {
			v.pos = 0
		} else if offset >= int64(size-v.pos) {
			v.pos = size
		} else {
			v.pos += int(offset)
		}
	case SeekEnd:
		if offset <= -int64(size) {
			v.pos = 0
		} else if offset >= 0 {
			v.pos = size
		} else {
			v.pos = size + int(offset)
		}
	default:
		return 0, fmt.Errorf("invalid whence")
	}

	return int64(v.pos), nil
}

func (v *Buffer) Fork(offset, length int) *Buffer {
	bl := len(v.buf)

	if offset < 0 || length < 0 || offset > bl {
		return New(0)
	}

	if length > bl-offset {
		length = bl - offset
	}

	nb := &Buffer{
		buf: make([]byte, length),
		pos: 0,
	}

	copy(nb.buf, v.buf[offset:offset+length])

	return nb
}

var crc32q = crc32.MakeTable(0xD5828281)

func (v *Buffer) Checksum(offset, length int) uint32 {
	bl := len(v.buf)

	if offset < 0 || length < 0 || bl < offset {
		return 0
	}

	if length > bl-offset {
		length = bl - offset
	}

	return crc32.Checksum(v.buf[offset:offset+length], crc32q)
}
