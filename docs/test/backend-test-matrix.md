# Backend Test Matrix

Test Code欄のパスは `app/backend/test/` を起点とする。

<!-- prettier-ignore-start -->

| Tested | Function ID | Test Pattern | Test Required | Reason | Test Method | Test Code |
| :---: | --- | --- | --- | --- | --- | --- |
| ☑ | F001 | Normal | Yes | |  | `config/config_test.go` |
| ☑ | F002 | Normal | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（configure.yaml不存在） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（configure.yaml読み込み失敗） | Yes |  | configure.yamlと同名のディレクトリを作成 | `config/config_test.go` |
| ☑ | F002 | Error（configure.yaml形式不正） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（Workspaceパス未設定） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（相対パス） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（ariadne.yaml不存在） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（ariadne.yaml読み込み失敗） | Yes |  | ariadne.yamlと同名のディレクトリを作成 | `config/config_test.go` |
| ☑ | F002 | Error（ariadne.yaml形式不正） | Yes |  |  | `config/config_test.go` |
| ☑ | F002 | Error（ariadne.yaml構造不正） | Yes |  | 必須属性が欠落したYAMLを作成 | `config/config_test.go` |
| ☑ | F002 | Error（データ内容不正） | Yes |  | ServiceのIDに不正な値を設定 | `config/config_test.go` |
| ☑ | F002 | Error（Schema Version未対応） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Normal（新規設定） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Normal（設定上書き） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Error（Workspaceパス未設定） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Error（相対パス） | Yes |  |  | `config/config_test.go` |
| — | F003 | Error（configure.yaml生成失敗） | No | YAML生成失敗を意図的に発生させることが困難なため。 |  |  |
| ☑ | F003 | Error（ユーザー領域作成失敗） | Yes |  | ユーザー領域と同名のファイルを作成 | `config/config_test.go` |
| ☑ | F003 | Error（configure.yaml保存失敗） | Yes |  | configure.yamlと同名のディレクトリを作成 | `config/config_test.go` |
| ☑ | F003 | Error（ariadne.yaml既存） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Error（Workspace不存在） | Yes |  |  | `config/config_test.go` |
| ☑ | F003 | Error（ariadne.yamlと同名のディレクトリが存在） | Yes |  | ariadne.yamlと同名のディレクトリを作成 | `config/config_test.go` |
| — | F003 | Error（ariadne.yaml生成失敗） | No | YAML生成失敗を意図的に発生させることが困難なため。 |  |  |
| ☑ | F004 | Normal | Yes | |  | `config/config_test.go` |
| ☑ | F005 | Normal | Yes |  |  | `config/config_test.go` |
| ☑ | F005 | Error（ファイルパス未設定） | Yes |  |  | `config/config_test.go` |
| ☑ | F005 | Error（相対パス） | Yes |  |  | `config/config_test.go` |
| ☑ | F005 | Error（ファイル名不正） | Yes |  |  | `config/config_test.go` |
| — | F007 | Normal | No | 実機確認で検証するため。 |  |  |
| — | F007 | Error | No | 実機確認で検証するため。 |  |  |
| ☐ | F008 | Normal | Yes | | | `config/config_test.go` |
| ☐ | F008 | Error（ariadne.yaml書き込み失敗） | Yes | | ariadne.yamlを同名のディレクトリに置き換える | `config/config_test.go` |
| — | F008 | Error（ariadne.yaml生成失敗） | No | YAML生成失敗を意図的に発生させることが困難なため。 | | |

<!-- prettier-ignore-end -->
