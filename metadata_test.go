// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func lookup(entries []entry, label string) string {
	for _, item := range entries {
		if item.label == label {
			return item.value
		}
	}
	return "<missing>"
}

func buildZip(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, text := range parts {
		part, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte(text))
	}
	writer.Close()
	return buffer.Bytes()
}

func TestReadsOfficeProperties(t *testing.T) {
	content := buildZip(t, map[string]string{
		"docProps/core.xml":   `<cp:coreProperties xmlns:cp="a" xmlns:dc="b" xmlns:dcterms="c"><dc:creator>Jan</dc:creator><cp:lastModifiedBy>Piet</cp:lastModifiedBy><dcterms:created>2026-12-01T10:00:00Z</dcterms:created><dcterms:modified>2026-12-02T11:30:00Z</dcterms:modified></cp:coreProperties>`,
		"docProps/app.xml":    `<Properties><Application>Microsoft Office Word</Application></Properties>`,
		"docProps/custom.xml": `<Properties><property name="MSIP_Label_1_Name"><vt:lpwstr>Intern gebruik</vt:lpwstr></property></Properties>`,
	})
	entries := contentEntries(content)
	checks := map[string]string{
		"Author": "Jan", "Last modified by": "Piet", "Created": "2026-12-01T10:00:00Z",
		"Modified": "2026-12-02T11:30:00Z", "Application": "Microsoft Office Word",
		"MSIP_Label_1_Name": "Intern gebruik",
	}
	for label, want := range checks {
		if got := lookup(entries, label); got != want {
			t.Errorf("%s: got %q want %q", label, got, want)
		}
	}
}

const samplePdf = "%PDF-1.7\n1 0 obj << /Producer (Acrobat \\(Pro\\)) /Author <FEFF004A0061006E> " +
	"/CreationDate (D:20261222101500+01'00') /ModDate (D:20261222131500Z) >> endobj\n" +
	"<</Type/Sig /ByteRange [0 1 2 3] /M (D:20261222120000+01'00') /Name (Jan Jansen)>>\n" +
	"<x:xmpmeta><xmp:CreateDate>2026-12-22T10:15:00+01:00</xmp:CreateDate></x:xmpmeta>\n%%EOF\n%%EOF\n"

func TestReadsPdfProperties(t *testing.T) {
	entries := contentEntries([]byte(samplePdf))
	checks := map[string]string{
		"Version": "1.7", "Producer": "Acrobat (Pro)", "Author": "Jan",
		"CreationDate": "2026-12-22 10:15:00 +01:00", "ModDate": "2026-12-22 13:15:00 UTC",
		"Signing time (/M)": "2026-12-22 12:00:00 +01:00", "Signature Name": "Jan Jansen",
		"Saved revisions (%%EOF markers)": "2", "Signature fields with a byte range": "1",
		"xmp:CreateDate": "2026-12-22T10:15:00+01:00",
	}
	for label, want := range checks {
		if got := lookup(entries, label); got != want {
			t.Errorf("%s: got %q want %q", label, got, want)
		}
	}
}

func TestUnknownFileTypeIsReported(t *testing.T) {
	entries := contentEntries([]byte("plain text"))
	if !strings.Contains(lookup(entries, "Type"), "No readable metadata") {
		t.Errorf("entries: %v", entries)
	}
}
