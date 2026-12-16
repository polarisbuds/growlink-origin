# 本番 `.env` メモ

`docker-compose.prod.yml` と同じディレクトリの `.env` を、アプリと compose の両方が読む。値はリポジトリに置かない。ここにはキーと、本番で置く値の形だけを書く。

Redis は compose ネットワーク内だけで待つ。ホストへは公開しない。アプリからの宛先はサービス名 `redis:6379`。Caddy は HTTP の転送だけなので、Redis 用の設定は持たない。

`LOG` と `UPLOAD_DIR` は compose の `environment` が `/logs` と `/uploads` で上書きする。

## compose が展開するキー

| キー | 本番の値 |
|---|---|
| `PORT` | コンテナ内の待ち受け。公開はホスト `1324` |
| `PSQL_PORT` | コンテナ内は `5432`。ホスト側の待受は `5433` |
| `PSQL_USER` | PostgreSQL のユーザー |
| `PSQL_PASSWORD` | PostgreSQL のパスワード |
| `PSQL_DB_NAME` | データベース名 |
| `AWS_REDIS_PASSWORD` | Redis の `requirepass`。空は起動できない |

## アプリ起動に必要

| キー | 本番の値 |
|---|---|
| `MODE` | `PRODUCT` |
| `BASE_PATH` | `/growlink` |
| `PORT` | compose と同じ |
| `PSQL_HOST` | `postgresql` |
| `PSQL_PORT` | `5432` |
| `PSQL_USER` | 上記と同じ |
| `PSQL_PASSWORD` | 上記と同じ |
| `PSQL_DB_NAME` | 上記と同じ |
| `PSQL_SSLMODE` | 接続方針に合わせる（開発の `disable` をそのまま使わない） |
| `AWS_REDIS_ENDPOINT` | `redis:6379` |
| `AWS_REDIS_PASSWORD` | compose の `requirepass` と同じ |
| `AWS_REDIS_DB_NUM` | `0` |
| `AWS_REDIS_POOLSIZE` | プールサイズ（例 `10`） |
| `JWT_KEY` | JWT 署名鍵 |
| `PEPPER` | パスワードハッシュ用 |
| `LINEWORKS_CLIENT_ID` | LINE WORKS |
| `LINEWORKS_CLIENT_SECRET` | LINE WORKS |
| `LINEWORKS_SERVICE_ACCOUNT` | LINE WORKS |
| `LINEWORKS_BOT_ID` | LINE WORKS |
| `LINEWORKS_PRIVATE_KEY_PATH` | `/app/private_20261118154804.key`（compose がこのパスへマウントする） |

未設定でも起動は続くが、LDAP ログインには次が必要。

- `LDAP_URL`
- `LDAP_BASE_DN`
- `LDAP_BIND_DN`
- `LDAP_BIND_DN_PASSWORD`
- `LDAP_SEARCH_ATTR`
- `LDAP_SEARCH_FILTER`
- `LDAP_SEARCH_FILTER_BY_PROPER`

`LINEWORKS_API_BASE`、`LINEWORKS_TOKEN_URL`、`LINEWORKS_SCOPE` は空ならコード側の既定値を使う。
