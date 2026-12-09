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

## B007：Workspaceを切り替える

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Config画面が表示されている。 |
| User Action | 既存Workspaceの選択を実行し、OSダイアログで`ariadne.yaml`を選択する。 |
| Results | **Normal**<br>・Config画面を維持する。<br>・Workspace情報を更新する。<br>・Success Toastを表示する。<br>**Error**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Error Toastを表示する。 |

<!-- prettier-ignore-end -->

## B008：Workspaceを新規作成する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Config画面が表示されている。 |
| User Action | 新規作成を選択し、OSダイアログでフォルダを選択する。 |
| Results | **Normal**<br>・Config画面を維持する。<br>・Workspace情報を更新する。<br>・Success Toastを表示する。<br>**Error**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Error Toastを表示する。 |

<!-- prettier-ignore-end -->

## B009：Workspaceをリセットする

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | Config画面が表示されている。 |
| User Action | リセットを選択し、確認モーダルでリセットを確定する。 |
| Results | **Normal**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Success Toastを表示する。<br>**Error**<br>・Config画面を維持する。<br>・Workspace情報を維持する。<br>・Error Toastを表示する。 |

<!-- prettier-ignore-end -->
