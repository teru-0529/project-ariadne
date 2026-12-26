# Frontend Architecture

## 1. Architecture Principles

Frontendは、Business Modelが表現する業務概念に基づく表示・操作を担う。Backendのモデル全体の整合性保証とは区別し、Frontendでは画面・操作に必要な入力検証と状態管理を行う。

- **責務による分離**：アプリケーション・Feature・画面の制御と、ARIADNE共通UIの表示構造を分ける。
- **正本の明確化**：現在の入力値はField、現在画面情報はContextなど、情報ごとに状態の所有者を定める。同じ状態を複数箇所で独立して保持しない。
- **業務モデルと接続形式の分離**：Frontend Domain Modelを用い、画面・入力処理がWails生成モデルへ直接依存することを避ける。
- **責務に基づく共通化**：共通化そのものを目的としない。共通UIの内部で完結する振る舞いは共通UI自身が管理してよい。

## 2. Component Structure

### Application / Shell

<!-- prettier-ignore-start -->

| 構成要素 | 責務 |
| --- | --- |
| Frontend Entry Point | アプリケーション固有情報の取得、Appの生成 |
| `App` | アプリケーションのルートコンポーネント |
| `Shell` | Feature選択、Feature間の離脱調整、初期化完了状態の管理、通知要求の中継などのアプリケーション全体の制御 |
| `AriadneShell` | アプリケーション共通の表示構造、アプリケーション固有情報の表示、通知内容と表示状態の管理 |

<!-- prettier-ignore-end -->

Workspace初期化は独立したInitialization Featureが担う。Initialization Featureは起動時のFeatureとして扱い、Primary Navigationの選択肢には含めない。

ShellはInitialization Featureから初期化完了の通知を受け、アプリケーション共通UIの利用可能状態をAriadneShellに伝える。

### Management / Page / Entry・ListTable・View / Field

Feature内の構造階層は、次のとおりとする。

```text
Management
└── Page
    └── Entry / ListTable / View
        └── Field
```

Entry・ListTable・Viewは同じ階層に位置し、画面の用途に応じて用いる。各階層の具体的な部品は、対応するARIADNE共通構造部品を利用する。

<!-- prettier-ignore-start -->

| Feature側の構成要素 | Feature側の責務 | 対応する共通構造部品とその責務 |
| --- | --- | --- |
| `Management` | Feature内の画面遷移、Context管理、離脱確認、画面データの再取得、操作結果の通知要求の中継 | `AriadneManagement`：Side NavigationとPage領域の共通表示構造 |
| `Page` | 画面固有の操作・状態、Backend操作の要求準備・実行、操作結果の判断・通知、画面遷移要求 | `AriadnePage`：タイトル、操作領域、コンテンツ領域などの共通ページ枠 |
| `Entry` | 入力項目の構成、入力モデル・Validationとの連携 | `AriadneForm`：共通Form UI、Submit確認UIとその内部の表示制御 |
| `ListTable` / `View` | 一覧・参照に関するFeature固有の情報と操作判断 | `AriadneListTable` / `AriadneView`：共通表示構造とイベント通知 |
| `Field` | 入力値、単項目Validity、入力・検証に関する具体的な振る舞い | `AriadneField`：共通表示構造とエラー表示。Validityは保持しない |

<!-- prettier-ignore-end -->

Pageは描画専用ではない。画面固有のBackend操作はPageが担い、登録・更新では入力モデルから要求を準備して実行する。Pageは操作結果を判断し、必要に応じて結果の通知および画面遷移を要求する。Managementは個々の操作内容に依存せず、画面遷移と画面状態の管理を担う。

`AriadnePage`はコンテンツ領域を提供し、縦・横のスクロールは`AriadneForm`、`AriadneListTable`、`AriadneView`が担当する。

### ARIADNE共通構造部品と共通利用部品

ARIADNE共通部品は、**Featureの構造階層に対応する共通構造部品**と、**階層に依存せず利用する共通利用部品**に分けて整理する。

