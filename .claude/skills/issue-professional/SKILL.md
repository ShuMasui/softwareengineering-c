---
name: issue-professional
description: Issue の建て方(タイトル・本文の構成・ラベル・マイルストーン・担当者・ボードの項目・親 Issue と子 Issue・起票の分け方)と、`gh` コマンドの注意点。Issue を作る・直す・ボード(GitHub Projects)に載せるとき、マイルストーンや Priority・Estimate・Target date・Status を設定するとき、サブ Issue を付けるときは、ユーザーが「Issue」と明示しなくても必ず使うこと。`gh issue` / `gh project` に触れる作業も対象。
---

# issue-professional

Issue は、あとで読む人(と Claude)が「何を・なぜ・どこまでやるか」を迷わず判断できるように建てる。

ルールの本体は `docs/github-strategy.md` の「12. Issue・PR・コミットの書き方」と「13. マイルストーンとボード」。このスキルには、**起票の順番、本文の構成、`gh` の操作と注意点**を書く。同じルールを二重に書かない。PR の作り方は `pr-professional`。

## 起票の流れ

1. 本文を決める(下の「本文の構成」)。1 つの Issue は 1 つの目的に絞る
2. `gh issue create` で作る。タイトル・ラベル・マイルストーン・担当者は、引数で一度に付ける
3. ボードに載るのを待ち(Auto-add)、Priority・Target date・Estimate を入れる(どれもボードの項目)
4. 読み直して、揃っているかを確かめる(「確認」)

```bash
gh issue create \
  --title "【DOCS】…" \
  --body-file <本文のファイル> \
  --label DOCS \
  --milestone "<マイルストーン名>" \
  --assignee "@me"
```

## タイトルとラベル

- 領域のプレフィックスで始める(一覧は `docs/github-strategy.md` の §12)。人の名前は入れない
- ラベルは、プレフィックスと同じ領域のものを 1 つ

## 本文の構成

```markdown
## 背景

なぜやるのか。困っていること、きっかけ、現状。関連する Issue / PR の番号。

## 具体的にやること

- [ ] 終わったかを判断できる 1 項目

## 今回は対象外

- 別の Issue にすること(Issue の番号)

## 完了条件

- 満たしたら閉じてよい条件
```

## マイルストーン

- 一覧: `gh api 'repos/{owner}/{repo}/milestones?state=all' --jq '.[] | {number, title, due_on, description}'`
- 名前の変更: `gh api repos/{owner}/{repo}/milestones/<number> -X PATCH -f title=<新しい名前>`。番号をずらすときは、一番後ろから順に変える
- どのマイルストーンに付けるか迷ったら、その Issue を終える予定の期間のものを、人に聞いて選ぶ

## 親 Issue と子 Issue

- 子として作る: `gh issue create --parent <親の番号>`
- 後から付け外し: `gh issue edit <番号> --parent <親の番号>` / `--remove-parent`(親の側からは `--add-sub-issue` / `--remove-sub-issue`)

## 起票の分け方

- ワークフロー(`.github/workflows/`)の変更を含むものは、実装の前に起票する
- 目的が 2 つ以上入ったら分ける。やらないことは「今回は対象外」に書く

## コマンドの注意点

ID(`PVT_…`、`PVTF_…` など)は、毎回コマンドで取る。スキルや文書に書き写さない(変わることがあるため)。

### ID を取る

```bash
# オーナー
gh repo view --json owner -q .owner.login

# プロジェクト(番号は書き写さず、名前で選ぶ: <ボード名>)
gh project list --owner <owner>
gh project view <番号> --owner <owner> --format json -q .id

# ボードの項目(Priority、Target date、Estimate、Status)の ID と、単一選択の選択肢の ID
gh project field-list <番号> --owner <owner> --format json

# Issue の ID、ボードの項目 ID と、設定済みの値
gh api graphql -F owner='{owner}' -F name='{repo}' -F number=<Issue の番号> -f query='
query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      id
      projectItems(first: 5) {
        nodes {
          id
          project { number }
          priority: fieldValueByName(name: "Priority") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
          target: fieldValueByName(name: "Target date") { ... on ProjectV2ItemFieldDateValue { date } }
          estimate: fieldValueByName(name: "Estimate") { ... on ProjectV2ItemFieldNumberValue { number } }
          status: fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } }
        }
      }
    }
  }
}'
```

### Priority・Target date・Estimate・Status(ボードの項目)

- このリポジトリは個人アカウントの下にあり、Issue フィールドが使えない。4 つともボードの項目として、`gh project item-edit` で更新する。1 回で更新できる値は 1 つ
- 作った直後は、ボードに載るまで待つ(`projectItems` の `id` が出るまで読み直す)

```bash
gh project item-edit --id <ボードの項目 ID> --project-id <プロジェクトの ID> \
  --field-id <Estimate の ID> --number <ポイント>
gh project item-edit --id <ボードの項目 ID> --project-id <プロジェクトの ID> \
  --field-id <Status の ID> --single-select-option-id <選択肢の ID>
gh project item-edit --id <ボードの項目 ID> --project-id <プロジェクトの ID> \
  --field-id <Priority の ID> --single-select-option-id <選択肢の ID>
gh project item-edit --id <ボードの項目 ID> --project-id <プロジェクトの ID> \
  --field-id <Target date の ID> --date <YYYY-MM-DD>
```

### 確認

- `gh project item-list <番号> --owner <owner> --format json`、または `projectItems` で見る
- `gh project item-list` は、既定で 30 件まで。多いときは `-L` で増やす

## 書き終えたときのセルフチェック

- [ ] タイトルがプレフィックスで始まり、人の名前が入っていないか
- [ ] ラベルが、プレフィックスと同じ 1 つか
- [ ] 本文に 4 つの項目があり、やることがチェックボックスで、終わったかを判断できる粒度か
- [ ] マイルストーンと担当者が付いているか
- [ ] Priority・Estimate・Target date が揃っているか(読み直して確かめたか)
- [ ] ワークフローの変更を含むのに、実装を先にしていないか
