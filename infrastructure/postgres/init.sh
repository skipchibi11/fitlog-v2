#!/bin/sh
# ローカル環境用: サービスごとにDBと専用ユーザーを作成し、相互の接続を遮断する。
# データボリュームが空の初回起動時にのみ実行される。
set -eu

create_service_db() {
  psql -v ON_ERROR_STOP=1 -v name="$1" -v password="$2" \
    --username "$POSTGRES_USER" --dbname postgres <<'SQL'
CREATE ROLE :"name" LOGIN PASSWORD :'password';
CREATE DATABASE :"name" OWNER :"name";
REVOKE ALL ON DATABASE :"name" FROM PUBLIC;
SQL
}

create_service_db record_db "$RECORD_DB_PASSWORD"
create_service_db prediction_db "$PREDICTION_DB_PASSWORD"

# 管理用DBにもサービスユーザーを接続させない
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres \
  -c 'REVOKE CONNECT ON DATABASE postgres FROM PUBLIC' \
  -c 'REVOKE CONNECT ON DATABASE template1 FROM PUBLIC'
