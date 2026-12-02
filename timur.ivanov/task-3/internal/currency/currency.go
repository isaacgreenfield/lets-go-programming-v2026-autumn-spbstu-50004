package currency

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/net/html/charset"
)

const (
	dirPerm  = 0o755
	filePerm = 0o600
)

type CurCurs struct {
	XMLName    xml.Name   `xml:"ValCurs"`
	Currencies []Currency `xml:"Valute"`
}

type Currency struct {
	NumCode  int     `json:"num_code"  xml:"NumCode"`
	CharCode string  `json:"char_code" xml:"CharCode"`
	Value    float64 `json:"value"     xml:"Value"`
}

func (c *Currency) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	*c = Currency{
		NumCode:  0,
		CharCode: "",
		Value:    0,
	}

	for {
		token, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("error reading token: %w", err)
		}

		switch element := token.(type) {
		case xml.StartElement:
			if err := c.decodeField(decoder, element); err != nil {
				return err
			}
		case xml.EndElement:
			if element.Name == start.Name {
				return nil
			}
		}
	}
}

func (c *Currency) decodeField(decoder *xml.Decoder, element xml.StartElement) error {
	switch element.Name.Local {
	case "NumCode":
		numCode, err := decodeNumCode(decoder, element)
		if err != nil {
			return err
		}

		c.NumCode = numCode
	case "CharCode":
		text, err := decodeText(decoder, element)
		if err != nil {
			return err
		}

		c.CharCode = strings.TrimSpace(text)
	case "Value":
		value, err := decodeValue(decoder, element)
		if err != nil {
			return err
		}

		c.Value = value
	default:
		if err := decoder.Skip(); err != nil {
			return fmt.Errorf("error skipping element %q: %w", element.Name.Local, err)
		}
	}

	return nil
}

func decodeText(decoder *xml.Decoder, element xml.StartElement) (string, error) {
	var text string
	if err := decoder.DecodeElement(&text, &element); err != nil {
		return "", fmt.Errorf("error decoding %q: %w", element.Name.Local, err)
	}

	return text, nil
}

func decodeNumCode(decoder *xml.Decoder, element xml.StartElement) (int, error) {
	text, err := decodeText(decoder, element)
	if err != nil {
		return 0, err
	}

	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return 0, nil
	}

	numCode, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0, fmt.Errorf("wrong NumCode %q: %w", text, err)
	}

	return numCode, nil
}

func decodeValue(decoder *xml.Decoder, element xml.StartElement) (float64, error) {
	text, err := decodeText(decoder, element)
	if err != nil {
		return 0, err
	}

	normalized := strings.ReplaceAll(strings.TrimSpace(text), ",", ".")
	if normalized == "" {
		return 0, nil
	}

	value, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("wrong Value %q: %w", text, err)
	}

	return value, nil
}

func Process(inputFile, outputFile string) error {
	curCurs, err := decodeXML(inputFile)
	if err != nil {
		return err
	}

	sort.Slice(curCurs.Currencies, func(i, j int) bool {
		return curCurs.Currencies[i].Value > curCurs.Currencies[j].Value
	})

	if err := saveToJSON(outputFile, curCurs.Currencies); err != nil {
		return err
	}

	return nil
}

func decodeXML(inputFile string) (*CurCurs, error) {
	xmlData, err := os.ReadFile(inputFile)
	if err != nil {
		return nil, fmt.Errorf("error reading XML-file: %w", err)
	}

	var curCurs CurCurs

	decoder := xml.NewDecoder(bytes.NewReader(xmlData))
	decoder.CharsetReader = charset.NewReaderLabel

	if err := decoder.Decode(&curCurs); err != nil {
		return nil, fmt.Errorf("error decrypting XML-file: %w", err)
	}

	return &curCurs, nil
}

func saveToJSON(outputFile string, currencies []Currency) error {
	dir := filepath.Dir(outputFile)

	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("error dir creation %q: %w", dir, err)
	}

	jsonData, err := json.MarshalIndent(currencies, "", "  ")
	if err != nil {
		return fmt.Errorf("error forming JSON: %w", err)
	}

	if err := os.WriteFile(outputFile, jsonData, filePerm); err != nil {
		return fmt.Errorf("error writing output file: %w", err)
	}

	return nil
}
