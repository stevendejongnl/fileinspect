// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const maximumParsedBytes = 256 << 20

type entry struct {
	label string
	value string
}

func heading(title string) entry {
	return entry{label: title}
}

func timeText(moment time.Time) string {
	return moment.Local().Format("2006-01-02 15:04:05 MST")
}

func sizeText(size int64) string {
	return fmt.Sprintf("%d bytes", size)
}

func formatEntries(entries []entry) string {
	lines := make([]string, 0, len(entries))
	for _, item := range entries {
		lines = append(lines, formatEntry(item))
	}
	return strings.TrimPrefix(strings.Join(lines, "\r\n"), "\r\n")
}

func formatEntry(item entry) string {
	if item.value == "" {
		return "\r\n== " + item.label + " =="
	}
	return item.label + ": " + item.value
}

func collectMetadata(path string) []entry {
	info, err := os.Stat(path)
	if err != nil {
		return []entry{{"Error", err.Error()}}
	}
	entries := fileSystemEntries(path, info)
	if info.Size() > maximumParsedBytes {
		return append(entries, entry{"Content", "File is too large to read its internal metadata."})
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return append(entries, entry{"Error", err.Error()})
	}
	return append(entries, contentEntries(content)...)
}

func fileSystemEntries(path string, info os.FileInfo) []entry {
	entries := []entry{
		heading("File system"),
		{"Name", filepath.Base(path)},
		{"Folder", filepath.Dir(path)},
		{"Size", sizeText(info.Size())},
	}
	entries = append(entries, fileTimeEntries(info)...)
	return append(entries, entry{"Note", "These times change when a file is downloaded or copied. They are not proof of when it was sent."})
}

func contentEntries(content []byte) []entry {
	if bytes.HasPrefix(content, []byte("%PDF")) {
		return pdfEntries(content)
	}
	if bytes.HasPrefix(content, []byte("PK\x03\x04")) {
		return zipEntries(content)
	}
	return []entry{heading("Content"), {"Type", "No readable metadata for this file type."}}
}

var pdfStringPattern = `(\((?:\\.|[^\\)])*\)|<[0-9A-Fa-f\s]*>)`

func pdfValues(content []byte, key string) []string {
	pattern := regexp.MustCompile(`/` + key + `\s*` + pdfStringPattern)
	var values []string
	for _, match := range pattern.FindAllSubmatch(content, -1) {
		values = append(values, decodePdfString(match[1]))
	}
	return values
}

func decodePdfString(raw []byte) string {
	if raw[0] == '<' {
		return decodeBytes(decodeHexString(raw[1 : len(raw)-1]))
	}
	return decodeBytes(unescapePdf(raw[1 : len(raw)-1]))
}

func decodeHexString(raw []byte) []byte {
	cleaned := strings.Join(strings.Fields(string(raw)), "")
	if len(cleaned)%2 == 1 {
		cleaned += "0"
	}
	decoded := make([]byte, 0, len(cleaned)/2)
	for index := 0; index+1 < len(cleaned); index += 2 {
		value, err := strconv.ParseUint(cleaned[index:index+2], 16, 8)
		if err == nil {
			decoded = append(decoded, byte(value))
		}
	}
	return decoded
}

func unescapePdf(raw []byte) []byte {
	var output []byte
	for index := 0; index < len(raw); index++ {
		if raw[index] != '\\' || index+1 >= len(raw) {
			output = append(output, raw[index])
			continue
		}
		index++
		output = append(output, escapedByte(raw[index]))
	}
	return output
}

func escapedByte(code byte) byte {
	switch code {
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	}
	return code
}

func decodeBytes(raw []byte) string {
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		return decodeUtf16(raw[2:])
	}
	return strings.Map(printableOnly, string(raw))
}

func printableOnly(character rune) rune {
	if character < 32 && character != '\n' {
		return -1
	}
	return character
}

func decodeUtf16(raw []byte) string {
	units := make([]uint16, 0, len(raw)/2)
	for index := 0; index+1 < len(raw); index += 2 {
		units = append(units, uint16(raw[index])<<8|uint16(raw[index+1]))
	}
	return string(utf16.Decode(units))
}

var pdfDatePattern = regexp.MustCompile(`^D:(\d{4})(\d{2})?(\d{2})?(\d{2})?(\d{2})?(\d{2})?([Zz+-])?(\d{2})?'?(\d{2})?`)

func prettyPdfDate(raw string) string {
	match := pdfDatePattern.FindStringSubmatch(raw)
	if match == nil {
		return raw
	}
	text := fmt.Sprintf("%s-%s-%s %s:%s:%s", match[1], orDefault(match[2], "01"), orDefault(match[3], "01"),
		orDefault(match[4], "00"), orDefault(match[5], "00"), orDefault(match[6], "00"))
	return text + pdfZone(match[7], match[8], match[9])
}

