package currency

import (
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

var (
	errNumCodeEmpty   = errors.New("numCode is empty")
	errValueEmpty     = errors.New("value is empty")
	errValueNotFinite = errors.New("value must be a finite number")
)

type Rate struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"Value"`
}

func (r *Rate) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	var raw struct {
		NumCode  string `xml:"NumCode"`
		CharCode string `xml:"CharCode"`
		Value    string `xml:"Value"`
	}

	if err := decoder.DecodeElement(&raw, &start); err != nil {
		return fmt.Errorf("decode element: %w", err)
	}

	numCode, _ := parseNumCode(raw.NumCode)

	value, err := parseCommaFloat(raw.Value)
	if err != nil {
		value = 0
	}

	*r = Rate{
		NumCode:  numCode,
		CharCode: strings.TrimSpace(raw.CharCode),
		Value:    value,
	}

	return nil
}

func parseNumCode(input string) (int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, errNumCodeEmpty
	}

	numCode, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("invalid NumCode %q: %w", input, err)
	}

	return numCode, nil
}

func parseCommaFloat(input string) (float64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, errValueEmpty
	}

	normalized := strings.ReplaceAll(trimmed, ",", ".")

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid Value %q: %w", input, err)
	}

	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("%w: %q", errValueNotFinite, input)
	}

	return value, nil
}

func SortByValueDescending(rates []Rate) {
	sort.SliceStable(rates, func(i, j int) bool {
		return rates[i].Value > rates[j].Value
	})
}
