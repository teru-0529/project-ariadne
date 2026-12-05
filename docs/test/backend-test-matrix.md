# Backend Test Matrix

Test Code欄のパスは `app/backend/test/` を起点とする。

<!-- prettier-ignore-start -->

| Tested | Function ID | Test Pattern | Test Required | Reason | Test Method | Test Code |
| :---: | --- | --- | --- | --- | --- | --- |
| ☐ | F001 | Normal | Yes | |  | `config/config_test.go` |
| ☐ | F002 | Ready | Yes | | 正常なconfigure.yamlおよびariadne.yamlを作成 | `config/config_test.go` |
| ☐ | F002 | NotConfigured（未作成） | Yes | | ユーザー領域を作成しない | `config/config_test.go` |
| ☐ | F002 | NotConfigured（同名ディレクトリ） | Yes | | configure.yamlと同名のディレクトリを作成 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（configure.yaml形式不正） | Yes | | 不正なconfigure.yamlを作成 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（Workspaceパス未設定） | Yes | | Workspaceパスに空文字を設定 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（相対パス） | Yes | | Workspaceパスに相対パスを設定 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（configure.yaml読み込み失敗） | No | ファイル読み込み失敗を意図的に発生させるための環境構築コストを考慮し、対象外とする。 | | |
| ☐ | F002 | InvalidConfiguration（ariadne.yaml不存在） | Yes | | ariadne.yamlを作成しない | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（ariadne.yaml形式不正） | Yes | | 不正なYAMLを作成 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（ariadne.yaml構造不正） | Yes | | 必須属性が欠落したYAMLを作成 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（Title不正） | Yes | | Titleに不正な値を設定 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（Schema Version未対応） | Yes | | Schema Versionに1を設定 | `config/config_test.go` |
| ☐ | F002 | InvalidConfiguration（データ内容不正） | Yes | | ServiceのIDに不正な値を設定 | `config/config_test.go` |
| ☐ | F003 | Ready（新規作成） | Yes | | ユーザー領域を作成せず、Setup ModeにNewを指定 | `config/config_test.go` |
| ☐ | F003 | Ready（上書き） | Yes | | configure.yamlを作成し、Setup ModeにNewを指定 | `config/config_test.go` |
| ☐ | F003 | Ready（Existing） | Yes | | 正常なariadne.yamlを配置したWorkspaceを指定し、Setup ModeにExistingを指定 | `config/config_test.go` |
| ☐ | F003 | Error（Setup Mode不正） | Yes | | 不正なSetup Modeを指定 | `config/config_test.go` |
| ☐ | F003 | Error（configure.yaml保存失敗） | Yes | | configure.yamlと同名のディレクトリを作成し、Setup ModeにNewを指定 | `config/config_test.go` |
| ☐ | F003 | InvalidConfiguration（ariadne.yaml生成失敗） | Yes | | ariadne.yamlと同名のディレクトリを作成し、Setup ModeにNewを指定 | `config/config_test.go` |
| ☐ | F003 | InvalidConfiguration（ariadne.yaml不存在） | Yes | | ariadne.yamlが存在しないWorkspaceを指定し、Setup ModeにExistingを指定 | `config/config_test.go` |
| ☐ | F004 | Normal | Yes | |  | `config/config_test.go` |

<!-- prettier-ignore-end -->
