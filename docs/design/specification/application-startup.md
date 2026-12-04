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
| Ready | アプリケーション設定が正常に読み込まれた。 | 空文字 | Welcome画面を表示する。 |
| NotConfigured | アプリケーション設定ファイルが存在しない。 | 空文字 | Workspaceの設定を行い、初期化後にWelcome画面を表示する。 |
| InvalidConfiguration | アプリケーション設定が読み込めない、または設定値が不正である。 | 異常原因 | アプリケーション設定の復旧を行い、Welcome画面を表示する。 |

<!-- prettier-ignore-end -->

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
| configure.yamlの保存失敗 | configure.yamlが保存できません。 |

<!-- prettier-ignore-end -->
