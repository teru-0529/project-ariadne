# Backend Test Matrix

Test Code欄のパスは `app/backend/test/` を起点とする。

<!-- prettier-ignore-start -->

| Tested | Function ID | Test Pattern | Test Required | Reason | Test Method | Test Code |
| :---: | --- | --- | --- | --- | --- | --- |
| ☑ | F001 | Normal | Yes | | | `application/application_test.go` |
| ☐ | F002 | Ready | Yes | | 正常なconfigure.yamlを作成 | `application/application_test.go` |
| ☐ | F002 | NotConfigured | Yes | | configure.yamlを作成しない | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（YAML形式不正） | Yes | | 不正なYAMLを作成 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（Workspaceパス未設定） | Yes | | Workspaceパスを省略 | `application/application_test.go` |
| ☐ | F002 | InvalidConfiguration（相対パス） | Yes | | Workspaceパスに相対パスを設定 | `application/application_test.go` |
| ☐ | F002 | Error（読み込み失敗） | Yes | | configure.yamlと同名のディレクトリを作成 | `application/application_test.go` |
| ☐ | F003 | Ready | Yes | | Setup ModeにNewを指定 | `application/application_test.go` |
| ☐ | F003 | Error（Setup Mode不正） | Yes | | 不正なSetup Modeを指定 | `application/application_test.go` |
| ☐ | F003 | Error（保存失敗） | Yes | | configure.yamlと同名のディレクトリを作成 | `application/application_test.go` |
| ☐ | F004 | Normal | Yes | | 正常なconfigure.yamlを読み込む | `application/application_test.go` |

<!-- prettier-ignore-end -->
