#!/bin/sh
# 起動中のComposeのDBを使って、Repositoryの結合テストを実行する。
# テストは専用のユーザーIDを使い、終了時に自分のデータだけを削除する。
set -eu
cd "$(dirname "$0")/../.."

docker build --target source -t fitlog-v2-record-source services/record
password=$(docker compose exec -T postgres printenv RECORD_DB_PASSWORD)
docker run --rm --network "container:$(docker compose ps -q postgres)" \
  -e TEST_DATABASE_URL="postgres://record_db:${password}@127.0.0.1:5432/record_db?sslmode=disable" \
  fitlog-v2-record-source go test -count=1 -v -run Repository ./internal/infrastructure/persistence
