# Function List

<!-- prettier-ignore-start -->

| Function ID | Function | Name | Description | Error Pattern | Behavior ID | Behavior |
| --- | --- | --- | --- | --- | --- | --- |
| F001 | `GetApplicationInfo` | アプリケーション情報取得 | App Version、Release Date、Schema Version、Environmentを返却する。 | なし | B001 | Welcome画面を表示する |
| F002 | `InitializeWorkspace` | Workspace初期化 | アプリケーション設定の有無を確認し、存在する場合は読み込む。初期化結果（Status・Message）を返却する。 | なし | B004 | アプリケーションを立ち上げる |
| F003 | `InitializeWorkspaceWithSetup` | Workspace設定・初期化 | 指定されたSetup Modeに従ってWorkspaceの設定を行い、初期化結果（Status・Message）を返却する。 | 未対応のSetup Mode、不正なSetup Mode | B004 | アプリケーションを立ち上げる |
| F004 | `GetWorkspaceConfiguration` | Workspace設定情報取得 | Workspaceパスを返却する。 | なし | B003 | Workspace情報を表示する |

<!-- prettier-ignore-end -->
