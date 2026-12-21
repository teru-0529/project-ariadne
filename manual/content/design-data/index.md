# 設計データ

ARIADNEで管理する項目定義（Elements）、テーブル定義（DB）、
API定義（API）は、設計データとして一元管理されます。

設計データは、[Workspace](workspace)内の
[`ariadne.yaml`](ariadne-yaml)に保存されます。

`ariadne.yaml`はYAML形式のテキストファイルであり、
[Git](git)によるバージョン管理が可能です。

> [!WARNING]
> `ariadne.yaml`を直接編集する場合は、ファイルの定義に従って編集してください。
> データ内容が不正になると、ARIADNEで読み込めなくなる場合があります。

## 設計データの管理

プライマリナビゲーションからConfigを選択すると、
Design Dataセクションから設計データを初期化できます。

![Design Data](images/overview.png)

## 設計データの初期化

1. Config画面の「設計データの初期化」ボタンを押します。

2. 確認画面が表示されます。

   ![初期化確認画面](images/reset-confirmation.png)

3. 初期化対象のファイルパスを確認し、「初期化」ボタンを押します。

4. `ariadne.yaml`が初期状態のデータで上書きされます。

> [!WARNING]
> 設計データの初期化を行うと、現在の設計データは失われます。
> 必要に応じて、事前にバックアップを取得してください。

## Workspaceの設定解除との違い

設計データの初期化とWorkspaceの設定解除は、
目的と影響範囲が異なります。

<!-- prettier-ignore-start -->

| 操作 | Workspaceの設定 | 設計データ |
| --- | --- | --- |
| Workspaceの設定解除 | 解除される | 維持される |
| 設計データの初期化 | 維持される | 初期化される |

<!-- prettier-ignore-end -->

Workspaceの設定解除については、
[Workspace](workspace)を参照してください。
