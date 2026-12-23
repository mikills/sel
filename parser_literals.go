package sel

import (
	"fmt"
	"time"
)

func parseMapToken(parser *Parser, token Token) ExpressionNode {
	if token.Value == "{}" {
		return &MapNode{Pairs: make(map[string]ExpressionNode), Pos: token.Pos, Line: token.Line}
	}

	contentStart, contentEnd := delimitedContentRange(token.Value)
	pairRanges := splitTopLevel(token.Value, contentStart, contentEnd, ',')
	pairs := make(map[string]ExpressionNode, len(pairRanges))

	for _, pairRange := range pairRanges {
		if err := parseMapPairRange(parser, token, pairRange, pairs); err != nil {
			return nil
		}
	}

	return &MapNode{Pairs: pairs, Pos: token.Pos, Line: token.Line}
}

func parseMapPairRange(parser *Parser, token Token, pairRange StringRange, pairs map[string]ExpressionNode) error {
	pairStart, pairEnd := trimSpaceRange(token.Value, pairRange.start, pairRange.end)
	if pairStart >= pairEnd {
		return nil
	}

	colonIndex := findTopLevelSeparator(token.Value, pairStart, pairEnd, ':')
	if colonIndex < 0 {
		parser.addError(ErrSyntaxError, "invalid map key-value pair: no colon found", token.Pos+pairStart)
		return fmt.Errorf("missing map colon")
	}

	key, valueRange, err := parseMapKeyAndValueRange(parser, token, pairStart, colonIndex, pairEnd)
	if err != nil {
		return err
	}
	if valueRange.start >= valueRange.end {
		parser.addError(ErrSyntaxError, "invalid map key-value pair: missing value after colon", token.Pos+colonIndex)
		return fmt.Errorf("missing map value")
	}
	valueNode, err := parseValueRange(token.Value, valueRange.start, valueRange.end)
	if err != nil {
		parser.addError(ErrSyntaxError, "error parsing map value: "+err.Error(), token.Pos+valueRange.start)
		return err
	}
	if valueNode == nil {
		parser.addError(ErrSyntaxError, "invalid map key-value pair: unparsable value", token.Pos+valueRange.start)
		return fmt.Errorf("invalid map value")
	}

	pairs[key] = valueNode
	return nil
}

func parseMapKeyAndValueRange(
	parser *Parser,
	token Token,
	pairStart, colonIndex, pairEnd int,
) (string, StringRange, error) {
	keyStart, keyEnd := trimSpaceRange(token.Value, pairStart, colonIndex)
	valueStart, valueEnd := trimSpaceRange(token.Value, colonIndex+1, pairEnd)
	if !isQuotedRange(token.Value, keyStart, keyEnd) {
		parser.addError(ErrSyntaxError, "map keys must be string literals", token.Pos+keyStart)
		return "", StringRange{}, fmt.Errorf("invalid map key")
	}
	return token.Value[keyStart+1 : keyEnd-1], StringRange{start: valueStart, end: valueEnd}, nil
}

func parseArrayToken(parser *Parser, token Token) ExpressionNode {
	contentStart, contentEnd := delimitedContentRange(token.Value)
	if contentStart >= contentEnd {
		return &ArrayNode{Elements: emptyElementsSlice, Pos: token.Pos, Line: token.Line}
	}

	if isSimpleIntegerArray(token.Value, contentStart, contentEnd) {
		if elements := parseSimpleIntegerArray(token, contentStart, contentEnd); elements != nil {
			return &ArrayNode{Elements: elements, Pos: token.Pos, Line: token.Line}
		}
	}

	elementRanges := splitTopLevel(token.Value, contentStart, contentEnd, ',')
	elements := make([]ExpressionNode, 0, len(elementRanges))
	for _, elementRange := range elementRanges {
		element, ok := parseArrayElementRange(parser, token, elementRange)
		if !ok {
			return nil
		}
		if element != nil {
			elements = append(elements, element)
		}
	}

	return &ArrayNode{Elements: elements, Pos: token.Pos, Line: token.Line}
}

