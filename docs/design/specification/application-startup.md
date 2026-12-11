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

WorkspaceパスはWorkspaceの初期化時に確定し、初期化完了後はアプリケーションの実行中に変更しない。

アプリケーション起動時にアプリケーション設定を読み込む。

初期化結果はStatusとMessage（文字列）で構成する。

<!-- prettier-ignore-start -->

| Status | 条件 | Message | 処理 |
| --- | --- | --- | --- |
| Ready | Workspaceの初期化に成功した。 | 空文字 | Welcome画面を表示する。 |
| SetupRequired | Workspaceの設定・復旧が必要である。 | 空文字または異常原因 | 起動時モーダルを表示する。 |

<!-- prettier-ignore-end -->

予期しないエラーが発生した場合は、初期化結果ではなくerrorを返却する。

## 3. Workspace Setup

Workspaceの設定は、以下のいずれかの操作によって行う。

<!-- prettier-ignore-start -->

| 操作 | 処理 |
| --- | --- |
| 新規作成 | 選択されたフォルダに`ariadne.yaml`を新規作成し、Workspaceを初期化する。既存の`ariadne.yaml`は上書きしない。 |
| 既存Workspaceの選択 | 選択された`ariadne.yaml`を読み込み、Workspaceを初期化する。 |

<!-- prettier-ignore-end -->

いずれの操作でも、Workspaceの初期化に成功した後、対象のWorkspaceパスをアプリケーション設定に保存する。

初期化結果は第2章の定義に従う。

## 4. Error Messages

<!-- prettier-ignore-start -->

| 発生条件 | Message |
| --- | --- |
| LOCALAPPDATAが未設定 | 環境変数LOCALAPPDATAが設定されていません。 |
| LOCALAPPDATAが絶対パスではない | 環境変数LOCALAPPDATAに絶対パスが設定されていません。 |
| ARIADNE_DEV_USER_AREAが未設定 | 環境変数ARIADNE_DEV_USER_AREAが設定されていません。 |
| ARIADNE_DEV_USER_AREAが絶対パスではない | 環境変数ARIADNE_DEV_USER_AREAに絶対パスが設定されていません。 |
| ariadne.yamlの書き込み失敗 | ariadne.yamlを保存できません。 |
| ariadne.yamlが既に存在する | ariadne.yamlが既に存在します。 |
| ariadne.yamlが存在しない | ariadne.yamlが存在しません。 |
| ariadne.yamlの読み込み失敗 | ariadne.yamlを読み込めません。 |
| Schema Versionが未対応 | ariadne.yamlのSchema Versionに対応していません。 |
| ariadne.yamlの解析失敗、構造不正、業務ルール違反 | ariadne.yamlのデータ内容が不正です。 |
| 予期しないエラー | 予期しないエラーが発生しました。 |

<!-- prettier-ignore-end -->

configure.yamlが存在しない場合は正常な初期状態として扱い、SetupRequiredのMessageは空文字とする。

## 5. Workspace Initialization Modal

<!-- prettier-ignore-start -->

| 表示項目 | SetupRequired | 予期しないエラー |
| --- | --- | --- |
| タイトル | Workspace Initialization | Workspace Initialization |
| Message | 初期化結果のMessage（空文字の場合は非表示） | 非表示 |
| 操作案内 | Workspaceを新規作成するか、既存のWorkspaceを選択してください。 | 予期しないエラーが発生しました。アプリケーションを終了し、原因を確認してください。 |
| 新規作成ボタン | 表示 | 非表示 |
| 既存Workspaceの選択ボタン | 表示 | 非表示 |
| 終了ボタン | 表示 | 表示 |

<!-- prettier-ignore-end -->

モーダルは、閉じるボタン、Escキー、モーダル外のクリックでは閉じられない。

<!-- prettier-ignore-start -->

| 操作 | 処理 |
| --- | --- |
| 新規作成 | OS標準のフォルダ選択ダイアログを表示する。選択確定後、Workspaceの新規作成・初期化を行う。 |
| 既存Workspaceの選択 | OS標準のファイル選択ダイアログを表示する。`ariadne.yaml`の選択確定後、Workspaceの読み込み・初期化を行う。 |
| 終了 | アプリケーションを終了する。 |

<!-- prettier-ignore-end -->

- 選択をキャンセルした場合は、モーダルの表示内容を変更しない。
- ダイアログの表示中および選択確定後の処理中は、モーダルのすべてのボタンを無効化する。

### 初期化結果に応じた動作

<!-- prettier-ignore-start -->

| 初期化結果 | 処理 |
| --- | --- |
| Ready | モーダルを閉じ、Welcome画面を表示する。 |
| SetupRequired | 同じモーダルのMessageを更新し、再操作を可能とする。 |
| 予期しないエラー | Messageを非表示とし、操作案内を切り替え、終了のみを可能とする。 |

<!-- prettier-ignore-end -->
