package kaleido

//
// ** $Id: llex.c,v 2.20.1.1 2007/12/27 13:02:25 roberto Exp $
// ** Lexical Analyzer
// ** See Copyright Notice in lua.h
//

const FIRST_RESERVED = 257

// maximum length of a reserved word
const TOKEN_LEN = 9 // "function"

/*
 * WARNING: if you change the order of this enumeration,
 * grep "ORDER RESERVED"
 */
// Java's `LuaLex.RESERVED' is a namespace class holding nothing but constants,
// so it disappears and its members become package-level constants, exactly as
// the porting contract prescribes for namespace classes.
//
// terminal symbols denoted by reserved words
const TK_AND = FIRST_RESERVED
const TK_BREAK = FIRST_RESERVED + 1
const TK_DO = FIRST_RESERVED + 2
const TK_ELSE = FIRST_RESERVED + 3
const TK_ELSEIF = FIRST_RESERVED + 4
const TK_END = FIRST_RESERVED + 5
const TK_FALSE = FIRST_RESERVED + 6
const TK_FOR = FIRST_RESERVED + 7
const TK_FUNCTION = FIRST_RESERVED + 8
const TK_IF = FIRST_RESERVED + 9
const TK_IN = FIRST_RESERVED + 10
const TK_LOCAL = FIRST_RESERVED + 11
const TK_NIL = FIRST_RESERVED + 12
const TK_NOT = FIRST_RESERVED + 13
const TK_OR = FIRST_RESERVED + 14
const TK_REPEAT = FIRST_RESERVED + 15
const TK_RETURN = FIRST_RESERVED + 16
const TK_THEN = FIRST_RESERVED + 17
const TK_TRUE = FIRST_RESERVED + 18
const TK_UNTIL = FIRST_RESERVED + 19
const TK_WHILE = FIRST_RESERVED + 20

// other terminal symbols
const TK_CONCAT = FIRST_RESERVED + 21
const TK_DOTS = FIRST_RESERVED + 22
const TK_EQ = FIRST_RESERVED + 23
const TK_GE = FIRST_RESERVED + 24
const TK_LE = FIRST_RESERVED + 25
const TK_NE = FIRST_RESERVED + 26
const TK_NUMBER = FIRST_RESERVED + 27
const TK_NAME = FIRST_RESERVED + 28
const TK_STRING = FIRST_RESERVED + 29
const TK_EOS = FIRST_RESERVED + 30

// number of reserved words
const NUM_RESERVED = TK_WHILE - FIRST_RESERVED + 1

// SemInfo is Java's `LuaLex.SemInfo' class: semantics information.
type SemInfo struct {
	r  float64 /*Double*/ /*lua_Number*/
	ts *TString
}

func newSemInfo() *SemInfo {
	return &SemInfo{}
}

// copySemInfo is the Java constructor SemInfo(SemInfo copy).
func copySemInfo(copy *SemInfo) *SemInfo {
	return &SemInfo{r: copy.r, ts: copy.ts}
}

// Token is Java's `LuaLex.Token' class: a token code plus its SemInfo. It is a
// plain class in the Java source (not an enum), so it stays a struct.
type Token struct {
	token   int
	seminfo *SemInfo
}

func newToken() *Token {
	return &Token{seminfo: newSemInfo()}
}

// copyToken is the Java constructor Token(Token copy).
func copyToken(copy *Token) *Token {
	return &Token{token: copy.token, seminfo: copySemInfo(copy.seminfo)}
}

// LexState is Java's `LuaLex.LexState' class.
type LexState struct {
	current    int        /* current character (charint) */
	linenumber int        /* input line counter */
	lastline   int        /* line of last token `consumed' */
	t          *Token     /* current token */
	lookahead  *Token     /* look ahead token */
	fs         *FuncState /* `FuncState' is private to the parser */
	L          *lua_State
	z          *ZIO     /* input stream */
	buff       *Mbuffer /* buffer for tokens */
	source     *TString /* current source name */
	decpoint   byte     /* locale decimal point */
}

func newLexState() *LexState {
	return &LexState{t: newToken(), lookahead: newToken()}
}

func next(ls *LexState) {
	ls.current = zgetc(ls.z)
}

func currIsNewline(ls *LexState) bool {
	return ls.current == '\n' || ls.current == '\r'
}

// ORDER RESERVED
var luaX_tokens = []string{"and", "break", "do", "else", "elseif", "end", "false", "for", "function", "if", "in", "local", "nil", "not", "or", "repeat", "return", "then", "true", "until", "while", "..", "...", "==", ">=", "<=", "~=", "<number>", "<name>", "<string>", "<eof>"}

