# fileinspect

A small Windows tool that checks a file against an expected hash and shows
the metadata stored inside it. It was built for tender documents, where you
need to know whether the file you hold is the file that was submitted, and
when it was made and changed.

Drop a PDF or an Office file on the window. You get the hash, a clear
SAME or DIFFERENT answer against a hash you paste, and a list of everything
the file says about itself. Nothing leaves your computer: the program makes no
network connections and needs no installation or administrator rights.

![fileinspect showing a matching hash](docs/screenshot-same.png)

## Features

- **Hashes:** SHA-256 in hex, plus a second field in the format you choose:
  SHA-256 as Base64 (the format TenderNed uses), URL-safe Base64, lowercase
  hex or Base32, and SHA-1, SHA-384, SHA-512 and MD5 in hex or Base64.
- **Compare:** paste an expected hash in any of those encodings. The tool works
  out the algorithm from its length and the encoding from its characters, so
  you do not have to pick the right format first. The result updates while you
  type, in green for SAME and red for DIFFERENT.
- **Metadata:** file size and file system times, and:
  - PDF: version, saved revisions, encryption, title, author, creator,
    producer, creation and modification dates, XMP dates, signature fields,
    signing times, signer names and document timestamps.
  - Word, Excel and PowerPoint: author, last modified by, created and modified
    dates, revision, editing time, the application that made it, custom
    properties such as sensitivity labels, and the save times of the parts
    inside the file.
- **Copy buttons** for every hash and for the full details.
- **Drag and drop**, or the Choose file button.

![Choosing a hash format](docs/screenshot-formats.png)

## Download

Download `fileinspect.exe` from the
[latest release](https://github.com/stevendejongnl/fileinspect/releases/latest)
and run it.

The executable is not code signed yet. Windows SmartScreen may show a warning
the first time: choose "More info", then "Run anyway". You can check the
download in three ways:

- Compare its SHA-256 with the one in `SHA256SUMS` on the release page. You can
  use fileinspect itself for that.
- Verify where it came from with the GitHub CLI:
  `gh attestation verify fileinspect.exe --repo stevendejongnl/fileinspect`.
  This proves the file was built from this source by the workflow in
  `.github/workflows/release.yml`.
- Build it yourself, see below.

## Notes on the metadata

Metadata is a clue, not proof.

- The file system times (created, modified, accessed) change when a file is
  downloaded, copied or mailed. They say nothing about when a file was sent.
- Dates inside a file come from the computer of the person who made it and can
  be changed. A PDF signature with a qualified timestamp is much stronger.
- Fields stored inside compressed PDF streams are not shown.
- Opening and saving a file changes its hash, even when nothing visible
  changed. Sensitivity-label software can also rewrite a file when it is
  mailed. Hash the exact file you want to check.

![Metadata of a Word file](docs/screenshot-metadata.png)

## Build

You need Go. The Windows resource file is made with
[rsrc](https://github.com/akavel/rsrc), and the program can be built on any
system:

    go install github.com/akavel/rsrc@v0.10.2
    rsrc -manifest fileinspect.manifest -arch amd64 -o rsrc_windows_amd64.syso
    GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o fileinspect.exe .

Run the tests with `go test ./...`. The window is built with
[walk](https://github.com/lxn/walk); everything else uses the Go standard
library.

## Releases

Pushing a tag that starts with `v` runs the workflow in
`.github/workflows/release.yml`. It tests the code, builds the executable,
attests where it came from and publishes it, with a `SHA256SUMS` file, as a
GitHub release.

## Code signing policy

Free code signing provided by [SignPath.io](https://signpath.io), certificate by
[SignPath Foundation](https://signpath.org).

- **Status:** releases are not signed yet. Signing starts when SignPath
  Foundation accepts this project.
- **Build:** signed files are only built from the source in this repository,
  by the GitHub Actions workflow in `.github/workflows/release.yml`, on
  GitHub-hosted runners.
- **Roles:** the maintainer, [stevendejongnl](https://github.com/stevendejongnl),
  is author, reviewer and approver. Every signing request is approved by hand.
  Changes from other people are reviewed before they are merged.
- **Privacy:** this program does not send any information to other networked
  systems. It makes no network connections.

## License

AGPL-3.0-only. See [LICENSE](LICENSE).