- **共通構造部品**：`AriadneShell`、`AriadneManagement`、`AriadnePage`、`AriadneForm`、`AriadneListTable`、`AriadneView`、`AriadneField`など。各階層の具体的な部品と組み合わせて、共通の表示構造を提供する。
- **共通利用部品**：`AriadneSideNavigation`、`AriadneModal`、`AriadneToast`、`AriadneToggle`、`AriadnePrimaryNavigation`、`AriadneButton`、`AriadneWelcome`など。Featureの構造階層そのものを表すものではなく、必要な場所から利用する。

Fieldには、`TextField`などの汎用Fieldと、`TaskStatusField`などのFeature固有Fieldがある。汎用Fieldで対応できる場合はそれを利用し、業務固有の入力・検証が必要な場合は固有Fieldを設ける。どちらもFeature側の入力・Validationに関する責務を担う。

`AriadneField`は、以下の4つの表示形態を持つ。

<!-- prettier-ignore-start -->

| Variant | 用途 |
| --- | --- |
| `reference` | 参照項目 |
| `edit` | 入力項目 |
| `cell-reference` | 表形式の参照項目 |
| `cell-edit` | 表形式の入力項目 |

<!-- prettier-ignore-end -->

汎用FieldおよびFeature固有Fieldは、用途に応じてこれらの表示形態を利用する。

共通部品を一律に「制御を持たない部品」とはしない。`AriadneModal`はConfirm／Cancelや二重実行防止などModal内部の制御を担い、`AriadneForm`はSubmit確認UIと内部制御を担う。`AriadneToast`は表示時間および表示終了の条件を管理し、終了を通知する。通知内容と表示状態は`AriadneShell`が管理する。`AriadnePage`はToggle等を配置する領域を提供するが、現在のモードや保存・キャンセルの判断はFeatureが管理する。

共通部品と具体的な部品の境界は、見た目の類似性ではなく責務に基づいて定める。

### Icon Usage

アイコンライブラリにはLucide（`@lucide/svelte`）を使用する。

- アイコンは操作や状態の意味を伝えるために使用し、装飾目的では使用しない。
- 同じ意味には同じアイコンを使用する。
- サイズ・色・線幅の統一性を維持する。
- アイコンだけでは意味が伝わりにくい場合は、テキストを併記する。
- 必要なアイコンは`@lucide/svelte/icons/*`から直接importする。
- 型情報の取得には`@lucide/svelte`からの`import type`を使用してよい。

## 3. Frontend Models & Validation

### Frontend Domain Model

Frontend Domain Modelは、Backendから取得した情報をFrontend側の業務概念として表す。

Frontend Domain ModelはWails生成モデルに依存せず、Wails生成モデルからの変換はStoreが担う。

Frontend Domain Modelは取得時点のデータを表現し、業務概念に基づく情報の導出や判定を担う。

命名規則は`<業務概念>`とし、`Task`、`Element`、`Table`など、業務概念そのものを名前とする。`Model`接尾辞は付けない。

### Frontend Input Model

Frontend Input Modelは個々のFieldを参照し、入力全体のValidityや変更差分をリアクティブに集約・導出する。**現在の入力値の正本は各Field**であり、Frontend Input Modelが同じ現在値を別途保持することはしない。

命名規則は`<業務概念>Input`とし、`TaskInput`、`ElementInput`、`TableInput`など、対応する業務概念に`Input`を付ける。

### Single / Correlation Validation

**Validatorはチェック処理のみを担い、呼び出し元がValidityを保持する。** この責務分担はSingle ValidationとCorrelation Validationに共通する。

<!-- prettier-ignore-start -->

| 区分 | チェック処理 | 呼び出し元・Validityの保持 |
| --- | --- | --- |
| Single Validation | Validator | Field |
| Correlation Validation | Validator | Entry／RowEntry |

<!-- prettier-ignore-end -->