func save_and_next(ls *LexState) {
	save(ls, ls.current)
	next(ls)
}

func save(ls *LexState, c int) {
	b := ls.buff
	if b.n+1 > b.buffsize {
		var newsize int //uint
		if b.buffsize >= MAX_SIZET/2 {
			luaX_lexerror(ls, charptr("lexical element too long"), 0)
		}
		newsize = b.buffsize * 2
		luaZ_resizebuffer(ls.L, b, newsize)
	}
	b.buffer.set(b.n, byte(c))
	b.n++
}

func luaX_init(L *lua_State) {
	for i := 0; i < NUM_RESERVED; i++ {
		ts := luaS_new(L, charptr(luaX_tokens[i]))
		luaS_fix(ts) // reserved words are never collected
		lua_assert(len(luaX_tokens[i])+1 <= TOKEN_LEN)
		ts.getTsv().reserved = cast_byte(i + 1) // reserved word
	}
}

const MAXSRC = 80

func luaX_token2str(ls *LexState, token int) *CharPtr {
	if token < FIRST_RESERVED {
		lua_assert(token == int(byte(token)))
		if iscntrl(token) {
			return luaO_pushfstring(ls.L, charptr("char(%d)"), token)
		}
		return luaO_pushfstring(ls.L, charptr("%c"), token)
	}
	return charptr(luaX_tokens[token-FIRST_RESERVED])
}

func txtToken(ls *LexState, token int) *CharPtr {
	switch token {
	case TK_NAME, TK_STRING, TK_NUMBER:
		save(ls, 0)
		return luaZ_buffer(ls.buff)
	default:
		return luaX_token2str(ls, token)
	}
}

func luaX_lexerror(ls *LexState, msg *CharPtr, token int) {
	buff := charptrBytes(make([]byte, MAXSRC))
	luaO_chunkid(buff, getstr(ls.source), MAXSRC)
	msg = luaO_pushfstring(ls.L, charptr("%s:%d: %s"), buff, ls.linenumber, msg)
	if token != 0 {
		luaO_pushfstring(ls.L, charptr("%s near "+getLUA_QS().toString()), msg, txtToken(ls, token))
	}
	luaD_throw(ls.L, LUA_ERRSYNTAX)
}

func luaX_syntaxerror(ls *LexState, msg *CharPtr) {
	luaX_lexerror(ls, msg, ls.t.token)
}

func luaX_newstring(ls *LexState, str *CharPtr, l int) *TString { //uint
	L := ls.L
	ts := luaS_newlstr(L, str, l)
	o := luaH_setstr(L, ls.fs.h, ts) // entry for `str'
	if ttisnil(o) {
		setbvalue(o, 1) // make sure `str' will not be collected
	}
	return ts
}

func inclinenumber(ls *LexState) {
	old := ls.current
	lua_assert(currIsNewline(ls))
	next(ls) // skip `\n' or `\r'
	if currIsNewline(ls) && ls.current != old {
		next(ls) // skip `\n\r' or `\r\n'
	}
	ls.linenumber++
	if ls.linenumber >= MAX_INT {
		luaX_syntaxerror(ls, charptr("chunk has too many lines"))
	}
}

func luaX_setinput(L *lua_State, ls *LexState, z *ZIO, source *TString) {
	ls.decpoint = '.'
	ls.L = L
	ls.lookahead.token = TK_EOS // no look-ahead token
	ls.z = z
	ls.fs = nil
	ls.linenumber = 1
	ls.lastline = 1
	ls.source = source
	luaZ_resizebuffer(ls.L, ls.buff, LUA_MINBUFFER) // initialize buffer
	next(ls)                                        // read first char
}

// ** =======================================================
// ** LEXICAL ANALYZER
// ** =======================================================
func check_next(ls *LexState, set *CharPtr) int {
	if charptr_isEqual(strchr(set, byte(ls.current)), nil) {
		return 0
	}
	save_and_next(ls)
	return 1
}

func buffreplace(ls *LexState, from byte, to byte) {
	n := luaZ_bufflen(ls.buff) //uint
	p := luaZ_buffer(ls.buff)
	for n != 0 {
		n--
		if p.get(n) == from {
			p.set(n, to)
		}
	}
}

