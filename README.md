# checksum

[![Verify](https://github.com/teran/checksum/actions/workflows/verify.yml/badge.svg?branch=master)](https://github.com/teran/checksum/actions/workflows/verify.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/teran/checksum)](https://goreportcard.com/report/github.com/teran/checksum)
[![Go Reference](https://pkg.go.dev/badge/github.com/teran/checksum.svg)](https://pkg.go.dev/github.com/teran/checksum)

Utility to store length, sha1, sha256 hashes of files in a dedicated "database"
(actually just a JSON file) to verify them later as part of a consistency check,
with automatic indexing of new files.

## Usage

<!-- markdownlint-disable MD013 -->
```man
Utility to verify files consistency with length, SHA1 and SHA256

Usage: checksum [FLAG]...

Description:
    checksum creates database (actually just a JSON file) to store file length, SHA1, SHA256
    to verify file consistency and report if something goes wrong.

Flags:
    --concurrency, -c            Amount of routines to spawn at the same time for checksum verification    (type: int)
                                 Default value is 20 for your system
    --complete                   Completion for shell                                       (type: bool)
    --datadir, -d                Data directory path to run new files scan                  (type: string)
    --database, -D               Database file path (required)                              (type: string)
    --delete-missed              Delete missed files from database                          (type: bool)
    --generate-checksums-only    Skip verification step and add new files only              (type: bool)
    --pattern, -p                Pattern to match filenames which checking for new files    (type: string)
                                 Default is `.(3fr|ari|arw|bay|crw|cr2|cr3|cap|data|dcs|dcr|drf|eip|erf|fff|gpr|iiq|k25|kdc|mdc|mef|mos|mrw|nef|nrw|obm|orf|pef|ptx|pxn|r3d|raf|raw|rwl|rw2|rwz|sr2|srf|srw|x3f)$`
    --skip-failed, --sf          Skip FAIL verification results from output             (type: bool)
    --skip-missed, --sm          Skip MISS verification results from output             (type: bool)
    --skip-ok, --so              Skip OK verification results from output               (type: bool)
    --progressbar                Show progress bar instead of printing handled files    (type: bool)
    --version, -V                Print application and Golang versions                  (type: bool)
    -h, --help                   show help                                              (type: bool)
```
<!-- markdownlint-enable MD013 -->

## Why use checksum instead of md5sum, shasum and others

`checksum` provides a straight workflow for the verification and new-file-adding
processes, so you don't have to remember things like
`find $dir | xargs md5sum >> /tmp/database.txt`.

`checksum` automatically:

* verifies files
* adds new files
* reports about fails and misses

## How to install

Refer to the [releases page](https://github.com/teran/checksum/releases) and
download the appropriate binary for your platform, or build your own directly
from `master`.

## Build

System-wide requirements:

* Go
* goreleaser

Build:

```bash
goreleaser build --snapshot --clean
```

Or, without goreleaser:

```bash
go build -o checksum .
```

## License

[GPL-2.0](LICENSE)
