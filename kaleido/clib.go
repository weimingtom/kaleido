package kaleido

import (
	"math"
	"os"
	"strings"
	"unicode"
)

// CharPtr is the Go form of CLib.CharPtr: a C `char *` emulated by a byte
// buffer plus an index. Lua strings are byte strings here, so Java's `char[]`
// becomes `[]byte`.
type CharPtr struct {
	chars []byte
	index int
}

func newCharPtr() *CharPtr {
	return &CharPtr{}
}

// charptr is the Go form of CharPtr.toCharPtr(string): the string plus a
// trailing NUL, exactly like `(str + '\0').toCharArray()`.
func charptr(str string) *CharPtr {
	return &CharPtr{chars: append([]byte(str), 0)}
}

// charptrBytes is the Go form of CharPtr.toCharPtr(char[]).
func charptrBytes(chars []byte) *CharPtr {
	return &CharPtr{chars: chars}
}

// charptrOf builds a pointer into an existing buffer.
func charptrOf(chars []byte, index int) *CharPtr {
	return &CharPtr{chars: chars, index: index}
}

// CharPtr.toCharPtr(String)
func CharPtrToStringPtr(str string) *CharPtr { return charptr(str) }

// CharPtr.toCharPtr(char[])
func CharPtrToBytes(chars []byte) *CharPtr { return charptrBytes(chars) }

func (c *CharPtr) get(offset int) byte { return c.chars[c.index+offset] }

func (c *CharPtr) set(offset int, val byte) { c.chars[c.index+offset] = val }

func (c *CharPtr) inc() { c.index++ }

func (c *CharPtr) dec() { c.index-- }

func (c *CharPtr) next() *CharPtr { return &CharPtr{chars: c.chars, index: c.index + 1} }

func (c *CharPtr) prev() *CharPtr { return &CharPtr{chars: c.chars, index: c.index - 1} }

func (c *CharPtr) add(ofs int) *CharPtr { return &CharPtr{chars: c.chars, index: c.index + ofs} }

func (c *CharPtr) sub(ofs int) *CharPtr { return &CharPtr{chars: c.chars, index: c.index - ofs} }

func charptr_plus(ptr *CharPtr, offset int) *CharPtr {
	return &CharPtr{chars: ptr.chars, index: ptr.index + offset}
}

func charptr_minus(ptr *CharPtr, offset int) *CharPtr {
	return &CharPtr{chars: ptr.chars, index: ptr.index - offset}
}

// CharPtr.minus(CharPtr, CharPtr) -> int
func charptr_minus_ptr(ptr1 *CharPtr, ptr2 *CharPtr) int {
	Assert(ptr1.chars != nil && sameBytes(ptr1.chars, ptr2.chars))
	return ptr1.index - ptr2.index
}

// sameBytes reports whether two byte slices are the same underlying array.
func sameBytes(a, b []byte) bool {
	if len(a) == 0 || len(b) == 0 {
		return len(a) == len(b)
	}
	return &a[0] == &b[0]
}

func charptr_lessThan(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	Assert(sameBytes(ptr1.chars, ptr2.chars))
	return ptr1.index < ptr2.index
}

func charptr_lessEqual(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	Assert(sameBytes(ptr1.chars, ptr2.chars))
	return ptr1.index <= ptr2.index
}

func charptr_greaterThan(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	Assert(sameBytes(ptr1.chars, ptr2.chars))
	return ptr1.index > ptr2.index
}

func charptr_greaterEqual(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	Assert(sameBytes(ptr1.chars, ptr2.chars))
	return ptr1.index >= ptr2.index
}

func charptr_isEqualChar(ptr *CharPtr, ch byte) bool { return ptr.get(0) == ch }

func charptr_isNotEqualChar(ptr *CharPtr, ch byte) bool { return ptr.get(0) != ch }

// CharPtr.isEqual implements Java's `operator ==`, which treats two nil
// pointers as equal.
func charptr_isEqual(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	if ptr1 == nil && ptr2 == nil {
		return true
	}
	if ptr1 == nil || ptr2 == nil {
		return false
	}
	return sameBytes(ptr1.chars, ptr2.chars) && ptr1.index == ptr2.index
}

func charptr_isNotEqual(ptr1 *CharPtr, ptr2 *CharPtr) bool {
	return !charptr_isEqual(ptr1, ptr2)
}

