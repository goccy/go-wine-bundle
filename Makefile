# The embedded image is a file of a release of wine-image, as it is.

WINE_IMAGE_REPO     := goccy/wine-image
WINE_IMAGE_VERSION  := v0.1.0
WINE_IMAGE_WORKFLOW := $(WINE_IMAGE_REPO)/.github/workflows/release.yml

IMAGE       := wine.erofs.zst
OUT         := out
ATTESTATION := $(OUT)/attestation.jsonl

.PHONY: bundle download verify test

## bundle: replace the image with the one of WINE_IMAGE_VERSION, and verify it.
## Run it when the version changes.
bundle: download verify

download:
	curl -fSL --retry 5 --proto '=https' --tlsv1.2 -o $(IMAGE) \
		https://github.com/$(WINE_IMAGE_REPO)/releases/download/$(WINE_IMAGE_VERSION)/$(IMAGE)

## verify: the image was built by the release workflow of wine-image from the
## source of WINE_IMAGE_VERSION, on GitHub's runner, as GitHub's signed
## attestation says. It is fetched without a token; the signature is what counts.
verify:
	mkdir -p $(OUT)
	curl -fsSL --retry 5 --proto '=https' --tlsv1.2 -o $(OUT)/attestations.json \
		"https://api.github.com/repos/$(WINE_IMAGE_REPO)/attestations/sha256:$$(shasum -a 256 $(IMAGE) | cut -d ' ' -f 1)"
	jq -c '.attestations[].bundle' $(OUT)/attestations.json > $(ATTESTATION)
	gh attestation verify $(IMAGE) \
		--repo $(WINE_IMAGE_REPO) \
		--bundle $(ATTESTATION) \
		--signer-workflow $(WINE_IMAGE_WORKFLOW) \
		--source-ref refs/tags/$(WINE_IMAGE_VERSION) \
		--deny-self-hosted-runners

## test: test the reader, and read all of the image.
test:
	go test -race ./internal/...
	go test .
