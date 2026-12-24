package actions

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

var ErrInvalidLeadCSV = errors.New("invalid lead CSV")

const (
	maxLeadCSVColumns    = 200
	maxLeadCSVRecordSize = 1 << 20
	leadCSVPreviewRows   = 10
	leadCSVPreviewChars  = 256
)

type LeadCSVPreview struct {
	Headers    []string
	Rows       [][]string
	ByteOffset int64
}

func PreviewLeadCSV(source io.Reader) (LeadCSVPreview, error) {
	reader := newLeadCSVReader(source)
	headers, err := reader.Read()
	if err != nil {
		return LeadCSVPreview{}, invalidLeadCSV(err)
	}
	if len(headers) == 0 || len(headers) > maxLeadCSVColumns {
		return LeadCSVPreview{}, invalidLeadCSV(fmt.Errorf("expected between 1 and %d columns", maxLeadCSVColumns))
	}

	for i := range headers {
		headers[i] = strings.TrimSpace(headers[i])
	}
	headers[0] = strings.TrimPrefix(headers[0], "\ufeff")

	preview := LeadCSVPreview{
		Headers:    headers,
		Rows:       make([][]string, 0, leadCSVPreviewRows),
		ByteOffset: reader.InputOffset(),
	}
	for len(preview.Rows) < leadCSVPreviewRows {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return LeadCSVPreview{}, invalidLeadCSV(err)
		}

		sample := make([]string, len(row))
		for i, value := range row {
			sample[i] = truncatePreview(value)
		}
		preview.Rows = append(preview.Rows, sample)
	}

	return preview, nil
}

func SuggestLeadCSVMapping(headers []string) map[string]int {
	aliases := map[string][]string{
		"first_name": {"firstname", "first", "givenname"},
		"last_name":  {"lastname", "last", "surname", "familyname"},
		"email":      {"email", "emailaddress"},
		"phone":      {"phone", "phonenumber", "mobile", "telephone"},
		"company":    {"company", "organization", "employer"},
		"job_title":  {"jobtitle", "title", "position"},
		"source":     {"source", "leadsource", "originalsource"},
	}
	normalizedHeaders := make([]string, len(headers))
	for i, header := range headers {
		normalizedHeaders[i] = normalizeCSVHeader(header)
	}

	suggestions := make(map[string]int)
	for field, names := range aliases {
		for i, header := range normalizedHeaders {
			for _, name := range names {
				if header == name {
					suggestions[field] = i
					break
				}
			}
			if _, found := suggestions[field]; found {
				break
			}
		}
	}

	return suggestions
}

func newLeadCSVReader(source io.Reader) *csv.Reader {
	reader := csv.NewReader(&boundedCSVReader{source: source, atFieldStart: true})
	reader.FieldsPerRecord = -1

	return reader
}

func normalizeCSVHeader(header string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return unicode.ToLower(character)
		}
		return -1
	}, header)
}

func invalidLeadCSV(err error) error {
	return fmt.Errorf("%w: %v", ErrInvalidLeadCSV, err)
}

func truncatePreview(value string) string {
	if utf8.RuneCountInString(value) <= leadCSVPreviewChars {
		return value
	}

	runes := []rune(value)
	return string(runes[:leadCSVPreviewChars]) + "..."
}

type boundedCSVReader struct {
	source       io.Reader
	recordBytes  int
	inQuotes     bool
	afterQuote   bool
	atFieldStart bool
}

func (r *boundedCSVReader) Read(buffer []byte) (int, error) {
	n, err := r.source.Read(buffer)
	for i := 0; i < n; i++ {
		character := buffer[i]
		r.recordBytes++

		if r.afterQuote {
			if character == '"' {
				r.afterQuote = false
				r.inQuotes = true
				continue
			}
			r.afterQuote = false
			r.inQuotes = false
		}

		if r.inQuotes {
			if character == '"' {
				r.afterQuote = true
			}
		} else {
			switch character {
			case '"':
				if r.atFieldStart {
					r.inQuotes = true
				}
				r.atFieldStart = false
			case ',':
				r.atFieldStart = true
			case '\n':
				r.recordBytes = 0
				r.atFieldStart = true
			default:
				r.atFieldStart = false
			}
		}

		if r.recordBytes > maxLeadCSVRecordSize {
			return i + 1, fmt.Errorf("%w: a CSV record exceeds %d bytes", ErrInvalidLeadCSV, maxLeadCSVRecordSize)
		}
	}

	return n, err
}
