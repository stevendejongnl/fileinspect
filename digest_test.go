// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"strings"
	"testing"
)

const emptyHex = "E3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855"
const emptyBase64 = "47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU="
const helloHex = "2CF24DBA5FB0A30E26E83B2AC5B9E29E1B161E5C1FA7425E73043362938B9824"

func digestOf(t *testing.T, text string) digests {
	t.Helper()
	all, err := computeDigests(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestFormatsKnownDigest(t *testing.T) {
	digest := digestOf(t, "")[algorithmSHA256]
	if formatHex(digest) != emptyHex {
		t.Errorf("hex was %s", formatHex(digest))
	}
	if formatBase64(digest) != emptyBase64 {
		t.Errorf("base64 was %s", formatBase64(digest))
	}
}

func TestMatchesHexInAnyCaseWithSpaces(t *testing.T) {
	digest := digestOf(t, "hello")
	spaced := strings.ToLower(helloHex[:32]) + " \n" + helloHex[32:]
	_, matches, understood := digestMatches(digest, spaced)
	if !understood || !matches {
		t.Errorf("matches=%v understood=%v", matches, understood)
	}
}

func TestMatchesBase64(t *testing.T) {
	_, matches, understood := digestMatches(digestOf(t, ""), emptyBase64)
	if !understood || !matches {
		t.Errorf("matches=%v understood=%v", matches, understood)
	}
}

func TestDetectsDifferentFile(t *testing.T) {
	_, matches, understood := digestMatches(digestOf(t, "other"), helloHex)
	if !understood || matches {
		t.Errorf("matches=%v understood=%v", matches, understood)
	}
}

func TestRejectsTextThatIsNotAHash(t *testing.T) {
	_, _, understood := digestMatches(digestOf(t, ""), "not a hash")
	if understood {
		t.Error("garbage was accepted")
	}
}

func TestDescribesSameAndDifferent(t *testing.T) {
	digest := digestOf(t, "hello")
	text, matches := describeComparison(digest, helloHex)
	if !matches || !strings.HasPrefix(text, "SAME") {
		t.Errorf("same: %v %s", matches, text)
	}
	text, matches = describeComparison(digest, emptyHex)
	if matches || !strings.HasPrefix(text, "DIFF") {
		t.Errorf("different: %v %s", matches, text)
	}
	text, _ = describeComparison(digest, "junk")
	if !strings.HasPrefix(text, "Not") {
		t.Errorf("junk: %s", text)
	}
}

func TestHashPathMatchesReader(t *testing.T) {
	path := t.TempDir() + "/hello.txt"
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	digest, err := hashPath(path)
	if err != nil || formatHex(digest[algorithmSHA256]) != helloHex {
		t.Errorf("digest=%x err=%v", digest, err)
	}
}

func TestDetectsAlgorithmFromLength(t *testing.T) {
	all := digestOf(t, "hello")
	cases := map[string]string{
		algorithmMD5:    "5D41402ABC4B2A76B9719D911017C592",
		algorithmSHA1:   "AAF4C61DDCC5E8A2DABEDE0F3B482CD9AEA9434D",
		algorithmSHA512: formatHex(all[algorithmSHA512]),
	}
	for want, text := range cases {
		algorithm, matches, understood := digestMatches(all, text)
		if !understood || !matches || algorithm != want {
			t.Errorf("%s: got %s %v %v", want, algorithm, matches, understood)
		}
	}
}

func TestOutputFormatsRenderEveryChoice(t *testing.T) {
	all := digestOf(t, "hello")
	for _, format := range outputFormats() {
		if format.render(all) == "" {
			t.Errorf("%s rendered empty", format.name)
		}
	}
	if outputFormats()[0].render(all) != formatBase64(all[algorithmSHA256]) {
		t.Error("first format must be the TenderNed one")
	}
}
