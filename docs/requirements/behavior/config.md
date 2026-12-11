# Config — Behavior Map

<!-- markdownlint-disable MD033 -->

## B003：Workspace情報を表示する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | AriadneShellが表示されている。 |
| User Action | Primary NavigationのConfigを選択する。 |
| Results | **Normal**<br>・Config画面を表示する。<br>・Primary NavigationのConfigを選択状態で表示する。<br>・Workspaceパスを表示する。 |

<!-- prettier-ignore-end -->

## B007：Workspaceをリセットする

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Config画面が表示されている。 |
| User Action | Workspaceをリセットし、確認モーダルで実行を確定する。 |
| Results | **Normal**<br>・Welcome画面を表示する。<br>・Workspace初期設定モーダルを表示する。<br>**Error — Workspace設定の解除失敗**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Error Toastを表示する。<br>**Error — アプリケーションの再起動失敗**<br>・エラーダイアログを表示する。<br>・ユーザーによる確認後、アプリケーションを終了する。 |

<!-- prettier-ignore-end -->

## B009：ARIADNEの設計データをリセットする

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Config画面が表示されている。 |
| User Action | ARIADNEの設計データをリセットし、確認モーダルで実行を確定する。 |
| Results | **Normal**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Success Toastを表示する。<br>**Error**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Error Toastを表示する。 |

<!-- prettier-ignore-end -->
