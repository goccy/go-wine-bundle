# go-wine-bundle

Wine in a Go package: `go:embed` has the Linux image of
[wine-image](https://github.com/goccy/wine-image), which runs 64-bit Windows
programs for arm64 and x64.

```go
image, err := winebundle.Open()
```

`image` is an EROFS file system, as an `*io.SectionReader`: for a machine that
runs Linux, it is the content of a disk. How programs in it are run (the
entrypoint, its environment and its directory) and what it can and cannot do is
in the README of wine-image.

It is 79 MB in the program. Nothing is unpacked: what is read is decompressed
in memory when it is read, and no file is written.

## Where the image comes from

`wine.erofs.zst` is the file of a wine-image release, byte for byte, of the
version in the `Makefile`. `make verify`, which CI runs too, verifies with GitHub's
signed attestation that wine-image's release workflow built this very file from
that version's source, on GitHub's runner. It needs `gh` and `jq`.

What the attestation does not say is how Wine and FEX were built: wine-image
takes the binaries of Hangover's release, fixed by their hash.

To take the image of another version, set `WINE_IMAGE_VERSION` in the `Makefile`
and run `make bundle test`.

## License

The code of this repository is under the [MIT license](LICENSE).
`wine.erofs.zst` is other projects' software under their licenses, among them
the LGPL: see [THIRD-PARTY.md](THIRD-PARTY.md), also for what applies to
programs that embed it.
