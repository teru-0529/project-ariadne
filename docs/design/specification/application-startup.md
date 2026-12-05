# Application Startup

## 1. User Area

ユーザー領域はアプリケーション起動時に確定し、実行中は変更しない。

ユーザー領域を確定できない場合はAppContextの生成を失敗とし、OS標準のダイアログでエラーメッセージを表示してアプリケーションを終了する。Wailsの起動は行わない。

<!-- prettier-ignore-start -->

| 実行環境 | ユーザー領域 |
| --- | --- |
| Production | `%LOCALAPPDATA%\ARIADNE` |
| Dev | 環境変数`ARIADNE_DEV_USER_AREA`で指定されたパス |

<!-- prettier-ignore-end -->

## 2. Workspace Initialization

アプリケーション起動時にアプリケーション設定を読み込む。

初期化結果はStatusとMessage（文字列）で構成する。

<!-- prettier-ignore-start -->

| Status | 条件 | Message | 処理 |
| --- | --- | --- | --- |
| Ready | Workspaceが確定し、ariadne.yamlの妥当性が確認された。 | 空文字 | Welcome画面を表示する。 |
| NotConfigured | アプリケーション設定ファイルが存在しない。 | 空文字 | Workspaceの設定を行い、初期化後にWelcome画面を表示する。 |
| InvalidConfiguration | アプリケーション設定が読み込めない、設定値が不正である、またはariadne.yamlの生成・妥当性検証に失敗した。 | 異常原因 | アプリケーション設定の復旧を行い、Welcome画面を表示する。 |

<!-- prettier-ignore-end -->

予期しないエラーが発生した場合は、初期化結果ではなくerrorを返却する。

## 3. Workspace Setup

Workspaceの設定は、以下のSetup Modeに従って行う。

<!-- prettier-ignore-start -->

| Setup Mode | 処理 |
| --- | --- |
| New | 指定されたディレクトリにWorkspaceを生成する。 |
| Existing | 指定された既存のWorkspaceを利用する。 |

<!-- prettier-ignore-end -->

## 4. Error Messages

<!-- prettier-ignore-start -->

| 発生条件 | Message |
| --- | --- |
| LOCALAPPDATAが未設定 | 環境変数LOCALAPPDATAが設定されていません。 |
| LOCALAPPDATAが絶対パスではない | 環境変数LOCALAPPDATAに絶対パスが設定されていません。 |
| ARIADNE_DEV_USER_AREAが未設定 | 環境変数ARIADNE_DEV_USER_AREAが設定されていません。 |
| ARIADNE_DEV_USER_AREAが絶対パスではない | 環境変数ARIADNE_DEV_USER_AREAに絶対パスが設定されていません。 |
| configure.yamlの読み込み・解析失敗 | configure.yamlが読み込めません。 |
| WorkspacePathが未設定または絶対パスではない | WorkspacePathが不正です。 |
| ariadne.yamlの生成失敗 | ariadne.yamlを作成できません。 |
| ariadne.yamlが存在しない | ariadne.yamlが存在しません。 |
| ariadne.yamlの読み込み・解析失敗、構造不正 | ariadne.yamlを読み込めません。 |
| Schema Versionが未対応 | ariadne.yamlのSchema Versionに対応していません。 |
| Business Modelへの変換時の業務ルール違反 | ariadne.yamlのデータ内容が不正です。 |
| 予期しないエラー | 予期しないエラーが発生しました。 |

<!-- prettier-ignore-end -->
