# ariadne.yamlの定義

`ariadne.yaml`は、ARIADNEで管理する設計データを
保存するYAML形式のファイルです。

項目定義（Elements）、テーブル定義（DB）、API定義（API）を
一元管理するためのファイルであり、
ARIADNEにおける設計データの正本となります。

テキスト形式のファイルであるため、
[Git](git)によるバージョン管理が可能です。

[`configure.yaml`](configure-yaml)が利用者ごとの設定を保持するのに対し、
`ariadne.yaml`はWorkspaceごとの設計データを保持します。

## 保存場所

`ariadne.yaml`は、[Workspace](workspace)の直下に保存されます。

```text
<Workspaceのフォルダ>\ariadne.yaml
```

例えば、Workspaceが `C:\workspace\sample-project` の場合、
保存場所は以下のようになります。

```text
C:\workspace\sample-project\ariadne.yaml
```

Workspaceは、ARIADNEの[初期設定](initialization)時に決定します。

## ファイル構造

### 初期状態

```yaml
title: ARIADNE
schemaVersion: 0
elements: {}
services: []
```

### 項目定義

<!-- prettier-ignore-start -->

| 項目名 | 型 | 必須 | 説明 |
| --- | --- | --- | --- |
| title | 文字列 | 必須 | ファイルの識別名。固定値 `ARIADNE` |
| schemaVersion | 整数 | 必須 | 設計データの構造のバージョン。現在の対応値は `0` |
| elements | オブジェクト | 必須 | 項目定義を保持する |
| services | 配列 | 必須 | サービスごとの設計データを保持する |

<!-- prettier-ignore-end -->

> [!WARNING]
> `title`および`schemaVersion`の値を任意に変更しないでください。

### elements

Workspace全体で共通して利用する項目定義を保持します。

現在のバージョンでは下位項目が定義されていないため、
空のオブジェクトとして記述します。

```yaml
elements: {}
```

### services

サービスごとの設計データを配列として保持します。

各サービスは以下の項目で構成されます。

<!-- prettier-ignore-start -->

| 項目名 | 型 | 説明 |
| --- | --- | --- |
| id | 文字列 | サービスの識別子 |
| name | 文字列 | サービスの名称 |
| db | オブジェクト | サービスのテーブル定義（DB）を保持する |
| api | オブジェクト | サービスのAPI定義（API）を保持する |

<!-- prettier-ignore-end -->

現在のバージョンでは、`db`および`api`の下位項目は
定義されていません。

サービスが存在しない場合は、空の配列として記述します。

```yaml
services: []
```

## ファイルの管理

`ariadne.yaml`は、ARIADNEによって管理されます。

<!-- prettier-ignore-start -->

| 操作 | ファイルの状態 |
| --- | --- |
| Workspaceの新規作成 | 初期状態のファイルが作成される |
| 既存Workspaceの選択 | 変更されない |
| Workspaceの設定解除 | 変更されない |
| 設計データの初期化 | 初期状態のデータで上書きされる |

<!-- prettier-ignore-end -->

設計データの初期化については、
[設計データ](design-data)を参照してください。

> [!WARNING]
> `ariadne.yaml`を直接編集する場合は、
> ARIADNEを終了した状態で、ファイルの定義に従って編集してください。
> ファイルの記述内容が不正な場合、
> ARIADNEで設計データを読み込めなくなることがあります。
