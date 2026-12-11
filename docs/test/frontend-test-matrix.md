# Frontend Test Matrix

Test Code欄のパスは `app/frontend/src/test/` を起点とする。

<!-- prettier-ignore-start -->

| Tested | Behavior ID | Result Pattern | Test Required | Reason | Precondition | Test Method | Test Code |
| :---: | --- | --- | --- | --- | --- | --- | --- |
| ☑ | B001 | Normal | Yes | | なし | | `shell/shell.test.ts` |
| ☑ | B002 | Normal | Yes | | B001 / Normal | | `shell/shell.test.ts` |
| ☑ | B003 | Normal | Yes | | B001 / Normal | | `config/config.test.ts` |
| — | B004 | All | No | アプリケーション起動時の動作は手動検証する。 | | | |
| — | B005 | All | No | Workspace新規作成時の動作は手動検証する。 | | | |
| — | B006 | All | No | 既存Workspace選択時の動作は手動検証する。 | | | |
| — | B007 | All | No | Workspaceリセット時の動作は手動検証する。 | | | |
| ☐ | B009 | Normal | Yes | | B003 / Normal | | `config/config.test.ts` |
| ☐ | B009 | Error | Yes | | B003 / Normal | | `config/config.test.ts` |

<!-- prettier-ignore-end -->
