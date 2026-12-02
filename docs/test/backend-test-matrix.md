# Backend Test Matrix

Test Code欄のパスは `app/backend/test/` を起点とする。

<!-- prettier-ignore-start -->

| Tested | Function ID | Test Pattern | Test Required | Reason | Test Method | Test Code |
| :---: | --- | --- | --- | --- | --- | --- |
| ☑ | F001 | Normal | Yes | | | `application/application_test.go` |
| ☐ | F002 | Ready | Yes | | 正常なconfigure.yamlを作成 | `application/application_test.go` |
| ☐ | F002 | NotConfigured（未作成） | Yes | | ユーザー領域を作成しない | `application/application_test.go` |
| ☐ | F002 | NotConfigured（同名ディレクトリ） | Yes | | configure.yamlと同名のディレクトリを作成 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（YAML形式不正） | Yes | | 不正なYAMLを作成 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（Workspaceパス未設定） | Yes | | Workspaceパスに空文字を設定 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（相対パス） | Yes | | Workspaceパスに相対パスを設定 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（読み込み失敗） | No | ファイル読み込み失敗を意図的に発生させるための環境構築コストを考慮し、対象外とする。 | | |
| ☐ | F003 | Ready（新規作成） | Yes | | ユーザー領域を作成せず、Setup ModeにNewを指定 | `application/application_test.go` |
| ☐ | F003 | Ready（上書き） | Yes | | configure.yamlを作成し、Setup ModeにNewを指定 | `application/application_test.go` |
| ☐ | F003 | Error（Existing未対応） | No | 暫定処理であり、Feature 2で正式な処理を実装するため。 | | |
| ☐ | F003 | Error（Setup Mode不正） | Yes | | 不正なSetup Modeを指定 | `application/application_test.go` |
| ☐ | F003 | InvalidConfiguration（保存失敗） | Yes | | configure.yamlと同名のディレクトリを作成し、Setup ModeにNewを指定 | `application/application_test.go` |
| ☐ | F004 | Normal | Yes | | | `application/application_test.go` |

<!-- prettier-ignore-end -->
