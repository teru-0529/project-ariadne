# Workspace

Workspaceとは、ARIADNEで管理する設計データの保存先となるフォルダです。

設計データは、Workspace内の[`ariadne.yaml`](ariadne-yaml)に保存されます。

ARIADNEは起動時に設定されたWorkspaceを読み込み、設計データを利用できる状態にします。

利用するWorkspaceは、[初期設定](initialization)時に決定します。
利用するWorkspaceの設定は、利用者ごとの[`configure.yaml`](configure-yaml)に保存されます。

別のWorkspaceを利用する場合は、現在のWorkspaceの設定を解除し、改めて初期設定を行います。

## Workspace情報の確認

プライマリナビゲーションからConfigを選択すると、Workspace情報を確認できます。

![Workspace情報](images/overview.png)

1. **Workspace Path**

   現在利用しているWorkspaceのフォルダパスを表示します。
   この項目を直接変更することはできません。

2. **Workspaceの設定解除**

   現在のWorkspaceの設定を解除します。

## Workspaceの設定解除

1. Config画面の「Workspaceの設定解除」ボタンを押します。

2. 確認画面が表示されます。

   ![設定解除の確認画面](images/reset-confirmation.png)

3. 「設定解除」ボタンを押します。

4. ARIADNEが自動的に再起動し、初期設定画面が表示されます。

   ![初期設定画面](images/initialization.png)

5. Workspaceを新規作成するか、既存のWorkspaceを選択します。

   詳しい操作方法は[初期設定](initialization)を参照してください。

> [!NOTE]
> Workspaceの設定を解除しても、Workspaceのフォルダや`ariadne.yaml`は削除されません。
> 初期設定で同じWorkspaceを選択することもできます。
