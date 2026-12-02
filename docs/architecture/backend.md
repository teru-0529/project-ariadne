# Backend Architecture

## 1. Architecture Principles

Backendは、業務ルール、処理の調整、永続化の責務を分離する。

- 業務ルールはBusiness Modelに集約する。
- Application Serviceは処理を調整し、業務ルールを保持しない。
- アプリケーションの実行環境・設定・状態はAppContextで管理する。
- 業務データの永続化はPortを介して利用し、実装技術への直接依存を避ける。
- 各要素の依存方向を明確にし、循環依存を認めない。

## 2. Logical Structure

Backendは以下の論理要素で構成する。

<!-- prettier-ignore-start -->

| 要素 | 責務 |
| --- | --- |
| Application Service | ユースケースの実行、Business Modelの操作、永続化の調整 |
| Business Model | 業務上の状態、ルール、整合性の管理 |
| Persistence Port | 永続化に必要な操作の抽象化 |
| Persistence Adapter | Persistence Portの実装、保存データとの変換 |
| AppContext | アプリケーションの実行環境・設定・状態の管理、設定の永続化 |

<!-- prettier-ignore-end -->

これらは論理的な責務の区分であり、パッケージ構成やファイル構成を直接規定するものではない。

## 3. Dependency Rules

コード上の依存関係は次の原則に従う。

<!-- prettier-ignore-start -->

| 要素 | 依存関係 |
| --- | --- |
| Application Service | Business Model、Persistence Port、AppContextに依存し、Persistence Adapterの具体的な実装には依存しない |
| Business Model | Application Service、Persistence Adapter、AppContextに依存しない |
| Persistence Adapter | Persistence Portを実装し、AppContextに依存する。必要に応じてBusiness Modelを参照する |
| AppContext | Application Service、Business Model、Persistence Port、Persistence Adapterに依存しない |

<!-- prettier-ignore-end -->

Application ServiceおよびAdapterの生成と依存関係の組み立てはFactoryが担う。
Application ServiceはFactoryに依存しない。
Factoryはアプリケーションの起動処理およびテストから共通して利用する。

## 4. Application Context

AppContextはアプリケーション起動時に単一のインスタンスを生成し、すべてのApplication ServiceおよびAdapterに渡す。グローバル変数として管理しない。

<!-- prettier-ignore-start -->

| 管理対象 | 管理方針 |
| --- | --- |
| Environment | 起動時に確定し、以降は変更しない |
| Configuration | アプリケーション設定として永続化する |
| State | 実行中の状態として管理し、永続化しない |

<!-- prettier-ignore-end -->

Configurationの更新は、永続化が成功した後にメモリ上の状態へ反映する。

## 5. Data Representation

Backendでは、責務に応じたデータ表現を分離する。

<!-- prettier-ignore-start -->

| データ表現 | 位置づけ |
| --- | --- |
| Business Model | 業務ルールと整合性を持つ内部表現 |
| Public Model | Backendの境界を越えて公開するデータ表現 |
| Persistence Model | 保存に必要な情報を、永続化形式に合わせて表すデータ表現 |

<!-- prettier-ignore-end -->

Backend内部のデータ表現を、公開・保存用のデータ表現として兼用することは前提としない。

データ表現の変換は、それぞれの境界を担当する要素が責任を持つ。具体的な型、変換処理、データ構造は個別設計で定義する。

## 6. Test Structure

BackendのテストコードはApplication Service単位で管理する。

## 7. Design Boundaries & Evolution

本書はBackend内部の共通構造と責務分担を記録する。具体的なディレクトリ構成、クラス、公開関数、個別の業務モデルや操作・検証ルールは、必要な設計の段階で確定する。

永続化の構造と実現方式はPersistence Architecture、FrontendとBackendの接続契約はApplication Boundary、複数の構成要素にまたがる事項はCross-cutting Concernsで扱う。システム全体の構成はOverall / System Architectureで定義する。

各Featureの設計・検証を通じてBackendの共通構造に関わる決定が生じた場合は、本書にも必要なアーキテクチャ上の決定事項を追記する。
