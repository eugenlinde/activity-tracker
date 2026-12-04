root=$(git rev-parse --show-toplevel) || return 1
if [ "${POSTGRES:-}" = true ]; then
  PGPASSWORD=postgres psql -h localhost -U postgres -q \
    -c "drop database if exists tracker_test with (force)" \
    -c "create database tracker_test" || return 1
  docker build -q -f "$root/backend-go/migrate.Dockerfile" -t tracker-migrate "$root" || return 1
  docker run --rm --network host \
    -e LIQUIBASE_COMMAND_URL=jdbc:postgresql://localhost:5432/tracker_test \
    -e LIQUIBASE_COMMAND_USERNAME=postgres \
    -e LIQUIBASE_COMMAND_PASSWORD=postgres \
    tracker-migrate || return 1
  export TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/tracker_test
else
  (
    cd "$root" || exit 1
    docker compose up -d --wait postgres || exit 1
    docker compose exec -T postgres psql -U tracker -d postgres -q \
      -c "drop database if exists tracker_test with (force)" \
      -c "create database tracker_test" || exit 1
    MIGRATE_DATABASE=tracker_test docker compose run --rm --build migrate
  ) || return 1
  export TEST_DATABASE_URL=postgres://tracker:tracker@localhost:5432/tracker_test
fi
