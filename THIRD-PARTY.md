# Third-party software

Every program that imports the package `arm64` or `amd64` carries the image of
that package, which is other projects' software under their licenses, among them
the LGPL. The code of this repository is MIT licensed ([LICENSE](LICENSE)).

## The images

`wine-arm64.erofs.zst` and `wine-amd64.erofs.zst` are the files of those names
of a release of [wine-image](https://github.com/goccy/wine-image/releases), of
the version in the `Makefile`.

- What they hold and under which licenses: `THIRD-PARTY.md` of
  [wine-image](https://github.com/goccy/wine-image) at that version.
- License texts: in each image, in `/usr/share/licenses` (for a Windows program
  `Z:\usr\share\licenses`), so that they go where the image goes.
- Source: `sources-arm64.tar` and `sources-amd64.tar` of the same release.

The parts of an image are separate files of a file system, and wine-image builds
one with others in their place.

## Go modules

`github.com/klauspost/compress` (BSD-3-Clause, and others for parts of it),
which decompresses the images, is in every program that imports one of the
packages: its license is
[LICENSE](https://github.com/klauspost/compress/blob/v1.21.0/LICENSE).
