VERSION ?= $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse HEAD 2>/dev/null)
DATE    ?= $(shell TZ=UTC git show -s --date=format-local:%Y-%m-%dT%H:%M:%SZ --format=%cd HEAD 2>/dev/null)
PKG     := github.com/cychiang/setup/internal/version
LDFLAGS := -s -w -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := golang.org/x/vuln/cmd/govulncheck@v1.10.0

.DEFAULT_GOAL := help
.PHONY: help build run test lint vuln e2e docs-check dist release install clean site site-serve site-data

help: ## list targets
	@awk -F':.*## ' '/^[a-z0-9-]+:.*## /{printf "  %-10s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## build bin/setup with version stamping
	go build -trimpath -ldflags '$(LDFLAGS)' -o bin/setup ./cmd/setup

run: build ## run bin/setup, for example: make run ARGS="check --json"
	./bin/setup $(ARGS)

test: ## run unit and in-process end-to-end tests
	go test ./...

lint: ## gofmt check, go vet, staticcheck
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi
	go vet ./...
	go run $(STATICCHECK) ./...

docs-check: build ## check documented commands, flags, bundles and links
	python3 scripts/check-docs.py bin/setup

vuln: ## scan dependencies and stdlib usage with govulncheck
	go run $(GOVULNCHECK) ./...

e2e: ## replay the full workflow against the real catalog (needs network)
	sh scripts/e2e.sh

dist: ## cross-compile release archives into dist/, for example: make dist VERSION=v0.1.0
	sh scripts/release.sh $(VERSION)

release: test dist ## publish a GitHub release from dist/ with gh, for example: make release VERSION=v0.1.0
	gh release create $(VERSION) dist/* --title $(VERSION) --generate-notes

install: ## install setup into GOBIN with version stamping
	go install -trimpath -ldflags '$(LDFLAGS)' ./cmd/setup

clean: ## remove build outputs
	$(RM) -r bin dist

# Website: Hugo extended with the Docsy theme as a Hugo module. Hugo is built
# from source with Go into site/.bin, and npm supplies Dart Sass, Bootstrap and
# Font Awesome into site/node_modules. Nothing is installed system-wide.
HUGO_VERSION := v0.166.0
HUGO_BIN     := site/.bin/$(HUGO_VERSION)/hugo
SITE_ENV     := PATH="$(CURDIR)/site/node_modules/.bin:$$PATH"

$(HUGO_BIN):
	GOBIN="$(CURDIR)/site/.bin/$(HUGO_VERSION)" go install -tags extended github.com/gohugoio/hugo@$(HUGO_VERSION)

site/node_modules/.package-lock.json: site/package.json site/package-lock.json
	cd site && npm ci --no-audit --no-fund

site-data: ## generate the website's bundle catalog data from bundles/
	sh scripts/site-catalog.sh

site: site-data $(HUGO_BIN) site/node_modules/.package-lock.json ## build the website into site/public
	cd site && $(SITE_ENV) "$(CURDIR)/$(HUGO_BIN)" --gc --minify --cleanDestinationDir --panicOnWarning

site-serve: site-data $(HUGO_BIN) site/node_modules/.package-lock.json ## serve the website locally at http://localhost:1313/setup/
	cd site && $(SITE_ENV) "$(CURDIR)/$(HUGO_BIN)" server