func trydecpoint(ls *LexState, seminfo *SemInfo) {
	// format error: try to update decimal point separator
	// todo: add proper support for localeconv - mjf
	//lconv cv = localeconv();
	old := ls.decpoint
	ls.decpoint = '.'                 // (cv ? cv.decimal_point[0] : '.');
	buffreplace(ls, old, ls.decpoint) // try updated decimal separator
	r := make([]float64, 1)
	r[0] = seminfo.r
	ret := luaO_str2d(luaZ_buffer(ls.buff), r)
	seminfo.r = r[0]
	if ret == 0 {
		// format error with correct decimal point: no more options
		buffreplace(ls, ls.decpoint, '.') // undo change (for error message)
		luaX_lexerror(ls, charptr("malformed number"), TK_NUMBER)
	}
}

// LUA_NUMBER
func read_numeral(ls *LexState, seminfo *SemInfo) {
	lua_assert(isdigit(ls.current))
	for {
		save_and_next(ls)
		if !(isdigit(ls.current) || ls.current == '.') {
			break
		}
	}
	if check_next(ls, charptr("Ee")) != 0 { // `E'?
		check_next(ls, charptr("+-")) // optional exponent sign
	}
	for isalnum(ls.current) || ls.current == '_' {
		save_and_next(ls)
	}
	save(ls, 0)
	buffreplace(ls, '.', ls.decpoint) // follow locale for decimal point
	r := make([]float64, 1)
	r[0] = seminfo.r
	ret := luaO_str2d(luaZ_buffer(ls.buff), r)
	seminfo.r = r[0]
	if ret == 0 { // format error?
		trydecpoint(ls, seminfo) // try to update decimal point separator
	}
}

func skip_sep(ls *LexState) int {
	count := 0
	s := ls.current
	lua_assert(s == '[' || s == ']')
	save_and_next(ls)
	for ls.current == '=' {
		save_and_next(ls)
		count++
	}
	if ls.current == s {
		return count
	}
	return (-count) - 1
}

func read_long_string(ls *LexState, seminfo *SemInfo, sep int) {
	//int cont = 0;
	//(void)(cont);  /* avoid warnings when `cont' is not used */
	save_and_next(ls) // skip 2nd `['
	if currIsNewline(ls) {
		// string starts with a newline?
		inclinenumber(ls) // skip it
	}
	for {
		endloop := false
		switch ls.current {
		case EOZ:
			if seminfo != nil {
				luaX_lexerror(ls, charptr("unfinished long string"), TK_EOS)
			} else {
				luaX_lexerror(ls, charptr("unfinished long comment"), TK_EOS)
			}
			// to avoid warnings, the Java code just breaks the switch
		///#if LUA_COMPAT_LSTR
		//			case '['
		//				{
		//					if (skip_sep(ls) == sep)
		//					{
		//						save_and_next(ls);  /* skip 2nd `[' */
		//						cont++;
		//						//#if LUA_COMPAT_LSTR
		//						if (sep == 0)
		//						{
		//							luaX_lexerror(ls, "nesting of [[...]] is deprecated", '[');
		//						}
		//						//#endif
		//					}
		//					break;
		//				}
		///#endif
		case ']':
			if skip_sep(ls) == sep {
				save_and_next(ls) // skip 2nd `]'
				///#if defined(LUA_COMPAT_LSTR) && LUA_COMPAT_LSTR == 2
				//          cont--;
				//          if (sep == 0 && cont >= 0) break;
				///#endif
				//goto endloop;
				endloop = true
			}
		case '\n', '\r':
			save(ls, '\n')
			inclinenumber(ls)
			if seminfo == nil {
				luaZ_resetbuffer(ls.buff) // avoid wasting space
			}
		default:
			if seminfo != nil {
				save_and_next(ls)
			} else {
				next(ls)
			}
		}
		if endloop {
			break
		}
	}
	//endloop:
	if seminfo != nil {
		seminfo.ts = luaX_newstring(ls, charptr_plus(luaZ_buffer(ls.buff), 2+sep), luaZ_bufflen(ls.buff)-2*(2+sep)) //(uint)
	}
}

