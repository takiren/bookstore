# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Structure

```
bookstore/
├── web/    # Next.js 16 フロントエンド (pnpm)
└── api/    # Go + Echo バックエンド
```

## Web (Next.js 16)

> **重要**: Next.js 16 はトレーニングデータと異なる破壊的変更を含む。コードを書く前に必ず `web/node_modules/next/dist/docs/` を参照すること。

```bash
cd web
pnpm dev          # 開発サーバー起動
pnpm build        # ビルド
pnpm lint         # Biome でリント
pnpm format       # Biome でフォーマット
```

- パッケージマネージャーは **pnpm**（npm/yarn 不可）
- リンター・フォーマッターは **Biome**（ESLint/Prettier 不可）。設定は `web/biome.json`
- **React Compiler** が有効（`next.config.ts`）
- **Tailwind CSS v4**（v3 とは設定・クラス名が異なる）
- App Router を使用

## API (Go + Echo)

```bash
cd api
go run ./cmd/main.go    # 開発サーバー起動
go build ./...          # ビルド
go test ./...           # テスト
go vet ./...            # 静的解析
```

予定している技術スタック:
- **Echo v4** — HTTP フレームワーク
- **oapi-codegen** — OpenAPI 仕様 → Go コード自動生成
- **pgx** — PostgreSQL ドライバー
- **sqlc** — SQL → Go コード自動生成

oapi-codegen でコード生成する場合は `api/openapi/` に仕様書を置き、生成コードは `api/gen/` に出力する想定。sqlc の生成コードは `api/db/` に置く想定。

## 開発ワークフロー

実装タスクは `/implement-loop` スキルを使って進める。

```
/implement-loop <タスクの説明>
```

**役割分担：**
- **Claude（あなた）**: 設計判断・インターフェース設計・コードレビュー・PR 作成
- **agy（antigravity CLI）**: 実際のコード実装

**流れ：**
1. Claude がタスクを PR 単位に分解
2. Claude が設計し、agy 向けの詳細プロンプトを作成
3. `agy -p "..." --dangerously-skip-permissions --add-dir .` で実装
4. Claude がレビュー（`git diff` + テスト）
5. レビュー通過後に PR 作成 → 次のユニットへ

タスクが完了するまで自動で繰り返す。設計の判断が必要な場面でのみ一時停止して確認する。

## ドキュメント規約

- 図（ER図・フロー図・シーケンス図など）は **Mermaid** で記述する

## インフラ・外部サービス

| サービス | 用途 |
|---------|------|
| Vercel | Next.js ホスティング |
| Render | Go API ホスティング（無料枠はスリープあり） |
| Supabase | PostgreSQL + Auth |
| 国立国会図書館 API | ISBN → 書誌情報・サムネイル取得 |
