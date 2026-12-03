package kaleido

import (
	"fmt"
	"strings"
	"time"
)

// strftime is the piece the Java sources left unimplemented (LuaOSLib.os_date
// raises "strftime not implemented yet" and keeps the C loop inside `#if false`).
// It formats t with the C time.strftime specifiers Lua programs use.
func strftime(format string, t time.Time) string {
	var sb strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] != '%' || i+1 >= len(format) {
			sb.WriteByte(format[i])
			continue
		}
		i++
		switch format[i] {
		case 'a':
			sb.WriteString(t.Format("Mon"))
		case 'A':
			sb.WriteString(t.Weekday().String())
		case 'b', 'h':
			sb.WriteString(t.Format("Jan"))
		case 'B':
			sb.WriteString(t.Month().String())
		case 'c':
			sb.WriteString(t.Format("Mon Jan  2 15:04:05 2006"))
		case 'C':
			sb.WriteString(fmt.Sprintf("%02d", t.Year()/100))
		case 'd':
			sb.WriteString(fmt.Sprintf("%02d", t.Day()))
		case 'D':
			sb.WriteString(t.Format("01/02/06"))
		case 'e':
			sb.WriteString(fmt.Sprintf("%2d", t.Day()))
		case 'F':
			sb.WriteString(t.Format("2006-01-02"))
		case 'H':
			sb.WriteString(fmt.Sprintf("%02d", t.Hour()))
		case 'I':
			h := t.Hour() % 12
			if h == 0 {
				h = 12
			}
			sb.WriteString(fmt.Sprintf("%02d", h))
		case 'j':
			sb.WriteString(fmt.Sprintf("%03d", t.YearDay()))
		case 'm':
			sb.WriteString(fmt.Sprintf("%02d", int(t.Month())))
		case 'M':
			sb.WriteString(fmt.Sprintf("%02d", t.Minute()))
		case 'n':
			sb.WriteByte('\n')
		case 'p':
			if t.Hour() < 12 {
				sb.WriteString("AM")
			} else {
				sb.WriteString("PM")
			}
		case 'r':
			sb.WriteString(t.Format("03:04:05 PM"))
		case 'R':
			sb.WriteString(t.Format("15:04"))
		case 'S':
			sb.WriteString(fmt.Sprintf("%02d", t.Second()))
		case 't':
			sb.WriteByte('\t')
		case 'T':
			sb.WriteString(t.Format("15:04:05"))
		case 'w':
			sb.WriteString(fmt.Sprintf("%d", int(t.Weekday())))
		case 'x':
			sb.WriteString(t.Format("01/02/06"))
		case 'X':
			sb.WriteString(t.Format("15:04:05"))
		case 'y':
			sb.WriteString(fmt.Sprintf("%02d", t.Year()%100))
		case 'Y':
			sb.WriteString(fmt.Sprintf("%04d", t.Year()))
		case 'Z':
			sb.WriteString(t.Format("MST"))
		case '%':
			sb.WriteByte('%')
		default:
			// unknown conversion: emit it verbatim, as glibc does
			sb.WriteByte('%')
			sb.WriteByte(format[i])
		}
	}
	return sb.String()
}
