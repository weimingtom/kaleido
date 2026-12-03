package kaleido

import (
	"fmt"
	"strconv"
	"strings"
)

// Tools is the Go form of the Java Tools helper class: it reproduces Java's
// String.format/System.out.print behaviour for the subset of conversions the
// Lua core uses (%d, %s, %f, %g, %e, %x, %o, %c, %p).

func sprintf_tools(Format string, Parameters ...interface{}) string {
	hasFloat := false
	if Format == LUA_NUMBER_FMT && len(Parameters) == 1 {
		if d, ok := toFloat(Parameters[0]); ok {
			if d == float64(int64(d)) {
				Format = "%d"
				Parameters[0] = int64(d)
			} else {
				Format = "%s"
				hasFloat = true
			}
		}
	} else if Format == "%ld" {
		Format = "%d"
	}
	result := javaSprintf(Format, Parameters...)
	if hasFloat {
		if dot := strings.IndexByte(result, '.'); dot >= 0 && len(result)-dot-1 > 13 {
			result = javaSprintf(LUA_NUMBER_FMT, Parameters...)
		}
	}
	return result
}

func printf_tools(Format string, Parameters ...interface{}) {
	StreamProxyWrite(sprintf_tools(Format, Parameters...))
}

// toFloat reports the float64 value of a numeric argument.
func toFloat(v interface{}) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case int32:
		return float64(x), true
	case byte:
		return float64(x), true
	}
	return 0, false
}

func toInt64(v interface{}) int64 {
	switch x := v.(type) {
	case int:
		return int64(x)
	case int64:
		return x
	case int32:
		return int64(x)
	case byte:
		return int64(x)
	case float64:
		return int64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	}
	return 0
}

// javaToString mirrors Java's String.valueOf for the values the port passes to
// a `%s' conversion.
func javaToString(v interface{}) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case *CharPtr:
		if x == nil {
			return "null"
		}
		return x.toString()
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case byte:
		return strconv.Itoa(int(x))
	}
	return sprintf_tools("%v", v)
}

// javaSprintf implements Java's String.format conversions used by the port.
func javaSprintf(format string, params ...interface{}) string {
	var sb strings.Builder
	pi := 0
	i := 0
	for i < len(format) {
		c := format[i]
		if c != '%' {
			sb.WriteByte(c)
			i++
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			sb.WriteByte('%')
			i += 2
			continue
		}
		j := i + 1
		for j < len(format) && strings.IndexByte("-+ 0#,(", format[j]) >= 0 {
			j++
		}
		for j < len(format) && format[j] >= '0' && format[j] <= '9' {
			j++
		}
		if j < len(format) && format[j] == '.' {
			j++
			for j < len(format) && format[j] >= '0' && format[j] <= '9' {
				j++
			}
		}
		// C length modifiers (`%ld', `%lld', `%hd', ...) have no Go
		// equivalent; drop them from the spec and format the argument at its
		// Go width.
		prefixEnd := j
		for j < len(format) && strings.IndexByte("hlLqjzt", format[j]) >= 0 {
			j++
		}
		if j >= len(format) {
			sb.WriteString(format[i:])
			break
		}
		verb := format[j]
		spec := format[i:prefixEnd] + string(verb)
		var arg interface{}
		if pi < len(params) {
			arg = params[pi]
			pi++
		}
		switch verb {
		case 'd', 'i':
			sb.WriteString(fmt.Sprintf(spec[:len(spec)-1]+"d", toInt64(arg)))
		case 'u':
			// Java has no unsigned conversion: it formats the signed value.
			sb.WriteString(fmt.Sprintf(spec[:len(spec)-1]+"d", toInt64(arg)))
		case 'o', 'x', 'X':
			sb.WriteString(fmt.Sprintf(spec, toInt64(arg)))
		case 'c':
			var r rune
			switch x := arg.(type) {
			case byte:
				r = rune(x)
			case int:
				r = rune(x)
			case int64:
				r = rune(x)
			case string:
				if len(x) > 0 {
					r = rune(x[0])
				}
			}
			sb.WriteString(fmt.Sprintf(spec, r))
		case 'f', 'F', 'e', 'E', 'g', 'G':
			d, _ := toFloat(arg)
			sb.WriteString(fmt.Sprintf(spec, d))
		case 'p':
			sb.WriteString(fmt.Sprintf("%#x", toInt64(arg)))
		case 'b':
			sb.WriteString(javaToString(arg))
		default:
			sb.WriteString(fmt.Sprintf(spec, javaToString(arg)))
		}
		i = j + 1
	}
	return sb.String()
}
