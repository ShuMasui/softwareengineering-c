---
name: pr-professional
description: PR(プルリクエスト)を作る・出す・直すときの、作る前から出すまでの順番と、ルールの参照先(タイトルのプレフィックス・本文の `Closes #`・宛先とマージ方法・Milestone・担当者・push・レビュアー)。`gh pr create` で PR を作る、PR のタイトル・本文・Milestone・担当者・レビュアーに触れる、PR を出すために push する、といった作業では、ユーザーが「PR」と明示しなくても必ず使うこと。対象は作業ブランチ → `develop` の PR。リリース PR(`develop` → `main`)や hotfix の PR は、手順 4 の宛先とマージ方法を使う。
---

# pr-professional

PR を出すまでに確かめることを、順番に並べる。**ルールの本体は `docs/github-strategy.md`**。ここには順番と参照先だけを書く。ルールを変えるときは、本体を直す。

## 手順

| 順 | 確かめること | 本体(`docs/github-strategy.md`) |
| --- | --- | --- |
| 1 | **作る前**: Issue があるか(なければ先に立てる。`issue-professional`)。ブランチ名が `<種類>/<Issue番号>-<短い説明>` か。リポジトリの検証(テスト・lint など)を実行して、失敗を 0 にしたか | §3 |
| 2 | **タイトル**: 領域のプレフィックスで始めたか | §12 |
| 3 | **本文**: テンプレートを埋めたか。**先頭に `Closes #番号`**。閉じるのは 1 Issue まで。関わるだけの Issue は `Ref #番号` | §12 |
| 4 | **宛先とマージ方法**: 作業ブランチ → `develop` は**スカッシュ**。`main` 宛て(リリース PR、`hotfix/*`)は**マージコミット**。hotfix を `develop` に戻すときはスカッシュ | §5〜§7、§9 |
| 5 | **Milestone と担当者**: 閉じる Issue と同じ Milestone か(Issue になければ先に Issue に付ける)。担当者は作成者自身か。リリース PR には、リリースするマイルストーンを付けたか | §12、§11 |
| 6 | **push**: force push は `--force-with-lease --force-if-includes`。必須の git config を設定したか | §4 |
| 7 | **レビュアー**: 自動では指定しない | §0、§12 |

- リリース PR は、閉じる Issue を持たないことがあるので、手順 3 の対象外。タイトルは `Release vX.Y.Z`
- hotfix の PR も Issue から始めるので、手順 3・5 に従う

## 出し方の例

```bash
gh pr create \
  --base develop \
  --title "【DOCS】…" \
  --body-file <テンプレートを埋めた本文のファイル> \
  --milestone "<Issue と同じ Milestone 名>" \
  --assignee "@me"
```

- `--base` で宛先を明示する
- 本文は `Closes #番号` から始める
- Milestone の名前は、閉じる Issue から読む: `gh issue view <Issue番号> --json milestone -q .milestone.title`。空なら、先に Issue に付ける
- **`--reviewer` は付けない**

リリース PR の例:

```bash
gh pr create --base main --head develop \
  --title "Release vX.Y.Z" \
  --body-file <本文のファイル> \
  --milestone "<リリースするマイルストーン>" \
  --assignee "@me"
```

## 出したあと

`gh pr checks <PR 番号>` と `gh run list --branch <ブランチ>` で、`ci` の結果を確かめる。失敗したら、`gh run view <ID> --log-failed` で原因を読んで直す。
