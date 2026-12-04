.PHONY: dev check

dev:
	cd frontend && yarn install --frozen-lockfile
	./dev.sh

check:
	bash -c '. .factory/stacks/go/before.sh && cd backend-go && gofmt -l . && test -z "$$(gofmt -l .)" && go vet ./... && go test ./...'
	cd frontend && yarn lint && yarn test && yarn build
