package kaleido

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Java's StreamProxy is a thin emulation of C FILE* built on RandomAccessFile.
// The Go port keeps the same surface but uses os.File, and implements the
// fopen(3) mode strings properly (the Java version only accepted the
// RandomAccessFile subset "r"/"rw"/"rws"/"rwd").
const (
	TYPE_FILE   = 0
	TYPE_STDOUT = 1
	TYPE_STDIN  = 2
	TYPE_STDERR = 3
)

type StreamProxy struct {
	// `type' is a Go keyword, so Java's field is renamed with a trailing
	// underscore (this is the one deliberate field rename in the port).
	type_ int
	isOK  bool

	_file *os.File
	buf   *bufio.Reader
	eof   bool
}

func newStreamProxy() *StreamProxy {
	return &StreamProxy{type_: TYPE_FILE}
}

// OpenStreamProxy is the Go form of `new StreamProxy(path, modeStr)`.
func openStreamProxy(path string, modeStr string) *StreamProxy {
	s := &StreamProxy{type_: TYPE_FILE}
	flags, ok := parseMode(modeStr)
	if !ok {
		return s
	}
	f, err := os.OpenFile(path, flags, 0666)
	if err == nil {
		s._file = f
		s.isOK = true
	}
	return s
}

func parseMode(mode string) (int, bool) {
	plus := strings.IndexByte(mode, '+') >= 0
	switch {
	case len(mode) == 0:
		return 0, false
	case mode[0] == 'r':
		if plus {
			return os.O_RDWR, true
		}
		return os.O_RDONLY, true
	case mode[0] == 'w':
		if plus {
			return os.O_RDWR | os.O_CREATE | os.O_TRUNC, true
		}
		return os.O_WRONLY | os.O_CREATE | os.O_TRUNC, true
	case mode[0] == 'a':
		if plus {
			return os.O_RDWR | os.O_CREATE | os.O_APPEND, true
		}
		return os.O_WRONLY | os.O_CREATE | os.O_APPEND, true
	}
	return 0, false
}

func (s *StreamProxy) Flush() {
	if s._file != nil {
		s._file.Sync()
	}
}

func (s *StreamProxy) Close() {
	if s._file != nil {
		s._file.Close()
		s._file = nil
	}
}

func (s *StreamProxy) Write(buffer []byte, offset int, count int) {
	switch s.type_ {
	case TYPE_STDOUT:
		os.Stdout.Write(buffer[offset : offset+count])
	case TYPE_STDERR:
		os.Stderr.Write(buffer[offset : offset+count])
	case TYPE_FILE:
		if s._file != nil {
			s._file.Write(buffer[offset : offset+count])
		}
	}
}

func (s *StreamProxy) Read(buffer []byte, offset int, count int) int {
	switch s.type_ {
	case TYPE_STDIN:
		if s.buf == nil {
			s.buf = bufio.NewReader(os.Stdin)
		}
		n, err := s.buf.Read(buffer[offset : offset+count])
		if err == io.EOF {
			s.eof = true
		}
		return n
	case TYPE_FILE:
		if s._file != nil {
			n, err := s._file.Read(buffer[offset : offset+count])
			if err == io.EOF {
				s.eof = true
			}
			return n
		}
	}
	return 0
}

func (s *StreamProxy) seek(offset int64, origin int) int {
	if s.type_ != TYPE_FILE || s._file == nil {
		return 0
	}
	// The Java original had SEEK_CUR twice and left SEEK_SET unhandled, so
	// io.seek never worked; implemented here as in fseek(3).
	var pos int64
	switch origin {
	case SEEK_SET:
		pos = offset
	case SEEK_CUR:
		cur, err := s._file.Seek(0, io.SeekCurrent)
		if err != nil {
			return -1
		}
		pos = cur + offset
	case SEEK_END:
		end, err := s._file.Seek(0, io.SeekEnd)
		if err != nil {
			return -1
		}
		pos = end + offset
	default:
		return -1
	}
	if _, err := s._file.Seek(pos, io.SeekStart); err != nil {
		return -1
	}
	s.eof = false
	return 0
}

func (s *StreamProxy) readByte() int {
	switch s.type_ {
	case TYPE_STDIN:
		if s.buf == nil {
			s.buf = bufio.NewReader(os.Stdin)
		}
		b, err := s.buf.ReadByte()
		if err != nil {
			s.eof = true
			return EOF
		}
		return int(b)
	case TYPE_FILE:
		if s._file != nil {
			var one [1]byte
			n, err := s._file.Read(one[:])
			if n == 0 || err != nil {
				s.eof = true
				return EOF
			}
			return int(one[0])
		}
	}
	return EOF
}

func (s *StreamProxy) ungetc(c int) {
	if s.type_ == TYPE_FILE && s._file != nil {
		pos, err := s._file.Seek(0, io.SeekCurrent)
		if err == nil && pos > 0 {
			s._file.Seek(pos-1, io.SeekStart)
			s.eof = false
		}
		return
	}
	if s.type_ == TYPE_STDIN && s.buf != nil {
		s.buf.UnreadByte()
	}
}

func (s *StreamProxy) getPosition() int64 {
	if s.type_ == TYPE_FILE && s._file != nil {
		pos, err := s._file.Seek(0, io.SeekCurrent)
		if err == nil {
			return pos
		}
	}
	return 0
}

func (s *StreamProxy) isEof() bool {
	if s.type_ == TYPE_FILE && s._file != nil {
		pos, err := s._file.Seek(0, io.SeekCurrent)
		if err != nil {
			return true
		}
		st, err := s._file.Stat()
		if err != nil {
			return true
		}
		return pos >= st.Size()
	}
	return s.eof
}

//--------------------------------------

func StreamProxyTmpfile() *StreamProxy {
	s := newStreamProxy()
	f, err := os.CreateTemp("", "kaleido*.tmp")
	if err == nil {
		s._file = f
		s.isOK = true
		// a tmpfile lives until it is closed
		os.Remove(f.Name())
	}
	return s
}

func StreamProxyOpenStandardOutput() *StreamProxy {
	return &StreamProxy{type_: TYPE_STDOUT, isOK: true}
}

func StreamProxyOpenStandardInput() *StreamProxy {
	return &StreamProxy{type_: TYPE_STDIN, isOK: true}
}

func StreamProxyOpenStandardError() *StreamProxy {
	return &StreamProxy{type_: TYPE_STDERR, isOK: true}
}

func StreamProxyGetCurrentDirectory() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

func StreamProxyDelete(path string) {
	os.Remove(path)
}

func StreamProxyMove(path1 string, path2 string) {
	os.Rename(path1, path2)
}

func StreamProxyGetTempFileName() string {
	f, err := os.CreateTemp("", "abc*.tmp")
	if err != nil {
		return ""
	}
	name := f.Name()
	f.Close()
	return name
}

var sharedStdinReader *bufio.Reader

func StreamProxyReadLine() string {
	if sharedStdinReader == nil {
		sharedStdinReader = bufio.NewReader(os.Stdin)
	}
	line, err := sharedStdinReader.ReadString('\n')
	if err != nil && line == "" {
		return ""
	}
	return strings.TrimRight(line, "\r\n")
}

func StreamProxyWrite(str string) {
	fmt.Print(str)
}

func StreamProxyWriteLine() {
	fmt.Print("\n")
}

func StreamProxyErrorWrite(str string) {
	fmt.Fprint(os.Stderr, str)
}
