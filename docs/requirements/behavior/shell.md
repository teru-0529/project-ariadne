# Shell — Behavior Map

<!-- markdownlint-disable MD033 -->

## B001：Welcome画面を表示する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Preceding Behavior | B004 / Ready、B005 / Ready、B006 / Ready |
| Results | **Normal**<br>・Feature AreaにWelcome画面を表示する。<br>・Primary Navigationを未選択状態で表示する。<br>・FooterにApp Versionバッジを表示する。<br>・FooterにCopyrightを表示する。 |

<!-- prettier-ignore-end -->

## B002：Version詳細情報を表示する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Workspaceの初期化が完了している。 |
| User Action | FooterのApp Versionバッジをクリックする。 |
| Results | **Normal**<br>・Version詳細情報のポップアップを表示する。<br>・App Version、Release Date、Schema Versionを表示する。 |

<!-- prettier-ignore-end -->

## B004：アプリケーションを立ち上げる

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | なし |
| User Action | アプリケーションを起動する。 |
| Results | **Ready**<br>Condition：Workspaceの初期化に成功した。<br>Succeeding Behavior：B001<br><br>**SetupRequired**<br>Condition：Workspaceの設定・復旧が必要である。<br>・起動時モーダルを表示する。<br>・新規作成・既存Workspaceの選択・終了を可能とする。<br>Succeeding Behavior：B005、B006<br><br>**Unexpected Error**<br>Condition：予期しないエラーが発生した。<br>・起動時モーダルを表示する。<br>・終了のみを可能とする。 |

<!-- prettier-ignore-end -->

## B005：Workspaceを新規作成する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | 起動時モーダルが表示され、新規作成操作が可能である。 |
| User Action | 新規作成を選択し、フォルダを選択する。 |
| Results | **Ready**<br>Condition：Workspaceの作成・初期化に成功した。<br>・起動時モーダルを閉じる。<br>Succeeding Behavior：B001<br><br>**SetupRequired**<br>Condition：Workspaceの設定・復旧が必要である。<br>・起動時モーダルのメッセージを更新する。<br>・新規作成・既存Workspaceの選択・終了を可能とする。<br>Succeeding Behavior：B005、B006<br><br>**Unexpected Error**<br>Condition：予期しないエラーが発生した。<br>・起動時モーダルのMessageを非表示とし、操作案内を切り替える。<br>・終了のみを可能とする。 |

<!-- prettier-ignore-end -->

## B006：既存Workspaceを選択する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | 起動時モーダルが表示され、既存Workspaceの選択操作が可能である。 |
| User Action | 既存Workspaceの選択を実行し、`ariadne.yaml`を選択する。 |
| Results | **Ready**<br>Condition：既存Workspaceの読み込み・初期化に成功した。<br>・起動時モーダルを閉じる。<br>Succeeding Behavior：B001<br><br>**SetupRequired**<br>Condition：Workspaceの設定・復旧が必要である。<br>・起動時モーダルのメッセージを更新する。<br>・新規作成・既存Workspaceの選択・終了を可能とする。<br>Succeeding Behavior：B005、B006<br><br>**Unexpected Error**<br>Condition：予期しないエラーが発生した。<br>・起動時モーダルのMessageを非表示とし、操作案内を切り替える。<br>・終了のみを可能とする。 |

<!-- prettier-ignore-end -->
