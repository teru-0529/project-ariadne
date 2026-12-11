# Function List

<!-- prettier-ignore-start -->

| Function ID | Function | Name | Description | Error Pattern | Behavior ID | Behavior |
| --- | --- | --- | --- | --- | --- | --- |
| F001 | `GetApplicationInfo` | アプリケーション情報取得 | App Version、Release Date、Schema Version、Environmentを返却する。 | なし | B001 | Welcome画面を表示する |
| F002 | `InitializeWorkspace` | Workspace初期化 | アプリケーション設定およびWorkspaceの読み込み・妥当性検証を行う。初期化結果（Status・Message）を返却する。 | 予期しないエラー | B004 | アプリケーションを立ち上げる |
| F003 | `CreateWorkspace` | Workspace新規作成 | 指定されたフォルダにWorkspaceを新規作成し、初期化を行う。初期化結果（Status・Message）を返却する。 | 予期しないエラー | B005 | Workspaceを新規作成する |
| F004 | `GetWorkspaceConfiguration` | Workspace設定情報取得 | Workspaceパスを返却する。 | なし | B003 | Workspace情報を表示する |
| F005 | `OpenWorkspace` | 既存Workspace選択 | 指定された`ariadne.yaml`を読み込み、Workspaceの初期化を行う。初期化結果（Status・Message）を返却する。 | 予期しないエラー | B006 | 既存Workspaceを選択する |
| F006 | `Log` | ログ出力 | 指定されたLevel・MessageでFrontendのログを出力する。 | なし | | |
| F007 | `ResetWorkspace` | Workspace設定解除 | Workspaceの設定を解除し、アプリケーションを再起動する。 | 予期しないエラー | B007 | Workspaceをリセットする |
| F008 | `ResetAriadne` | ARIADNE設計データ初期化 | ARIADNEの設計データを初期化する。 | 設計データの保存失敗、予期しないエラー | B009 | ARIADNEの設計データをリセットする |

<!-- prettier-ignore-end -->
