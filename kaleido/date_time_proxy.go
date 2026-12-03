package kaleido

import "time"

// {
// Java's DateTimeProxy wrapped a java.util.Calendar created in the "GMT"/"UTC"
// zone (see
// https://github.com/weimingtom/mochalua/blob/master/Mochalua/src/com/groundspeak/mochalua/LuaOSLib.java).
// The Go port wraps a time.Time, always in UTC, which is the same instant.
type DateTimeProxy struct {
	t time.Time
}

// Go: Java's `DateTimeProxy()' constructor; the Go constructor is spelled
// newDateTimeProxy (PORTING.md §12).
func newDateTimeProxy() *DateTimeProxy {
	return &DateTimeProxy{t: time.Now().UTC()}
}

// Go: Java's `DateTimeProxy(year, month, day, hour, min, sec)' constructor. Go
// has no overloading, so it is spelled newDateTimeProxyTime. As in Java, `month'
// is zero based (java.util.Calendar.MONTH).
func newDateTimeProxyTime(year, month, day, hour, min, sec int) *DateTimeProxy {
	return &DateTimeProxy{t: time.Date(year, time.Month(month+1), day, hour, min, sec, 0, time.UTC)}
}

func (d *DateTimeProxy) setUTCNow() {
	d.t = time.Now().UTC()
}

func (d *DateTimeProxy) setNow() {
	d.t = time.Now().UTC()
}

// Now sets the proxy to the current instant; it is the Go spelling of `setNow'
// kept together with getTime/setTime for callers that prefer the accessor pair.
func (d *DateTimeProxy) Now() {
	d.t = time.Now().UTC()
}

func (d *DateTimeProxy) getSecond() int {
	return d.t.Second()
}

func (d *DateTimeProxy) getMinute() int {
	return d.t.Minute()
}

func (d *DateTimeProxy) getHour() int {
	return d.t.Hour()
}

func (d *DateTimeProxy) getDay() int {
	return d.t.Day()
}

func (d *DateTimeProxy) getMonth() int {
	return int(d.t.Month())
}

func (d *DateTimeProxy) getYear() int {
	return d.t.Year()
}

func (d *DateTimeProxy) getDayOfWeek() int {
	// java.util.Calendar numbers the days SUNDAY=1 .. SATURDAY=7, while Go's
	// time.Weekday is SUNDAY=0 .. SATURDAY=6.
	return int(d.t.Weekday()) + 1
}

func (d *DateTimeProxy) getDayOfYear() int {
	return d.t.YearDay()
}

// http://www.cnblogs.com/zyw-205520/p/4632490.html
// https://github.com/anonl/luajpp2/blob/master/core/src/main/java/nl/weeaboo/lua2/lib/OsLib.java
func (d *DateTimeProxy) IsDaylightSavingTime() bool {
	// Java read Calendar.DST_OFFSET != 0; Go answers the same question directly.
	return d.t.IsDST()
}

// https://github.com/weimingtom/mochalua/blob/master/Mochalua/src/com/groundspeak/mochalua/LuaOSLib.java
func (d *DateTimeProxy) getTicks() float64 {
	// Java returned Calendar.getTime().getTime(), i.e. milliseconds since the
	// epoch, widened to double.
	return float64(d.t.UnixMilli())
}

// getTime returns the wrapped instant.
func (d *DateTimeProxy) getTime() time.Time {
	return d.t
}

// setTime sets the wrapped instant. Java has two constructors instead of a
// setter; Go has no overloading, so this accepts either a time.Time or the six
// fields of the Java constructor (year, month[0-based], day, hour, min, sec).
func (d *DateTimeProxy) setTime(args ...interface{}) {
	switch len(args) {
	case 1:
		t, ok := args[0].(time.Time)
		if !ok {
			panic("DateTimeProxy.setTime: expected a time.Time or six ints")
		}
		d.t = t
	case 6:
		f := make([]int, 6)
		for i := 0; i < 6; i++ {
			f[i] = int(toInt64(args[i]))
		}
		d.t = time.Date(f[0], time.Month(f[1]+1), f[2], f[3], f[4], f[5], 0, time.UTC)
	default:
		panic("DateTimeProxy.setTime: expected a time.Time or six ints")
	}
}

// toString renders the wrapped instant the way java.util.Date.toString does, in
// the US locale: "Mon Jan 02 15:04:05 UTC 2006".
func (d *DateTimeProxy) toString() string {
	return d.t.Format("Mon Jan 02 15:04:05 MST 2006")
}

// Go: Java's `private static final long _t0 = System.currentTimeMillis()' is
// initialised when the class is loaded, which package initialisation stands in
// for here.
var _t0 = time.Now()

// https://github.com/anonl/luajpp2/blob/master/core/src/main/java/nl/weeaboo/lua2/lib/OsLib.java
func getClock() float64 {
	return float64(time.Since(_t0).Milliseconds()) / 1000.
}
