.PHONY: dev check

dev:
	cd frontend && yarn install --frozen-lockfile
	./dev.sh

check:
	./.factory/check.sh backend
	cd frontend && yarn lint && yarn test && yarn build
