# Function List

<!-- prettier-ignore-start -->

| Function ID | Function | Name | Description | Error Pattern | Behavior ID | Behavior |
| --- | --- | --- | --- | --- | --- | --- |
| F001 | `GetApplicationInfo` | アプリケーション情報取得 | App Version、Release Date、Schema Version、Environmentを返却する。 | なし | B001 | Welcome画面を表示する |
| F002 | `InitializeWorkspace` | Workspace初期化 | アプリケーション設定の有無を確認し、存在する場合は設定の読み込みおよびWorkspaceの妥当性検証を行う。初期化結果（Status・Message）を返却する。 | 予期しないエラー | B004 | アプリケーションを立ち上げる |
| F003 | `InitializeWorkspaceWithSetup` | Workspace設定・初期化 | 指定されたSetup Modeに従ってWorkspaceの新規生成または既存Workspaceの設定を行い、Workspaceの妥当性を検証する。初期化結果（Status・Message）を返却する。 | 予期しないエラー | B004 | アプリケーションを立ち上げる |
| F004 | `GetWorkspaceConfiguration` | Workspace設定情報取得 | Workspaceパスを返却する。 | なし | B003 | Workspace情報を表示する |

<!-- prettier-ignore-end -->
