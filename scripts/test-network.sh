#!/usr/bin/env bash
# Uses isolated, ephemeral databases. No host data directories are mounted.
set -euo pipefail
cd "$(dirname "$0")/.."
export POSGO_DISPOSABLE_DB=1 GIN_MODE=release
pg='' my=''
cleanup(){
 if [[ -n "$pg" ]];then docker stop "$pg" >/dev/null || true;fi
 if [[ -n "$my" ]];then docker stop "$my" >/dev/null || true;fi
}
trap cleanup EXIT
export POSTGRES_PASSWORD=$(openssl rand -hex 24)
export MYSQL_ROOT_PASSWORD=$(openssl rand -hex 24)
pg=$(docker run --rm -d -p 127.0.0.1::5432 -e POSTGRES_DB=posgo -e POSTGRES_PASSWORD postgres:17-alpine)
my=$(docker run --rm -d -p 127.0.0.1::3306 -e MYSQL_DATABASE=posgo -e MYSQL_ROOT_PASSWORD mysql:8.4)
pgPort=$(docker port "$pg" 5432/tcp)
myAddr=$(docker port "$my" 3306/tcp)
for _ in {1..100};do
 if docker exec "$pg" pg_isready -h 127.0.0.1 -q && docker exec "$my" mysqladmin ping -h 127.0.0.1 --silent >/dev/null 2>&1;then break;fi
 sleep 1
done
POSGO_TEST_DRIVER=postgres POSGO_TEST_DSN="host=127.0.0.1 port=${pgPort##*:} user=postgres password=$POSTGRES_PASSWORD dbname=posgo sslmode=disable" go test -tags nomsgpack -count=1 ./internal/app -run '^TestNetworkDatabase$'
POSGO_TEST_DRIVER=mysql POSGO_TEST_DSN="root:$MYSQL_ROOT_PASSWORD@tcp($myAddr)/posgo?parseTime=true&charset=utf8mb4" go test -tags nomsgpack -count=1 ./internal/app -run '^TestNetworkDatabase$'