func parseArrayElementRange(parser *Parser, token Token, elementRange StringRange) (ExpressionNode, bool) {
	start, end := trimSpaceRange(token.Value, elementRange.start, elementRange.end)
	if start >= end {
		return nil, true
	}
	if dateNode, ok := parseDateLiteralRange(token.Value, start, end); ok {
		return dateNode, true
	}

	elementNode, err := parseValueRange(token.Value, start, end)
	if err != nil {
		parser.addError(ErrSyntaxError, "error parsing array element: "+err.Error(), token.Pos+start)
		return nil, false
	}
	return elementNode, true
}

func parseValueRange(source string, start, end int) (ExpressionNode, error) {
	return parseRange(source, start, end, (*Parser).parseSingleValue)
}

func (p *Parser) parseSingleValue() (ExpressionNode, error) {
	expr, err := p.parseExpressionStatement()
	if err != nil {
		return nil, err
	}
	if token := p.getCurrentToken(); token.Type != TokenEOF {
		return nil, p.addExpectedError("expected a single expression", token, "end of value")
	}
	return expr, nil
}

func parseDateLiteralRange(source string, start, end int) (*DateNode, bool) {
	if !isDateLiteralRange(source, start, end) {
		return nil, false
	}
	dateStr := source[start:end]
	date, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return nil, false
	}
	return &DateNode{Value: date, Raw: dateStr}, true
}

func delimitedContentRange(value string) (int, int) {
	return 1, len(value) - 1
}

func isQuotedRange(source string, start, end int) bool {
	return end-start >= 2 && source[start] == '"' && source[end-1] == '"'
}

func isDateLiteralRange(source string, start, end int) bool {
	if end-start != dateLengthYMD || source[start+dateDelim1] != '-' || source[start+dateDelim2] != '-' {
		return false
	}
	for index := start; index < end; index++ {
		if index == start+dateDelim1 || index == start+dateDelim2 {
			continue
		}
		if !isDigit(source[index]) {
			return false
		}
	}
	return true
}

func splitTopLevel(source string, start, end int, separator byte) []StringRange {
	ranges := make([]StringRange, 0, countTopLevelSeparators(source, start, end, separator)+1)
	rangeStart := start
	state := topLevelScanState{}

	for index := start; index < end; index++ {
		if state.consume(source, index) {
			continue
		}
		if source[index] == separator && state.depth == 0 {
			ranges = append(ranges, StringRange{start: rangeStart, end: index})
			rangeStart = index + 1
		}
	}

	if rangeStart < end {
		ranges = append(ranges, StringRange{start: rangeStart, end: end})
	}
	return ranges
}

func findTopLevelSeparator(source string, start, end int, separator byte) int {
	state := topLevelScanState{}
	for index := start; index < end; index++ {
		if state.consume(source, index) {
			continue
		}
		if source[index] == separator && state.depth == 0 {
			return index
		}
	}
	return -1
}

func countTopLevelSeparators(source string, start, end int, separator byte) int {
	count := 0
	state := topLevelScanState{}
	for index := start; index < end; index++ {
		if state.consume(source, index) {
			continue
		}
		if source[index] == separator && state.depth == 0 {
			count++
		}
	}
	return count
}

type topLevelScanState struct {
	depth   int
	inQuote bool
}

func (s *topLevelScanState) consume(source string, index int) bool {
	char := source[index]
	if char == '"' && !isEscapedQuote(source, index) {
		s.inQuote = !s.inQuote
		return true
	}
	if s.inQuote {
		return true
	}

	if isOpeningDelimiter(char) {
		s.depth++
		return true
	}
	if isClosingDelimiter(char) {
		s.depth--
		return true
	}
	return false
}

func isEscapedQuote(source string, index int) bool {
	return index > 0 && source[index-1] == '\\'
}

func isOpeningDelimiter(char byte) bool {
	return char == '[' || char == '{' || char == '('
}

func isClosingDelimiter(char byte) bool {
	return char == ']' || char == '}' || char == ')'
}
