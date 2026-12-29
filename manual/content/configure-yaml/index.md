# configure.yamlの定義

`configure.yaml`は、利用者ごとのARIADNEの利用設定を
保持するファイルです。

設計データを保持する[`ariadne.yaml`](ariadne-yaml)とは
独立して管理されます。

## 保存場所

`configure.yaml`は、Windowsのユーザー領域に保存されます。

```text
%LOCALAPPDATA%\ARIADNE\configure.yaml
```

## ファイル構造

### 記述例

```yaml
workspacePath: C:\workspace\ariadne-data
defaultServiceID: order
```

### 項目定義

<!-- prettier-ignore-start -->

| 項目名 | 型 | 必須 | 説明 |
| --- | --- | --- | --- |
| workspacePath | 文字列 | 必須 | Workspaceのフォルダの絶対パス |
| defaultServiceID | 文字列 | 任意 | デフォルトサービスのID。未設定の場合は空文字列 |

<!-- prettier-ignore-end -->

## ファイルの管理

`configure.yaml`はARIADNEによって管理されます。

<!-- prettier-ignore-start -->

| 操作 | ファイルの扱い |
| --- | --- |
| Workspaceの新規作成 | 設定を保存する。デフォルトサービスは未設定とする |
| 既存Workspaceの選択 | 設定を保存する。デフォルトサービスは未設定とする |
| ARIADNEの起動 | 設定を読み込む |
| Workspaceの設定解除 | ファイルを削除する |
| 設計データの初期化 | デフォルトサービスの設定を解除する |
| デフォルトサービスの設定・解除 | デフォルトサービスの設定値を更新する |

<!-- prettier-ignore-end -->

Workspaceの設定方法については、
[初期設定](initialization)および[Workspace](workspace)を
参照してください。

デフォルトサービスの設定方法については、
[デフォルトサービス](default-service)を参照してください。

> [!WARNING]
> 直接編集は基本的にしないでください。
> ファイルの記述内容が不正な場合、
> ARIADNEの初期設定時に予期しないエラーが発生することがあります。