Single ValidationではFieldがValidatorを呼び出して結果を保持する。Correlation ValidationではEntry、表形式編集ではRowEntryがValidatorを呼び出して結果を保持する。Validator自身はValidityの状態を保持しない。

この分離には、相関チェックが複数存在する場合に、判定ごとに状態を持つValidatorインスタンスを設けることによるメモリ・性能上の懸念を避ける意図もある。Validatorの具体的なインスタンス生成方式までは、ここでは固定しない。

汎用Validation基盤は共通的な判定の仕組みを提供し、具体的な業務ルールはFeature固有のValidatorに置く。入力モデルはFieldおよびEntry／RowEntryが保持する結果を参照し、入力全体の成立状態を導出する。

## 4. State Management

### Context

ContextはFeature内の画面状態の正本となり、画面識別・表示対象などの画面情報（Screen）と、画面を成立させるStoreを管理する。

ManagementがContextを生成し、Contextが画面に必要なStoreを生成・保持する。ManagementおよびPageはContextを通じてStoreのデータを参照する。

ManagementとPageが同じデータを必要とする場合は、Contextが保持する同一のStoreを参照する。Side NavigationとPageで共通のデータを使用する場合も、個別にStoreを生成・保持しない。

Contextは、現在の画面状態（active）と遷移先の準備状態（prepared）を分離して管理する。ScreenとStoreは一体の状態として扱い、準備が成功した場合のみ現在の画面状態を置き換える。準備中および準備失敗時は、現在の画面状態を変更しない。

### Store

Storeは業務概念を単位として構成し、Backendからのデータ取得、Frontend Domain Modelへの変換、取得結果の保持を担う。

Storeは非同期Factoryによって生成し、取得時点のデータを保持する。

Feature内では、ContextがNavigationによって必要なStoreを生成し、ScreenとStoreを一体として切り替える。

ただし、**すべての画面にStoreを必須とはしない**。Backend取得データを前提としない新規作成画面などでは、画面の性質に応じてStoreの要否を判断する。

### 状態の所有者

<!-- prettier-ignore-start -->

| 情報 | 正本・状態の所有者 |
| --- | --- |
| 現在画面情報 | Context |
| Side Navigationの選択状態 | Contextの現在画面情報からManagementが導出 |
| Backendから取得したデータ | Store |
| 入力中の現在値 | Field |
| 単項目Validity | Field |
| 相関Validity | Entry／RowEntry |
| 通知内容・表示状態 | AriadneShell |
| Toastの表示時間・表示終了条件 | AriadneToast |

<!-- prettier-ignore-end -->

Side Navigationの選択状態は独立した状態として保持せず、Contextが保持する現在のScreenからManagementが導出する。Pageの表示とSide Navigationの選択状態は、同じScreenに基づいて決定する。

Frontend Domain Modelは取得データを業務概念として表現し、入力モデルはField等の状態を集約する。これらの役割を、状態の重複保持と混同しない。

## 5. Data Flow

### Backend取得から初期表示まで

1. StoreがWails Bindingを直接呼び出し、Backendからデータを取得する。
2. StoreがWails生成モデルからFrontend Domain Modelへの変換を行う。
3. Storeが変換後のFrontend Domain Modelを保持する。
4. PageやEntryはFrontend Domain Modelに基づいて表示・操作する。

### Backend操作

Backendへの処理要求は、専用のBindingsを経由して実行する。

BindingsはBackend公開関数の呼び出しと、必要に応じた処理結果のFrontend独自の型への変換を担う。

画面固有のBackend操作はPageがBindingsを通じて実行する。登録・更新においては、Pageが入力モデルを参照して要求を準備する。

PageはBackend操作の成否を判断し、必要に応じて操作結果の通知および画面遷移を要求する。Managementは画面遷移要求を受け、遷移先の準備と画面状態の切替を制御する。

### Operation Result Notification

操作結果の通知には、共通の`OperationResultCallback`を使用する。通知内容は`OperationStatus`（Success／Error）とメッセージで構成する。