// toString mirrors CharPtr.toString(): the bytes from index up to the first NUL.
func (c *CharPtr) toString() string {
	if c == nil {
		return ""
	}
	var sb strings.Builder
	for i := c.index; i < len(c.chars) && c.chars[i] != 0; i++ {
		sb.WriteByte(c.chars[i])
	}
	return sb.String()
}

// String lets fmt print a CharPtr directly.
func (c *CharPtr) String() string { return c.toString() }

func memcmp(ptr1 *CharPtr, ptr2 *CharPtr, size int) int {
	for i := 0; i < size; i++ {
		if ptr1.get(i) != ptr2.get(i) {
			if ptr1.get(i) < ptr2.get(i) {
				return -1
			}
			return 1
		}
	}
	return 0
}

func memchr(ptr *CharPtr, c byte, count int) *CharPtr {
	for i := 0; i < count; i++ {
		if ptr.get(i) == c {
			return &CharPtr{chars: ptr.chars, index: ptr.index + i}
		}
	}
	return nil
}

func strpbrk(str *CharPtr, charset *CharPtr) *CharPtr {
	for i := 0; str.get(i) != 0; i++ {
		for j := 0; charset.get(j) != 0; j++ {
			if str.get(i) == charset.get(j) {
				return &CharPtr{chars: str.chars, index: str.index + i}
			}
		}
	}
	return nil
}

// strchr finds c in str.
func strchr(str *CharPtr, c byte) *CharPtr {
	for index := str.index; str.chars[index] != 0; index++ {
		if str.chars[index] == c {
			return &CharPtr{chars: str.chars, index: index}
		}
	}
	return nil
}

func strcpy(dst *CharPtr, src *CharPtr) *CharPtr {
	i := 0
	for ; src.get(i) != 0; i++ {
		dst.set(i, src.get(i))
	}
	dst.set(i, 0)
	return dst
}

func strcat(dst *CharPtr, src *CharPtr) *CharPtr {
	dst_index := 0
	for dst.get(dst_index) != 0 {
		dst_index++
	}
	src_index := 0
	for src.get(src_index) != 0 {
		dst.set(dst_index, src.get(src_index))
		dst_index++
		src_index++
	}
	dst.set(dst_index, 0)
	dst_index++
	return dst
}

func strncat(dst *CharPtr, src *CharPtr, count int) *CharPtr {
	dst_index := 0
	for dst.get(dst_index) != 0 {
		dst_index++
	}
	src_index := 0
	for src.get(src_index) != 0 && count > 0 {
		dst.set(dst_index, src.get(src_index))
		dst_index++
		src_index++
		count--
	}
	return dst
}

func strcspn(str *CharPtr, charset *CharPtr) int {
	index := strings.IndexAny(str.toString(), charset.toString())
	if index < 0 {
		index = len(str.toString())
	}
	return index
}

func strncpy(dst *CharPtr, src *CharPtr, length int) *CharPtr {
	index := 0
	for src.get(index) != 0 && index < length {
		dst.set(index, src.get(index))
		index++
	}
	for index < length {
		dst.set(index, 0)
		index++
	}
	return dst
}

func strlen(str *CharPtr) int {
	index := 0
	for str.get(index) != 0 {
		index++
	}
	return index
}

func fmod(a float64, b float64) float64 {
	quotient := float32(math.Floor(a / b))
	return a - float64(quotient)*b
}

func modf(a float64, b []float64) float64 {
	b[0] = math.Floor(a)
	return a - math.Floor(a)
}

func lmod(a float64, b float64) int64 {
	return int64(a) % int64(b)
}

func getc(f *StreamProxy) int {
	return f.readByte()
}

func ungetc(c int, f *StreamProxy) {
	f.ungetc(c)
}

var stdout = StreamProxyOpenStandardOutput()
var stdin = StreamProxyOpenStandardInput()
var stderr = StreamProxyOpenStandardError()

const EOF = -1

func fputs(str *CharPtr, stream *StreamProxy) {
	stream.Write([]byte(str.toString()), 0, len(str.toString()))
}

func feof(s *StreamProxy) int {
	if s.isEof() {
		return 1
	}
	return 0
}

func fread(ptr *CharPtr, size int, num int, stream *StreamProxy) int {
	num_bytes := num * size
	bytes := make([]byte, num_bytes)
	result := stream.Read(bytes, 0, num_bytes)
	for i := 0; i < result; i++ {
		ptr.set(i, bytes[i])
	}
	if size == 0 {
		return 0
	}
	return result / size
}

