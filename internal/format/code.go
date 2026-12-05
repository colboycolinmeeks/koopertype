// Copyright 2026 Colin Meeks
// SPDX-License-Identifier: Apache-2.0

package format

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"

	"github.com/colboycolinmeeks/koopertype/internal/textfile"
)

// maxCode is the largest text that gets syntax colouring; beyond it the wait
// is not worth it.
const maxCode = 1 << 20

// code returns a renderer that syntax-colours source code in a language known
// to Chroma. The layout of the code is left as it is.
func code(lang string) func(*textfile.File, int) *View {
	return func(f *textfile.File, _ int) *View {
		if len(f.Text) > maxCode {
			v := PlainView(f)
			v.Note = "File too large for syntax colouring"
			return v
		}
		return &View{Lines: paint(f.Text, codeSpans(lang, f.Text))}
	}
}

// codeSpans colours text, or returns nil if that can't be done.
func codeSpans(lang, text string) []Span {
	lexer := lexers.Get(lang)
	if lexer == nil {
		return nil
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, text)
	if err != nil {
		return nil
	}
	var out []Span
	pos := 0
	for t := it(); t != chroma.EOF; t = it() {
		// Lexers may add a final newline. Anything else that isn't the text
		// we passed in means the positions can't be trusted.
		if !strings.HasPrefix(text[pos:], t.Value) {
			if pos+len(t.Value) > len(text) && strings.TrimSuffix(t.Value, "\n") == text[pos:] {
				out = append(out, Span{len(text) - pos, tokenKind(t.Type)})
				return out
			}
			return nil
		}
		pos += len(t.Value)
		out = append(out, Span{len(t.Value), tokenKind(t.Type)})
	}
	return out
}

func tokenKind(t chroma.TokenType) Kind {
	switch t {
	case chroma.KeywordConstant:
		return Literal
	case chroma.KeywordType, chroma.NameClass, chroma.NameBuiltin, chroma.NameException, chroma.NameNamespace:
		return Type
	case chroma.NameFunction, chroma.NameFunctionMagic, chroma.NameDecorator:
		return Function
	case chroma.NameTag, chroma.NameAttribute, chroma.NameProperty:
		return Key
	case chroma.LiteralStringEscape, chroma.LiteralStringInterpol:
		return Escape
	case chroma.GenericDeleted:
		return Error
	case chroma.GenericInserted:
		return String
	case chroma.GenericHeading, chroma.GenericSubheading:
		return Keyword
	case chroma.Error:
		return Text // usually just newer syntax than the lexer knows
	}
	switch t.Category() {
	case chroma.Keyword:
		return Keyword
	case chroma.Comment:
		return Comment
	case chroma.Operator:
		return Operator
	case chroma.Punctuation:
		return Punct
	}
	switch t.SubCategory() {
	case chroma.LiteralString:
		return String
	case chroma.LiteralNumber:
		return Number
	}
	return Text
}