PageおよびManagementは`onResult`を通じて操作結果を通知する。ManagementはShellから受け取ったCallbackをPageに渡し、Shellは通知要求をAriadneShellへ中継する。

AriadneShellは通知内容と表示状態を管理し、AriadneToastは通知の表示および表示終了条件を管理する。

## 6. Navigation & Lifecycle

Feature遷移はShellが制御し、Feature内のPage遷移はManagementが制御する。

Feature選択後の初期化処理はManagementが担う。初期化に失敗した場合はWelcome画面を表示し、操作結果の通知を行う。

Page遷移では、Prototypeで成立した **`prepare → commit`** を継続する。初期Pageへの遷移と通常のPage遷移は、共通の遷移処理を利用する。遷移先データの準備に成功した場合のみ画面切替を確定し、失敗時は現在画面と状態を維持する。

離脱確認にはCallback方式を継続する。各画面が必要に応じて離脱可否を判断し、Shell・Management・Pageがそれぞれの責務に従って、離脱確認、遷移先準備、画面切替を連携させる。

Feature離脱時の状態破棄や再選択時の初期化など、個別の画面・Featureの振る舞いは、該当するFeature設計と整合させて具体化する。

### Navigation Request

PageからManagementへの画面遷移要求には`onNavigate`を使用する。遷移先のScreenはPageが指定し、Managementが遷移を制御する。

遷移先を省略した場合は、Contextが保持する現在のScreenを遷移先として扱う。画面遷移と現在画面の再取得には、共通のNavigation処理を使用する。

NavigationではAriadne Statusを更新したうえで、遷移先の画面に必要なStoreを生成する。同一画面への遷移であってもデータを再取得し、操作内容や変更有無によって取得処理を切り替えない。

### Operation Result & Navigation

操作結果の通知と画面遷移要求は、独立したCallbackとして扱う。Pageは操作結果に応じて、必要なCallbackを呼び出す。

<!-- prettier-ignore-start -->

| パターン | 操作結果の通知 | 画面遷移要求 |
| --- | --- | --- |
| 操作失敗 | Error | なし |
| 操作成功後の画面更新・遷移 | Success | あり |
| 画面遷移のみ | なし | あり |

<!-- prettier-ignore-end -->

操作成功後に通知と画面遷移の両方を行う場合は、操作結果を通知した後に画面遷移を要求する。

Backend操作の失敗はPageが扱い、画面遷移の失敗はManagementが扱う。画面遷移の失敗を、先行するBackend操作の失敗として扱わない。

### Side Navigation

Side Navigationの各項目は、項目識別子、表示情報および選択時のCallbackを持つ。Managementは項目ごとのCallbackに遷移要求を定義し、Side Navigationは選択された項目のCallbackを実行する。

Navigation IDとScreenは必ずしも一対一で対応しない。一つのNavigation IDに複数のScreenが対応することを許容する。

ManagementはContextが保持する現在のScreenからNavigation IDを導出する。Side Navigationの選択状態とPageの表示は、Contextのcommitによって確定したScreenに基づいて決定する。

## 7. Design Boundaries & Evolution

本書はFrontendの共通構造と責務分担を記録する。具体的なディレクトリ構成、クラス、公開関数、状態連携の実装方法は、必要な設計の段階で確定する。

Excelライクな編集、コピー＆ペースト、ListTable拡張、Page内タブ、Side Navigation拡張などは、Feature固有の設計・検証を進め、その結果に応じて **本書にも必要なアーキテクチャ上の決定事項を追記する**。初版に記載がないことは、将来の追記対象から除外する意味ではない。

モデル間の依存関係や変更整合性など、Frontendだけでは成立しない条件については、Backend・Model側の設計との責務境界を維持する。

## Sources

- [Prototype Phase 6 — Review 05: Architecture](https://github.com/teru-0529/project-ariadne-prototype/issues/50)（A02）
- [Prototype Phase 6 — Review 07: Features](https://github.com/teru-0529/project-ariadne-prototype/issues/52)（F05、F02。Coreへの引継ぎとして参照）
