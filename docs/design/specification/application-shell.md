# Application Shell

## 1. Shell Layout

Application Shellは、Header、Primary Navigation、Feature Area、Footerで構成する。

Feature Areaのみを切り替え、その他の領域は共通して表示する。

## 2. Primary Navigation

起動時の初期化が正常完了するまではPrimary Navigationを表示せず、Feature Areaは空の状態とする。

初期化処理の正常完了後、Primary Navigationを未選択の状態で表示し、Feature AreaにはWelcome画面を表示する。

Primary NavigationからElements、DB、API、Configを選択すると、対応する画面をFeature Areaに表示する。選択後は、常にいずれかのFeatureが選択された状態とする。

Featureの選択状態はShell内で管理する。

Feature選択後、遷移先の初期画面を準備している間はFeature Areaを空の状態とする。

初期画面の準備に失敗した場合は、Featureの選択状態を維持したままWelcome画面を表示し、Toastでエラーを通知する。

## 3. Version Information

FooterにApp Versionを表示する。起動時の初期化が正常完了するまでは操作できない。正常完了後はクリックするとPopupを開き、詳細情報を表示する。

詳細情報には、ビルド時に確定するApp VersionとRelease Date、YAMLの読み書きを担当するAdapterが保持するSchema Versionが含まれる。

Backendはこれらをアプリケーション情報として集約・公開し、Frontendは起動時に非同期で取得する。

## 4. Copyright

FooterにCopyrightを表示する。

開始年は2026年とし、終了年はアプリケーション情報のRelease Dateから導出する。同一年の場合は単年表記とする。

## 5. Notification

通常操作時の通知はToastで表示する。

- 成功通知は3秒後に自動で消去する。
- エラー通知は自動で消去しない。
- Toastの外側を操作すると通知を消去する。Toast自体への操作では消去しない。

## 6. Operation Blocking

操作ブロック中は、アプリケーション全体の操作を無効化し、オーバーレイとスピナーを表示する。
