# ARIADNEの初期設定

ARIADNEを利用するには、最初にWorkspaceを設定する必要があります。

Workspaceとは、ARIADNEで管理する設計データの保存先となるフォルダです。詳しくは[Workspace](workspace)を参照してください。

初期設定画面では、Workspaceを新規作成するか、既存のWorkspaceを選択します。

![初期設定フロー](images/flow.png)

## 初期設定画面

![初期設定画面](images/overview.png)

1. **マニュアルアイコン**

   初期設定のマニュアルを表示します。

2. **メッセージ**

   初期設定が必要となった理由を表示します。

3. **新規作成**

   Workspaceを新規作成します。

4. **既存Workspaceの選択**

   既存のWorkspaceを選択します。

5. **終了**

   ARIADNEを終了します。

### メッセージの説明

初期設定画面にメッセージが表示された場合は、以下の内容を確認してください。

| メッセージ                           | 原因                                                  | 対処方法                                                |
| ------------------------------------ | ----------------------------------------------------- | ------------------------------------------------------- |
| ariadne.yamlが存在しません。         | 設定されたWorkspaceにファイルが存在しない。           | ファイルの所在を確認し、Workspaceを選択し直す。         |
| ariadne.yamlが既に存在します。       | 新規作成先に既存のファイルがある。                    | 別のフォルダを選択するか、既存Workspaceとして選択する。 |
| ariadne.yamlを読み込めません。       | ファイルの読み込みに失敗した。                        | ファイルのアクセス権限などを確認する。                  |
| ariadne.yamlを保存できません。       | ファイルの保存に失敗した。                            | フォルダの書き込み権限などを確認する。                  |
| ariadne.yamlのデータ内容が不正です。 | ファイルの内容が正しくない。                          | ファイルの内容を確認・修正する。                        |
| 非対応のSchema Versionです。         | 使用中のARIADNEが対応していないSchema Versionである。 | 対応するバージョンのARIADNEを使用する。                 |

### 予期しないエラーが発生した場合

![予期しないエラー](images/unexpected-error.png)

予期しないエラーが発生した場合は、Workspaceの新規作成や既存Workspaceの選択を行うことができません。

「終了」ボタンを押してARIADNEを終了し、エラーの原因を確認してください。

## Workspaceを新規作成する

1. 初期設定画面の「新規作成」ボタンを押します。

2. Workspaceの作成先となるフォルダを選択します。

   必要に応じて、新しいフォルダを作成することもできます。

   ![フォルダ選択](images/select-folder.png)

3. 選択したフォルダに[`ariadne.yaml`](ariadne-yaml)が作成されます。

4. 初期設定が完了し、Welcome画面が表示されます。

   ![Welcome画面](images/welcome.png)

> [!NOTE]
> 選択したフォルダに既に`ariadne.yaml`が存在する場合は、上書きされません。
> 別のフォルダを選択するか、既存Workspaceとして選択してください。

## 既存のWorkspaceを開く

1. 初期設定画面の「既存Workspaceの選択」ボタンを押します。

2. 利用するWorkspaceの[`ariadne.yaml`](ariadne-yaml)を選択します。

   ![ファイル選択](images/select-file.png)

3. 選択したファイルが読み込まれます。

4. 初期設定が完了し、Welcome画面が表示されます。

   ![Welcome画面](images/welcome.png)
