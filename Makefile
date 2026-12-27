.PHONY: build web demo test

build: web
	cd server && CGO_ENABLED=0 go build -trimpath -o ../xiaokapu .

web:
	cd web && npm ci --no-fund --no-audit && npm run build
	rm -rf server/static/assets server/static/index.html
	cp -R web/dist/. server/static/

demo: build
	DEMO=true ./xiaokapu

test:
	cd server && go vet ./... && go test -race ./...
	cd web && npx tsc --noEmit
