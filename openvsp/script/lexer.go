// SPDX-License-Identifier: Apache-2.0

// Package script provides a sandboxed, pure-Go AngelScript-subset runtime for
// OpenVSP AdvLink formulas, .vspscript automation, and .vsppart custom
// components with deterministic instruction-budget limits (ADR-0003).
package script

import (
	"fmt"
	"strconv"
	"unicode"
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNumber
	tokIdent
	tokString
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokPercent
	tokAssign
	tokEq
	tokNeq
	tokLt
	tokLe
	tokGt
	tokGe
	tokAnd
	tokOr
	tokNot
	tokLParen
	tokRParen
	tokLBrace
	tokRBrace
	tokComma
	tokSemi
)

type token struct {
	kind tokenKind
	text string
	num  float64
	pos  int
}

func tokenize(src string) ([]token, error) {
	var out []token
	i := 0
	for i < len(src) {
		ch := src[i]
		if unicode.IsSpace(rune(ch)) {
			i++
			continue
		}
		if ch == '/' && i+1 < len(src) && src[i+1] == '/' {
			i = skipLineComment(src, i+2)
			continue
		}
		tok, next, err := readToken(src, i)
		if err != nil {
			return nil, err
		}
		out = append(out, tok)
		i = next
	}
	out = append(out, token{kind: tokEOF, pos: i})
	return out, nil
}

func skipLineComment(src string, i int) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	return i
}

func readToken(src string, i int) (token, int, error) {
	ch := src[i]
	if isDigit(ch) || (ch == '.' && i+1 < len(src) && isDigit(src[i+1])) {
		return readNumber(src, i)
	}
	if isIdentStart(ch) {
		return readIdent(src, i), skipIdent(src, i), nil
	}
	if ch == '"' {
		return readString(src, i)
	}
	return readOperator(src, i)
}

func readNumber(src string, start int) (token, int, error) {
	i := scanMantissa(src, start)
	i = scanExponent(src, i)
	raw := src[start:i]
	val, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return token{}, i, fmt.Errorf("script: invalid number %q at %d", raw, start)
	}
	return token{kind: tokNumber, text: raw, num: val, pos: start}, i, nil
}

func scanMantissa(src string, i int) int {
	for i < len(src) && (isDigit(src[i]) || src[i] == '.') {
		i++
	}
	return i
}

func scanExponent(src string, i int) int {
	if i >= len(src) || (src[i] != 'e' && src[i] != 'E') {
		return i
	}
	i++
	if i < len(src) && (src[i] == '+' || src[i] == '-') {
		i++
	}
	for i < len(src) && isDigit(src[i]) {
		i++
	}
	return i
}

func readIdent(src string, start int) token {
	end := skipIdent(src, start)
	return token{kind: tokIdent, text: src[start:end], pos: start}
}

func skipIdent(src string, i int) int {
	for i < len(src) && (isIdentStart(src[i]) || isDigit(src[i])) {
		i++
	}
	return i
}

func readString(src string, start int) (token, int, error) {
	i := start + 1
	for i < len(src) && src[i] != '"' {
		i++
	}
	if i >= len(src) {
		return token{}, i, fmt.Errorf("script: unterminated string at %d", start)
	}
	return token{kind: tokString, text: src[start+1 : i], pos: start}, i + 1, nil
}

func readOperator(src string, i int) (token, int, error) {
	if i+1 < len(src) {
		if k, ok := twoCharOp(src[i : i+2]); ok {
			return token{kind: k, text: src[i : i+2], pos: i}, i + 2, nil
		}
	}
	if k, ok := oneCharOp(src[i]); ok {
		return token{kind: k, text: src[i : i+1], pos: i}, i + 1, nil
	}
	return token{}, i + 1, fmt.Errorf("script: unexpected character %q at %d", src[i], i)
}

func twoCharOp(s string) (tokenKind, bool) {
	switch s {
	case "==":
		return tokEq, true
	case "!=":
		return tokNeq, true
	case "<=":
		return tokLe, true
	case ">=":
		return tokGe, true
	case "&&":
		return tokAnd, true
	case "||":
		return tokOr, true
	default:
		return tokEOF, false
	}
}

var singleCharOps = map[byte]tokenKind{
	'+': tokPlus, '-': tokMinus, '*': tokStar, '/': tokSlash, '%': tokPercent,
	'=': tokAssign, '<': tokLt, '>': tokGt, '!': tokNot,
	'(': tokLParen, ')': tokRParen, '{': tokLBrace, '}': tokRBrace,
	',': tokComma, ';': tokSemi,
}

func oneCharOp(b byte) (tokenKind, bool) {
	k, ok := singleCharOps[b]
	return k, ok
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_'
}
