# 添付ファイルとユーザー確認に基づく構成（2026-12-24）
宣言値・設定内容のスナップショット。現在のmanifest/lockfile、実環境が常に優先。依存の存在のみで利用方法を断定しない。

## 確定アーキテクチャ

DDD + Clean Architecture。ユーザー確認（2026-12-24）によるコンパイル時の依存方向:

```text
adapter -> application -> domain <- infrastracture
```

domainにportを所有させ、infrastractureが実装、applicationが抽象を利用し、adapterがユースケースを利用する。DIの組み立てはcomposition rootで行う。レイヤー間の厳密な許容importは15-architecture.mdcを参照。実ディレクトリ名、composition rootの位置、module単位はソースを確認して既存構成に合わせる。

## Go

| 項目 | 宣言値 |
|---|---|
| module | growlink |
| go | 1.27.4 |
| `github.com/disintegration/imaging` | v1.6.2 |
| `github.com/go-ldap/ldap/v3` | v3.4.14 |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 |
| `github.com/google/uuid` | v1.6.0 |
| `github.com/joho/godotenv` | v1.5.1 |
| `github.com/kokardy/jpholiday` | v0.0.0-20180216084607-6185da34a506 |
| `github.com/labstack/echo-jwt/v5` | v5.0.2 |
| `github.com/labstack/echo/v5` | v5.4.6 |
| `github.com/redis/go-redis/v9` | v9.22.0 |
| `github.com/stretchr/testify` | v1.12.1 |
| `github.com/yeka/zip` | v0.0.0-20231116150916-03d6312748a9 |
| `go.uber.org/mock` | v0.6.0 |
| `golang.org/x/crypto` | v0.56.0 |
| `golang.org/x/sync` | v0.22.0 |
| `golang.org/x/text` | v0.41.0 |
| `gopkg.in/natefinch/lumberjack.v2` | v2.2.1 |
| `gorm.io/driver/postgres` | v1.6.0 |
| `gorm.io/gorm` | v1.31.1 |

`tool go.uber.org/mock/mockgen` を宣言。

## Frontend

| 項目 | 宣言値 |
|---|---|
| `@sveltejs/adapter-static` | ^4.0.0 |
| `@sveltejs/kit` | ^3.6.0 |
| `@sveltejs/vite-plugin-svelte` | ^7.4.0 |
| `@tailwindcss/cli` | ^4.3.5 |
| `@tailwindcss/vite` | ^4.3.5 |
| `@types/bun` | latest |
| `@types/d3` | ^7.4.3 |
| `concurrently` | ^9.1.2 |
| `daisyui` | ^5.8.3 |
| `postcss` | 8.5.10 |
| `prettier` | ^3.10.3 |
| `prettier-plugin-svelte` | ^4.2.0 |
| `svelte` | ^5.33.0 |
| `svelte-check` | ^4.8.1 |
| `tailwindcss` | ^4.3.5 |
| `typescript` | ^6.0.2 |
| `vite` | ^8.4.5 |
| `@alpinejs/persist` | ^3.17.4 |
| `@dnd-kit-svelte/svelte` | ^0.2.0 |
| `@dnd-kit/collision` | ^0.5.3 |
| `@dnd-kit/helpers` | ^0.5.3 |
| `@lucide/svelte` | ^1.94.0 |
| `alpinejs` | 3.15.10 |
| `d3` | ^7.9.0 |

## scripts（package.jsonのディレクトリを起点）

| script | コマンド |
|---|---|
| `dev` | `concurrently "bun run dev:css" "bun run dev:kit"` |
| `dev:docker` | `concurrently "bun run dev:css" "bun run dev:kit:poll"` |
| `dev:css` | `bunx @tailwindcss/cli -i ./global.css -o ../static/css/output.css --watch` |
| `dev:kit` | `node ./scripts/watch-kit.mjs` |
| `dev:kit:poll` | `node ./scripts/polling-watch-kit.mjs` |
| `build:css` | `bunx @tailwindcss/cli -i ./global.css -o ../static/css/output.css` |
| `build:kit` | `node ./scripts/ensure-dev-tsconfig.mjs && vite build` |
| `build` | `bun run build:css && bun run build:kit` |
| `copy:alpine` | `mkdir -p ../static/vendor && cp ./node_modules/alpinejs/dist/cdn.min.js ../static/vendor/alpine.min.js && cp ./node_modules/@alpinejs/persist/dist/cdn.min.js ../static/vendor/alpine.persist.min.js` |
| `postinstall` | `bun run copy:alpine` |
| `prettier:run` | `bunx prettier --write .` |
| `svelte:check` | `bunx svelte-check --tsconfig ./tsconfig.json` |

`imports`: #lib → ./src/lib、#lib/* → ./src/lib/*.

## Vite設定
| 項目 | 非製品 | 製品 |
|---|---|---|
| MODE（trim・uppercase後） | PRO/PROD/PRODUCT以外 | PRO / PROD / PRODUCT |
| adapter pages / assets | ../static/app | ../static/app.prod |
| Kit outDir | .svelte-kit | .svelte-kit-prod |
| paths.base | 空文字 | BASE_PATHをtrimし前後slash除去、非空なら / を付与 |
| paths.relative | false | false |
| fallback | index.html | index.html |
| strict | false | false |

共通: @tailwindcss/vite、sveltekit({preprocess:vitePreprocess(), ...})、minify:"oxc"、rolldownOptions.output.minify.compress.dropConsole=true / mangle.toplevel=true。

## 未確認
実際のGo router、API prefix、SSR/prerender route options、embed/FS、BASE_PATHとAPIの対応、global.css、tsconfig、各scriptsの実装、lockfile・依存解決、Redis/LDAP/JWTの用途・設定、DB schema、CI、Git branch規約/既存Rules、Cursorクライアント上のRouterの有効化状況、Auto (Cost)実際のモデル選択・権限。各Agentは確認してから判断する。
