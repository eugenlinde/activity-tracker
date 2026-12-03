.PHONY: dev check

dev:
	docker compose up -d --wait
	cd frontend && yarn install --frozen-lockfile
	./dev.sh

check:
	./gradlew build
	cd frontend && yarn lint && yarn test && yarn build
