package actions

import (
	"errors"
	"strings"
	"testing"
)

func TestPreviewLeadCSVTracksHeaderOffsetAndLimitsSampleSize(t *testing.T) {
	csv := "First Name,Last Name\r\nAda,\"Lovelace\nByron\"\r\n"

	preview, err := PreviewLeadCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Rows) != 1 || preview.Rows[0][1] != "Lovelace\nByron" {
		t.Fatalf("preview rows = %#v", preview.Rows)
	}
	if preview.ByteOffset != int64(strings.Index(csv, "\r\n")+2) {
		t.Fatalf("header offset = %d", preview.ByteOffset)
	}

	mapping := SuggestLeadCSVMapping([]string{"First Name", "last-name", "e-mail address", "Job Title"})
	if mapping["first_name"] != 0 || mapping["last_name"] != 1 || mapping["email"] != 2 || mapping["job_title"] != 3 {
		t.Fatalf("suggested mapping = %#v", mapping)
	}
}

func TestPreviewLeadCSVRejectsOversizedRecords(t *testing.T) {
	csv := "first_name\n" + strings.Repeat("x", maxLeadCSVRecordSize+1)

	_, err := PreviewLeadCSV(strings.NewReader(csv))
	if !errors.Is(err, ErrInvalidLeadCSV) {
		t.Fatalf("PreviewLeadCSV error = %v, want ErrInvalidLeadCSV", err)
	}
}

func TestReadLeadImportChunkBoundsRowsByBytes(t *testing.T) {
	record := strings.Repeat("x", maxLeadCSVRecordSize-1) + "\n"
	source := strings.NewReader(strings.Repeat(record, 9))

	chunk, err := readLeadImportChunk(source, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunk.rows) != leadImportChunkMaxBytes/maxLeadCSVRecordSize {
		t.Fatalf("read %d rows, want %d", len(chunk.rows), leadImportChunkMaxBytes/maxLeadCSVRecordSize)
	}
	if chunk.nextOffset != leadImportChunkMaxBytes || chunk.done {
		t.Fatalf("chunk offset = %d, done = %t", chunk.nextOffset, chunk.done)
	}
}
