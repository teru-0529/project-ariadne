# Shell — Behavior Map

<!-- markdownlint-disable MD033 -->

## B001：Welcome画面を表示する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Preceding Behavior | B004 / Normal |
| Results | **Normal**<br>・Feature AreaにWelcome画面を表示する。<br>・Primary Navigationを未選択状態で表示する。<br>・FooterにApp Versionバッジを表示する。<br>・FooterにCopyrightを表示する。 |

<!-- prettier-ignore-end -->

## B002：Version詳細情報を表示する

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | AriadneShellが表示されている。 |
| User Action | FooterのApp Versionバッジをクリックする。 |
| Results | **Normal**<br>・Version詳細情報のポップアップを表示する。<br>・App Version、Release Date、Schema Versionを表示する。 |

<!-- prettier-ignore-end -->

## B004：アプリケーションを立ち上げる

<!-- prettier-ignore-start -->

| 項目 | 内容 |
| --- | --- |
| Precondition | なし |
| User Action | アプリケーションを起動する。 |
| Results | **Normal**<br>Condition：ユーザー領域およびWorkspaceが確定し、ariadne.yamlの妥当性が確認されている。<br>Succeeding Behavior：B001 |

<!-- prettier-ignore-end -->
