# go-wine-bundle

Wine in Go packages: `go:embed` has the Linux images of
[wine-image](https://github.com/goccy/wine-image), which run 64-bit Windows
programs.

| Package | Runs programs for | In the program |
|---|---|---|
| `github.com/goccy/go-wine-bundle/arm64` | arm64, and x64 through FEX | 79 MB |
| `github.com/goccy/go-wine-bundle/amd64` | x64 | 61 MB |

```go
image, err := arm64.Open()
```

`image` is an EROFS file system, as an `*io.SectionReader`: for a machine that
runs Linux, it is the content of a disk. The architecture is the image's, not
that of the program that embeds it. How programs in it are run (the entrypoint,
its environment, its user and its directory) and what it can and cannot do is in
the README of wine-image.

A program has only the images whose packages it imports. Nothing is unpacked:
what is read is decompressed in memory when it is read, and no file is written.

## Where the images come from

`arm64/wine-arm64.erofs.zst` and `amd64/wine-amd64.erofs.zst` are the files of a
wine-image release, byte for byte, of the version in the `Makefile`.
`make verify`, which CI runs too, verifies with GitHub's signed attestations that
wine-image's release workflow built these very files from that version's source,
on GitHub's runners. It needs `gh` and `jq`.

What the attestations do not say is how Wine and FEX were built: wine-image
takes the binaries of Hangover's release and of WineHQ's packages, fixed by
their hash.

To take the images of another version, set `WINE_IMAGE_VERSION` in the
`Makefile` and run `make bundle test`.

## License

The code of this repository is under the [MIT license](LICENSE).
The images are other projects' software under their licenses, among them the
LGPL: see [THIRD-PARTY.md](THIRD-PARTY.md), also for what applies to programs
that embed them.