func fwrite(ptr *CharPtr, size int, num int, stream *StreamProxy) int {
	num_bytes := num * size
	bytes := make([]byte, num_bytes)
	for i := 0; i < num_bytes; i++ {
		bytes[i] = ptr.get(i)
	}
	stream.Write(bytes, 0, num_bytes)
	return num
}

func strcmp(s1 *CharPtr, s2 *CharPtr) int {
	if charptr_isEqual(s1, s2) {
		return 0
	}
	if charptr_isEqual(s1, nil) {
		return -1
	}
	if charptr_isEqual(s2, nil) {
		return 1
	}
	for i := 0; ; i++ {
		if s1.get(i) != s2.get(i) {
			if s1.get(i) < s2.get(i) {
				return -1
			}
			return 1
		}
		if s1.get(i) == 0 {
			return 0
		}
	}
}

func fgets(str *CharPtr, stream *StreamProxy) *CharPtr {
	index := 0
	for {
		c := stream.readByte()
		if c == EOF {
			break
		}
		str.set(index, byte(c))
		if str.get(index) == '\n' {
			break
		}
		if index >= len(str.chars)-1 {
			break
		}
		index++
	}
	if index == 0 {
		return nil
	}
	str.set(index+1, 0)
	return str
}

func frexp(x float64, expptr []int) float64 {
	expptr[0] = int(math.Log2(x)) + 1
	s := x / math.Pow(2, float64(expptr[0]))
	return s
}

func ldexp(x float64, expptr int) float64 {
	return x * math.Pow(2, float64(expptr))
}

func strstr(str *CharPtr, substr *CharPtr) *CharPtr {
	index := strings.Index(str.toString(), substr.toString())
	if index < 0 {
		return nil
	}
	return charptr_plus(str, index)
}

func strrchr(str *CharPtr, ch byte) *CharPtr {
	index := strings.LastIndexByte(str.toString(), ch)
	if index < 0 {
		return nil
	}
	return charptr_plus(str, index)
}

func fopen(filename *CharPtr, mode *CharPtr) *StreamProxy {
	str := filename.toString()
	modeStr := mode.toString()
	result := openStreamProxy(str, modeStr)
	if result.isOK {
		return result
	}
	return nil
}

func freopen(filename *CharPtr, mode *CharPtr, stream *StreamProxy) *StreamProxy {
	stream.Flush()
	stream.Close()
	return fopen(filename, mode)
}

func fflush(stream *StreamProxy) {
	stream.Flush()
}

func ferror(stream *StreamProxy) int {
	return 0
}

func fclose(stream *StreamProxy) int {
	stream.Close()
	return 0
}

func tmpfile() *StreamProxy {
	return StreamProxyTmpfile()
}

func fscanf(f *StreamProxy, format *CharPtr, argp ...interface{}) int {
	str := StreamProxyReadLine()
	return parse_scanf(str, format, argp...)
}

func fseek(f *StreamProxy, offset int64, origin int) int {
	return f.seek(offset, origin)
}

func ftell(f *StreamProxy) int {
	return int(f.getPosition())
}

func clearerr(f *StreamProxy) int {
	return 0
}

func setvbuf(stream *StreamProxy, buffer *CharPtr, mode int, size int) int {
	Assert(false, "setvbuf not implemented yet - mjf")
	return 0
}

func memcpy_char_offset(dst []byte, offset int, src []byte, length int) {
	for i := 0; i < length; i++ {
		dst[offset+i] = src[i]
	}
}

func memcpy_char(dst []byte, src []byte, srcofs int, length int) {
	for i := 0; i < length; i++ {
		dst[i] = src[srcofs+i]
	}
}

func memcpy(ptr1 *CharPtr, ptr2 *CharPtr, size int) {
	for i := 0; i < size; i++ {
		ptr1.set(i, ptr2.get(i))
	}
}

func CLibVOID(f interface{}) interface{} {
	return f
}

const HUGE_VAL = 1.7976931348623157e308
const SHRT_MAX = 32767

const _IONBF = 0
const _IOFBF = 1
const _IOLBF = 2

const SEEK_SET = 0
const SEEK_CUR = 1
const SEEK_END = 2

const EXIT_SUCCESS = 0
const EXIT_FAILURE = 1