func orDefault(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func pdfZone(sign string, hours string, minutes string) string {
	if sign == "" {
		return " (no time zone given)"
	}
	if sign == "Z" || sign == "z" {
		return " UTC"
	}
	return " " + sign + orDefault(hours, "00") + ":" + orDefault(minutes, "00")
}

func pdfInfoEntries(content []byte) []entry {
	entries := []entry{heading("PDF document info")}
	for _, key := range []string{"Title", "Author", "Subject", "Keywords", "Creator", "Producer"} {
		entries = append(entries, repeatedEntries(key, pdfValues(content, key), nil)...)
	}
	for _, key := range []string{"CreationDate", "ModDate"} {
		entries = append(entries, repeatedEntries(key, pdfValues(content, key), prettyPdfDate)...)
	}
	return entries
}

const maximumRepeated = 4

func repeatedEntries(label string, values []string, convert func(string) string) []entry {
	var entries []entry
	for index, value := range values {
		if index == maximumRepeated {
			entries = append(entries, entry{label, fmt.Sprintf("... and %d more", len(values)-maximumRepeated)})
			break
		}
		if convert != nil {
			value = convert(value)
		}
		entries = append(entries, entry{numberedLabel(label, index, len(values)), value})
	}
	return entries
}

func numberedLabel(label string, index int, total int) string {
	if total == 1 {
		return label
	}
	return fmt.Sprintf("%s (%d of %d)", label, index+1, total)
}

func countOf(content []byte, text string) int {
	return bytes.Count(content, []byte(text))
}

func pdfStructureEntries(content []byte) []entry {
	header := regexp.MustCompile(`%PDF-\d\.\d`).Find(content)
	return []entry{
		heading("PDF structure"),
		{"Version", strings.TrimPrefix(string(header), "%PDF-")},
		{"Saved revisions (%%EOF markers)", strconv.Itoa(countOf(content, "%%EOF"))},
		{"Encrypted", yesNo(countOf(content, "/Encrypt") > 0)},
	}
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func pdfSignatureEntries(content []byte) []entry {
	signatures := countOf(content, "/ByteRange")
	entries := []entry{
		heading("PDF signatures"),
		{"Signature fields with a byte range", strconv.Itoa(signatures)},
		{"Document timestamps", strconv.Itoa(countOf(content, "/DocTimeStamp"))},
	}
	entries = append(entries, repeatedEntries("Signing time (/M)", pdfValues(content, "M"), prettyPdfDate)...)
	for _, key := range []string{"Name", "Reason", "Location", "ContactInfo"} {
		entries = append(entries, repeatedEntries("Signature "+key, pdfValues(content, key), nil)...)
	}
	return entries
}

var xmpFields = []string{
	"xmp:CreateDate", "xmp:ModifyDate", "xmp:MetadataDate", "xmp:CreatorTool",
	"pdf:Producer", "dc:creator", "xmpMM:DocumentID", "xmpMM:InstanceID",
}

func xmpEntries(content []byte) []entry {
	entries := []entry{heading("PDF XMP metadata")}
	for _, field := range xmpFields {
		pattern := regexp.MustCompile(`(?s)[<\s]` + regexp.QuoteMeta(field) + `(?:>|="|\s*>)\s*(?:<[^>]*>\s*)*([^<"]+)`)
		for _, match := range pattern.FindAllSubmatch(content, -1) {
			entries = append(entries, entry{field, strings.TrimSpace(string(match[1]))})
		}
	}
	return entries
}

func labelEntries(content []byte) []entry {
	pattern := regexp.MustCompile(`MSIP_Label_[0-9A-Za-z_-]+`)
	var entries []entry
	for _, name := range uniqueMatches(pattern, content) {
		entries = append(entries, entry{name, labelValue(content, name)})
	}
	if len(entries) == 0 {
		return nil
	}
	return append([]entry{heading("Sensitivity label")}, entries...)
}

func labelValue(content []byte, name string) string {
	values := pdfValues(content, regexp.QuoteMeta(name))
	if len(values) > 0 {
		return values[0]
	}
	pattern := regexp.MustCompile(regexp.QuoteMeta(name) + `(?:>|=")([^<"]*)`)
	if match := pattern.FindSubmatch(content); match != nil {
		return string(match[1])
	}
	return "(present)"
}

func uniqueMatches(pattern *regexp.Regexp, content []byte) []string {
	seen := map[string]bool{}
	var names []string
	for _, match := range pattern.FindAll(content, -1) {
		if !seen[string(match)] {
			seen[string(match)] = true
			names = append(names, string(match))
		}
	}
	return names
}

func pdfEntries(content []byte) []entry {
	entries := pdfStructureEntries(content)
	entries = append(entries, pdfInfoEntries(content)...)
	entries = append(entries, xmpEntries(content)...)
	entries = append(entries, pdfSignatureEntries(content)...)
	entries = append(entries, labelEntries(content)...)
	return append(entries, entry{"Note", "Fields stored inside compressed PDF streams are not shown."})
}

func zipEntries(content []byte) []entry {
	archive, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return []entry{heading("Content"), {"Type", "Zip file that cannot be read: " + err.Error()}}
	}
	entries := []entry{heading("Office document")}
	entries = append(entries, partEntries(archive, "docProps/core.xml", "Core properties", coreLabels)...)
	entries = append(entries, partEntries(archive, "docProps/app.xml", "Application properties", appLabels)...)
	entries = append(entries, customEntries(archive)...)
	return append(entries, archiveTimeEntries(archive)...)
}

var coreLabels = map[string]string{
	"creator": "Author", "lastModifiedBy": "Last modified by", "created": "Created",
	"modified": "Modified", "revision": "Revision", "title": "Title", "subject": "Subject",
	"keywords": "Keywords", "description": "Comments", "lastPrinted": "Last printed", "category": "Category",
}

var appLabels = map[string]string{
	"Application": "Application", "AppVersion": "Application version", "Company": "Company",
	"Manager": "Manager", "TotalTime": "Total editing time (minutes)", "Pages": "Pages",
	"Words": "Words", "Template": "Template", "DocSecurity": "Document security",
}

func readPart(archive *zip.Reader, name string) []byte {
	for _, file := range archive.File {
		if file.Name == name {
			return readZipFile(file)
		}
	}
	return nil
}

func readZipFile(file *zip.File) []byte {
	reader, err := file.Open()
	if err != nil {
		return nil
	}
	defer reader.Close()
	data, _ := io.ReadAll(io.LimitReader(reader, 8<<20))
	return data
}

func partEntries(archive *zip.Reader, name string, title string, labels map[string]string) []entry {
	data := readPart(archive, name)
	if data == nil {
		return nil
	}
	entries := []entry{heading(title)}
	for _, pair := range flatXML(data) {
		if label, known := labels[pair.label]; known {
			entries = append(entries, entry{label, pair.value})
		}
	}
	return entries
}

func flatXML(data []byte) []entry {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var pairs []entry
	var current string
	for {
		token, err := decoder.Token()
		if err != nil {
			return pairs
		}
		current, pairs = handleToken(token, current, pairs)
	}
}

func handleToken(token xml.Token, current string, pairs []entry) (string, []entry) {
	switch element := token.(type) {
	case xml.StartElement:
		return element.Name.Local, pairs
	case xml.CharData:
		text := strings.TrimSpace(string(element))
		if text != "" && current != "" {
			pairs = append(pairs, entry{current, text})
		}
	case xml.EndElement:
		return "", pairs
	}
	return current, pairs
}

type customProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:",innerxml"`
}

type customProperties struct {
	Properties []customProperty `xml:"property"`
}

var tagPattern = regexp.MustCompile(`<[^>]*>`)

func customEntries(archive *zip.Reader) []entry {
	data := readPart(archive, "docProps/custom.xml")
	if data == nil {
		return nil
	}
	var parsed customProperties
	if err := xml.Unmarshal(data, &parsed); err != nil || len(parsed.Properties) == 0 {
		return nil
	}
	entries := []entry{heading("Custom properties (includes sensitivity labels)")}
	for _, property := range parsed.Properties {
		entries = append(entries, entry{property.Name, tagPattern.ReplaceAllString(property.Value, "")})
	}
	return entries
}

func archiveTimeEntries(archive *zip.Reader) []entry {
	if len(archive.File) == 0 {
		return nil
	}
	earliest, latest := archive.File[0].Modified, archive.File[0].Modified
	for _, file := range archive.File {
		earliest, latest = spread(earliest, latest, file.Modified)
	}
	return []entry{
		heading("Files inside the document"),
		{"Parts", strconv.Itoa(len(archive.File))},
		{"Oldest part saved", timeText(earliest)},
		{"Newest part saved", timeText(latest)},
	}
}

func spread(earliest time.Time, latest time.Time, moment time.Time) (time.Time, time.Time) {
	if moment.Before(earliest) {
		earliest = moment
	}
	if moment.After(latest) {
		latest = moment
	}
	return earliest, latest
}