func read_string(ls *LexState, del int, seminfo *SemInfo) {
	save_and_next(ls)
	for ls.current != del {
		switch ls.current {
		case EOZ:
			luaX_lexerror(ls, charptr("unfinished string"), TK_EOS)
			continue // to avoid warnings
		case '\n', '\r':
			luaX_lexerror(ls, charptr("unfinished string"), TK_STRING)
			continue // to avoid warnings
		case '\\':
			var c int
			next(ls) // do not save the `\'
			switch ls.current {
			case 'a':
				c = '\u0007' //'\a'; FIXME:
			case 'b':
				c = '\b'
			case 'f':
				c = '\f'
			case 'n':
				c = '\n'
			case 'r':
				c = '\r'
			case 't':
				c = '\t'
			case 'v':
				c = '\u000B' //'\v'; FIXME:
			case '\n', '\r': // go through
				save(ls, '\n')
				inclinenumber(ls)
				continue
			case EOZ:
				continue // will raise an error next loop
			default:
				if !isdigit(ls.current) {
					save_and_next(ls) // handles \\, \", \', and \?
				} else {
					// \xxx
					i := 0
					c = 0
					for {
						c = 10*c + (ls.current - '0')
						next(ls)
						i++
						if !(i < 3 && isdigit(ls.current)) {
							break
						}
					}
					//System.Byte.MaxValue
					if c > 127 { // Byte.MAX_VALUE
						luaX_lexerror(ls, charptr("escape sequence too large"), TK_STRING)
					}
					save(ls, c)
				}
				continue
			}
			save(ls, c)
			next(ls)
			continue
		default:
			save_and_next(ls)
		}
	}
	save_and_next(ls) // skip delimiter
	seminfo.ts = luaX_newstring(ls, charptr_plus(luaZ_buffer(ls.buff), 1), luaZ_bufflen(ls.buff)-2)
}

func llex(ls *LexState, seminfo *SemInfo) int {
	luaZ_resetbuffer(ls.buff)
	for {
		switch ls.current {
		case '\n', '\r':
			inclinenumber(ls)
			continue
		case '-':
			next(ls)
			if ls.current != '-' {
				return '-'
			}
			// else is a comment
			next(ls)
			if ls.current == '[' {
				sep := skip_sep(ls)
				luaZ_resetbuffer(ls.buff) // `skip_sep' may dirty the buffer
				if sep >= 0 {
					read_long_string(ls, nil, sep) // long comment
					luaZ_resetbuffer(ls.buff)
					continue
				}
			}
			// else short comment
			for !currIsNewline(ls) && ls.current != EOZ {
				next(ls)
			}
			continue
		case '[':
			sep := skip_sep(ls)
			if sep >= 0 {
				read_long_string(ls, seminfo, sep)
				return TK_STRING
			} else if sep == -1 {
				return '['
			} else {
				luaX_lexerror(ls, charptr("invalid long string delimiter"), TK_STRING)
			}
		case '=':
			next(ls)
			if ls.current != '=' {
				return '='
			}
			next(ls)
			return TK_EQ
		case '<':
			next(ls)
			if ls.current != '=' {
				return '<'
			}
			next(ls)
			return TK_LE
		case '>':
			next(ls)
			if ls.current != '=' {
				return '>'
			}
			next(ls)
			return TK_GE
		case '~':
			next(ls)
			if ls.current != '=' {
				return '~'
			}
			next(ls)
			return TK_NE
		case '"', '\'':
			read_string(ls, ls.current, seminfo)
			return TK_STRING
		case '.':
			save_and_next(ls)
			if check_next(ls, charptr(".")) != 0 {
				if check_next(ls, charptr(".")) != 0 {
					return TK_DOTS //...
				}
				return TK_CONCAT //..
			} else if !isdigit(ls.current) {
				return '.'
			}
			read_numeral(ls, seminfo)
			return TK_NUMBER
		case EOZ:
			return TK_EOS
		default:
			if isspace(ls.current) {
				lua_assert(!currIsNewline(ls))
				next(ls)
				continue
			} else if isdigit(ls.current) {
				read_numeral(ls, seminfo)
				return TK_NUMBER
			} else if isalpha(ls.current) || ls.current == '_' {
				// identifier or reserved word
				for {
					save_and_next(ls)
					if !(isalnum(ls.current) || ls.current == '_') {
						break
					}
				}
				ts := luaX_newstring(ls, luaZ_buffer(ls.buff), luaZ_bufflen(ls.buff))
				if ts.getTsv().reserved > 0 { // reserved word?
					return int(ts.getTsv().reserved) - 1 + FIRST_RESERVED
				}
				seminfo.ts = ts
				return TK_NAME
			}
			c := ls.current
			next(ls)
			return c // single-char tokens (+ - /...)
		}
	}
}

func luaX_next(ls *LexState) {
	ls.lastline = ls.linenumber
	if ls.lookahead.token != TK_EOS {
		// is there a look-ahead token?
		ls.t = copyToken(ls.lookahead) // use this one
		ls.lookahead.token = TK_EOS    // and discharge it
	} else {
		ls.t.token = llex(ls, ls.t.seminfo) // read next token
	}
}

func luaX_lookahead(ls *LexState) {
	lua_assert(ls.lookahead.token == TK_EOS)
	ls.lookahead.token = llex(ls, ls.lookahead.seminfo)
}