// GetUnmanagedSize reports the size of structures as if they were the C
// originals; the garbage collector accounting depends on it.
func GetUnmanagedSize(t *ClassType) int {
	return t.GetUnmanagedSize()
}

//
// ctype emulation
//
// The Java source overloads each predicate for `char` and `int`; Go has no
// overloading, so each takes an `int` (wrap byte arguments with int(...)).
//

func isalpha(c int) bool { return unicode.IsLetter(rune(c)) }

func iscntrl(c int) bool { return unicode.IsControl(rune(c)) }

func isdigit(c int) bool { return unicode.IsDigit(rune(c)) }

func islower(c int) bool { return unicode.IsLower(rune(c)) }

func ispunct(c int) bool { return c != ' ' && !isalnum(c) } // *not* the same as Char.IsPunctuation

func isspace(c int) bool { return c == ' ' || (c >= 0x09 && c <= 0x0D) }

func isupper(c int) bool { return unicode.IsUpper(rune(c)) }

func isalnum(c int) bool { return unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c)) }

func isxdigit(c int) bool {
	return strings.IndexByte("0123456789ABCDEFabcdef", byte(c)) >= 0
}

func isprint(c byte) bool { return c >= ' ' && c <= 127 }

func tolower(c int) int { return int(unicode.ToLower(rune(c))) }

func toupper(c int) int { return int(unicode.ToUpper(rune(c))) }

func strtoul(s *CharPtr, end []*CharPtr, base_ int) int64 {
	end[0] = &CharPtr{chars: s.chars, index: s.index}

	// skip over any leading whitespace
	for end[0].get(0) == ' ' {
		end[0] = end[0].next()
	}

	// ignore any leading 0x
	if end[0].get(0) == '0' && (end[0].get(1) == 'x' || end[0].get(1) == 'X') {
		end[0] = end[0].next().next()
	}

	// do we have a leading + or - sign?
	negate := false
	if end[0].get(0) == '+' {
		end[0] = end[0].next()
	} else if end[0].get(0) == '-' {
		negate = true
		end[0] = end[0].next()
	}

	invalid := false
	had_digits := false
	var result int64
	for {
		ch := int(end[0].get(0))

		this_digit := 0
		if isdigit(ch) {
			this_digit = ch - '0'
		} else if isalpha(ch) {
			this_digit = tolower(ch) - 'a' + 10
		} else {
			break
		}

		if this_digit >= base_ {
			invalid = true
		} else {
			had_digits = true
			result = result*int64(base_) + int64(this_digit)
		}

		end[0] = end[0].next()
	}

	if invalid || !had_digits {
		end[0] = s
		return int64(^uint64(0) >> 1)
	}

	if negate {
		result = -result
	}
	return result
}

func putchar(ch byte) {
	StreamProxyWrite(string([]byte{ch}))
}

func parse_scanf(str string, fmt *CharPtr, argp ...interface{}) int {
	parm_index := 0
	index := 0
	for fmt.get(index) != 0 {
		if fmt.get(index) == '%' {
			index++
			switch fmt.get(index) {
			case 's':
				argp[parm_index] = str
				parm_index++
			case 'c':
				argp[parm_index] = ConvertToChar(str)
				parm_index++
			case 'd':
				argp[parm_index] = ConvertToInt32(str)
				parm_index++
			case 'l', 'f':
				argp[parm_index] = ConvertToDouble(str, nil)
				parm_index++
			}
			index++
		} else {
			index++
		}
	}
	return parm_index
}

func printf(str *CharPtr, argv ...interface{}) {
	printf_tools(str.toString(), argv...)
}

func sprintf(buffer *CharPtr, str *CharPtr, argv ...interface{}) {
	temp := sprintf_tools(str.toString(), argv...)
	strcpy(buffer, charptr(temp))
}

func fprintf(stream *StreamProxy, str *CharPtr, argv ...interface{}) int {
	result := sprintf_tools(str.toString(), argv...)
	bytes := []byte(result)
	stream.Write(bytes, 0, len(bytes))
	return 1
}

func errno() int {
	return -1
}

func strerror(error int) *CharPtr {
	return charptr(sprintf_tools("error #%d", error))
}

func getenv(envname *CharPtr) *CharPtr {
	result, ok := os.LookupEnv(envname.toString())
	if ok {
		return charptr(result)
	}
	return nil
}
