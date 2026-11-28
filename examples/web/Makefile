# Run from the repository root.
SITE ?= target/web/go-ebiten-osk

.PHONY: demo
demo:
	mkdir -p "$(SITE)"
	GOOS=js GOARCH=wasm go build -tags ebitenosk_nohook -o "$(SITE)/demo.wasm" ./examples/demo/main.go
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" "$(SITE)/"
	cd "$(SITE)" && \
		version=$$(cat demo.wasm wasm_exec.js | shasum -a 256 | cut -c1-16) && \
		mv -f demo.wasm "demo-$$version.wasm" && \
		mv -f wasm_exec.js "wasm_exec-$$version.js" && \
		sed "s/@VERSION@/$$version/g" "$(CURDIR)/examples/web/index.html.in" > index.html.tmp && \
		mv -f index.html.tmp index.html && \
		find . -maxdepth 1 -type f \( -name 'demo-*.wasm' -o -name 'wasm_exec-*.js' \) \
			! -name "demo-$$version.wasm" ! -name "wasm_exec-$$version.js" -delete
