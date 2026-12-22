// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"hash"
	"io"
	"os"
	"strings"
)

const (
	algorithmMD5    = "MD5"
	algorithmSHA1   = "SHA-1"
	algorithmSHA256 = "SHA-256"
	algorithmSHA384 = "SHA-384"
	algorithmSHA512 = "SHA-512"
)

var algorithmOrder = []string{algorithmSHA256, algorithmSHA1, algorithmSHA384, algorithmSHA512, algorithmMD5}

var algorithmByLength = map[int]string{
	md5.Size:       algorithmMD5,
	sha1.Size:      algorithmSHA1,
	sha256.Size:    algorithmSHA256,
	sha512.Size384: algorithmSHA384,
	sha512.Size:    algorithmSHA512,
}

type digests map[string][]byte

func newHashers() map[string]hash.Hash {
	return map[string]hash.Hash{
		algorithmMD5:    md5.New(),
		algorithmSHA1:   sha1.New(),
		algorithmSHA256: sha256.New(),
		algorithmSHA384: sha512.New384(),
		algorithmSHA512: sha512.New(),
	}
}

func computeDigests(reader io.Reader) (digests, error) {
	hashers := newHashers()
	writers := make([]io.Writer, 0, len(hashers))
	for _, hasher := range hashers {
		writers = append(writers, hasher)
	}
	if _, err := io.Copy(io.MultiWriter(writers...), reader); err != nil {
		return nil, err
	}
	result := digests{}
	for name, hasher := range hashers {
		result[name] = hasher.Sum(nil)
	}
	return result, nil
}

func hashPath(path string) (digests, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return computeDigests(file)
}

type outputFormat struct {
	name      string
	algorithm string
	encode    func([]byte) string
}

func formatHex(digest []byte) string {
	return strings.ToUpper(hex.EncodeToString(digest))
}

func formatHexLower(digest []byte) string {
	return hex.EncodeToString(digest)
}

func formatBase64(digest []byte) string {
	return base64.StdEncoding.EncodeToString(digest)
}

func formatBase64URL(digest []byte) string {
	return base64.URLEncoding.EncodeToString(digest)
}

func formatBase32(digest []byte) string {
	return base32.StdEncoding.EncodeToString(digest)
}

func outputFormats() []outputFormat {
	return []outputFormat{
		{"TenderNed - SHA-256, Base64", algorithmSHA256, formatBase64},
		{"SHA-256 - Base64 URL-safe", algorithmSHA256, formatBase64URL},
		{"SHA-256 - hex lowercase", algorithmSHA256, formatHexLower},
		{"SHA-256 - Base32", algorithmSHA256, formatBase32},
		{"SHA-1 - hex", algorithmSHA1, formatHex},
		{"SHA-1 - Base64", algorithmSHA1, formatBase64},
		{"SHA-384 - hex", algorithmSHA384, formatHex},
		{"SHA-384 - Base64", algorithmSHA384, formatBase64},
		{"SHA-512 - hex", algorithmSHA512, formatHex},
		{"SHA-512 - Base64", algorithmSHA512, formatBase64},
		{"MD5 - hex", algorithmMD5, formatHex},
		{"MD5 - Base64", algorithmMD5, formatBase64},
	}
}

func (format outputFormat) render(all digests) string {
	return format.encode(all[format.algorithm])
}

func removeWhitespace(text string) string {
	return strings.Join(strings.Fields(text), "")
}

func knownLength(decoded []byte, err error) ([]byte, bool) {
	if err != nil {
		return nil, false
	}
	_, known := algorithmByLength[len(decoded)]
	return decoded, known
}

func parseExpected(text string) ([]byte, bool) {
	cleaned := removeWhitespace(text)
	candidates := []func(string) ([]byte, error){
		hex.DecodeString,
		base64.StdEncoding.DecodeString,
		base64.RawStdEncoding.DecodeString,
		base64.URLEncoding.DecodeString,
		base64.RawURLEncoding.DecodeString,
		base32.StdEncoding.DecodeString,
	}
	for _, decode := range candidates {
		if decoded, ok := knownLength(decode(cleaned)); ok {
			return decoded, true
		}
	}
	return nil, false
}

func digestMatches(all digests, expectedText string) (algorithm string, matches bool, understood bool) {
	expected, understood := parseExpected(expectedText)
	if !understood {
		return "", false, false
	}
	algorithm = algorithmByLength[len(expected)]
	return algorithm, bytes.Equal(all[algorithm], expected), true
}

func describeComparison(all digests, expectedText string) (text string, matches bool) {
	if removeWhitespace(expectedText) == "" {
		return "Paste the expected hash above to compare.", false
	}
	algorithm, matches, understood := digestMatches(all, expectedText)
	if !understood {
		return "Not a known hash (MD5, SHA-1, SHA-256, SHA-384 or SHA-512 in hex, Base64 or Base32).", false
	}
	if matches {
		return "SAME (" + algorithm + ") - the file is identical to the expected hash.", true
	}
	return "DIFFERENT (checked as " + algorithm + ") - the file does not match the expected hash.", false
}
