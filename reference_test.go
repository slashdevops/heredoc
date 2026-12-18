package heredoc

// This file holds the implementation of github.com/MakeNowJust/heredoc/v2,
// which this package is inspired by and compatible with, as the oracle that
// the tests and the fuzz target compare Doc against, and the baseline of the
// benchmarks. It is test code only: the package does not depend on it.
//
// referenceDoc, referenceMinIndent and referenceRemoveIndentation are that
// package's Doc, getMinIndent and removeIndentation, renamed, with its
// isSpace inlined. Their license:
//
// The MIT License (MIT)
//
// Copyright (c) 2014-2025 TSUYUSATO Kitsune
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

import "strings"

const referenceMaxInt = int(^uint(0) >> 1)

func referenceDoc(raw string) string {
	skipFirstLine := false
	if len(raw) > 0 && raw[0] == '\n' {
		raw = raw[1:]
	} else {
		skipFirstLine = true
	}

	rawLines := strings.Split(raw, "\n")
	lines := rawLines
	if skipFirstLine {
		lines = lines[1:]
	}

	minIndentSize := referenceMinIndent(lines)
	lines = referenceRemoveIndentation(lines, minIndentSize) //nolint:staticcheck // as upstream wrote it

	return strings.Join(rawLines, "\n")
}

func referenceMinIndent(lines []string) int {
	minIndentSize := referenceMaxInt

	for i, line := range lines {
		indentSize := 0
		for _, r := range line {
			if r == ' ' || r == '\t' {
				indentSize++
			} else {
				break
			}
		}

		if len(line) == indentSize {
			if i == len(lines)-1 && indentSize < minIndentSize {
				lines[i] = ""
			}
		} else if indentSize < minIndentSize {
			minIndentSize = indentSize
		}
	}
	return minIndentSize
}

func referenceRemoveIndentation(lines []string, n int) []string {
	for i, line := range lines {
		if len(lines[i]) >= n {
			lines[i] = line[n:]
		}
	}
	return lines
}
