# Third-party software

Every program that imports this package carries `wine.erofs.zst`, which is other
projects' software under their licenses, among them the LGPL. The code of this
repository is MIT licensed ([LICENSE](LICENSE)).

## The image

`wine.erofs.zst` is the file of that name of a release of
[wine-image](https://github.com/goccy/wine-image/releases), of the version in
the `Makefile`.

- What it holds and under which licenses: `THIRD-PARTY.md` of
  [wine-image](https://github.com/goccy/wine-image) at that version.
- License texts: in the image, in `/usr/share/licenses` (for a Windows program
  `Z:\usr\share\licenses`), so that they go where the image goes.
- Source: `sources.tar` of the same release.

Its parts are separate files of a file system, and wine-image builds one with
others in their place.

## Go modules

`github.com/klauspost/compress` (BSD-3-Clause, and others for parts of it),
which decompresses the image, is in every program that imports this package:
its license is
[LICENSE](https://github.com/klauspost/compress/blob/v1.21.0/LICENSE).
