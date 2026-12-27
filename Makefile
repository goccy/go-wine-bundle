# The embedded images are files of a release of wine-image, as they are.

WINE_IMAGE_REPO     := goccy/wine-image
WINE_IMAGE_VERSION  := v0.2.0
WINE_IMAGE_WORKFLOW := $(WINE_IMAGE_REPO)/.github/workflows/release.yml

ARCHS := arm64 amd64
OUT   := out

.PHONY: bundle verify test $(ARCHS:%=download-%) $(ARCHS:%=verify-%)

## bundle: replace the images with those of WINE_IMAGE_VERSION, and verify them.
## Run it when the version changes.
bundle: $(ARCHS:%=download-%)
	$(MAKE) verify

$(ARCHS:%=download-%): download-%:
	curl -fSL --retry 5 --proto '=https' --tlsv1.2 -o $*/wine-$*.erofs.zst \
		https://github.com/$(WINE_IMAGE_REPO)/releases/download/$(WINE_IMAGE_VERSION)/wine-$*.erofs.zst

## verify: the images were built by the release workflow of wine-image from the
## source of WINE_IMAGE_VERSION, on GitHub's runners, as GitHub's signed
## attestations say. They are fetched without a token; the signature is what
## counts.
verify: $(ARCHS:%=verify-%)

$(ARCHS:%=verify-%): verify-%:
	mkdir -p $(OUT)
	curl -fsSL --retry 5 --proto '=https' --tlsv1.2 -o $(OUT)/attestations-$*.json \
		"https://api.github.com/repos/$(WINE_IMAGE_REPO)/attestations/sha256:$$(shasum -a 256 $*/wine-$*.erofs.zst | cut -d ' ' -f 1)"
	jq -c '.attestations[].bundle' $(OUT)/attestations-$*.json > $(OUT)/attestations-$*.jsonl
	gh attestation verify $*/wine-$*.erofs.zst \
		--repo $(WINE_IMAGE_REPO) \
		--bundle $(OUT)/attestations-$*.jsonl \
		--signer-workflow $(WINE_IMAGE_WORKFLOW) \
		--source-ref refs/tags/$(WINE_IMAGE_VERSION) \
		--deny-self-hosted-runners

## test: test the reader, and read all of the images.
test:
	go test -race ./internal/...
	go test .
