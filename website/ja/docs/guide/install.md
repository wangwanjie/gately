# インストールとデプロイ

## Docker

イメージのアドレスは `ghcr.io/wangwanjie/gately` で、Docker Hub にも `vanjayak/gately` として公開しています（同じイメージで、タグも共通です）。amd64、arm64、arm/v7 に対応しています。GHCR にアクセスしにくい場合は、以下のイメージ名を `vanjayak/gately:latest` に置き換えてください。Docker のレジストリミラーとも組み合わせられます。

```bash
docker run -d --name gately --network host --cap-add NET_ADMIN \
  -v ./gately-data:/etc/gately \
  ghcr.io/wangwanjie/gately:latest
```

Gately から Docker を管理する場合は、コマンドに `-v /var/run/docker.sock:/var/run/docker.sock` を追加してください。

### Docker Compose

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    container_name: gately
    restart: unless-stopped
    # ポート転送、STUN 穿孔、Web サービスはいずれもホストのポートを直接待ち受ける必要があります
    network_mode: host
    # 侵入防御がブロックをホストのファイアウォールに書き込みます（不要なら削除）
    cap_add:
      - NET_ADMIN
    volumes:
      # 設定ディレクトリ（平文の JSON。git でのバックアップも可能。ssl.json には証明書の秘密鍵が含まれます）
      - ./data:/etc/gately
      # Docker 管理：必要なら次の行のコメントを外す
      # - /var/run/docker.sock:/var/run/docker.sock
    environment:
      - TZ=Asia/Tokyo
    # コンテナログ（docker logs）のサイズを制限します。Docker の既定では上限がありません
    logging:
      options:
        max-size: "10m"
        max-file: "3"
```

`--cap-add NET_ADMIN` と `cap_add` は、[侵入防御](/ja/docs/modules/guard)がブロックをホストの nftables ファイアウォールに書き込むためのものです。不要なら外してもかまいません。その場合もブロックは Gately 自身のサービスに適用されます。

イメージには `sh`、`bash`、`curl` が含まれているため、一般的な通知スクリプトはそのまま実行できます。

## Debian / Ubuntu（apt） {#apt}

Debian、Ubuntu とその派生ディストリビューション（amd64、arm64、armhf、riscv64）では、apt リポジトリからインストールできます。次の 1 コマンドでリポジトリの追加とインストールが完了します。

```bash
curl -fsSL https://gately.cn/apt/setup.sh | sudo sh
```

スクリプトはリポジトリの署名用公開鍵を `/etc/apt/keyrings/gately.gpg` に保存し、`/etc/apt/sources.list.d/gately.list` を作成してから `apt-get install gately` を実行します。環境変数 `GATELY_NO_INSTALL=1`（`curl ... | sudo GATELY_NO_INSTALL=1 sh`）を付けると、リポジトリの追加だけを行います。手動で追加することもできます。

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://gately.cn/apt/gately.gpg | sudo tee /etc/apt/keyrings/gately.gpg >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/gately.gpg] https://gately.cn/apt stable main" | sudo tee /etc/apt/sources.list.d/gately.list
sudo apt update && sudo apt install gately
```

- インストール後、systemd サービス `gately` が登録され、すぐに起動して起動時に自動で開始します。管理画面は `http://<サーバーのアドレス>:16680` です。プログラムは `/usr/bin/gately`、設定ディレクトリは `/etc/gately` にあり、状態とログは `systemctl status gately` と `journalctl -u gately` で確認できます。
- アップグレード：`sudo apt update && sudo apt upgrade` を実行します。稼働中のサービスは自動で再起動し、自動起動を無効にしていたサービスは無効のままです。「バージョン情報」ページから[オンラインアップグレード](#online-upgrade)することもできます。
- アンインストール：`sudo apt remove gately` でサービスを停止してプログラムを削除します。設定ディレクトリ `/etc/gately` には証明書の秘密鍵とすべての設定が入っており、`apt remove` と `apt purge` のどちらでも残ります。不要になったら `sudo rm -rf /etc/gately` を実行してください。
- リポジトリを追加せずに使う場合は、[ダウンロードページ](/ja/download)の Debian / Ubuntu グループから `gately_<バージョン>_linux_<アーキテクチャ>.deb`（`arm` は armhf に対応）をダウンロードし、`sudo apt install ./gately_<バージョン>_linux_amd64.deb` でインストールします。
- 以前に `gately service install` でサービスを登録している場合、インストール時に `/etc/systemd/system/gately.service` の削除を促すメッセージが表示されます。削除するまではそのサービスファイルが優先され、元の場所のプログラムが引き続き動作します。
- コンテナや WSL など systemd のない環境ではプログラムだけがインストールされるため、`gately -c /etc/gately` を自分で実行してください。

リポジトリに残るのはアーキテクチャごとに最新の 3 バージョンです。それより前のバージョンに戻す場合は、[GitHub Releases](https://github.com/wangwanjie/gately/releases) から `.deb` をダウンロードしてインストールしてください。

## バイナリ

1. [ダウンロードページ](/ja/download) から使用するプラットフォーム向けのアーカイブを取得します。対応は Linux（amd64 / arm64 / arm / mips / mipsle / riscv64）、macOS、Windows、FreeBSD です。
2. 展開して次のコマンドを実行します。

```bash
./gately -c /etc/gately
```

### 自動起動（gately service） {#service}

展開後、プログラムを最終的な場所に置いてから（サービスは現在の実行ファイルのパスを参照します）次を実行します：

```bash
sudo ./gately service install
```

Windows では管理者ターミナルで `.\gately.exe service install` を実行します。Linux では systemd サービス、macOS では launchd デーモン（`-user` を付けると sudo なしで現在のユーザーのログイン項目として登録）、Windows ではシステムサービスとして登録され、すぐに起動し、異常終了後は自動的に再起動されます。設定ディレクトリの既定値は `/etc/gately`、`/usr/local/etc/gately`、`%ProgramData%\Gately` で、`-c` で指定でき、`-listen` で管理画面の待ち受けアドレス、`-no-start` で起動せず登録のみ行います。以後は `gately service uninstall|start|stop|restart|status` で管理し、アンインストール時も設定ディレクトリは残ります。

ユニットファイルをカスタマイズする場合は、下の systemd テンプレートを使えます。

### systemd

リポジトリには完全なサービスファイル [deploy/systemd/gately.service](https://github.com/wangwanjie/gately/blob/main/deploy/systemd/gately.service) が用意されており、低い番号のポートで待ち受けるために必要なケーパビリティも付与済みです。

```bash
sudo install -m 0755 gately /usr/local/bin/gately
sudo install -m 0644 gately.service /etc/systemd/system/gately.service
sudo systemctl daemon-reload && sudo systemctl enable --now gately
```

### OpenWrt {#openwrt}

各リリースには OpenWrt 向けパッケージが含まれます。バイナリ、procd 用の起動スクリプト、ファームウェア更新時に設定を保持するルールが入っています。

- OpenWrt 24.10 以前（iStoreOS など 24.10 ベースのファームウェアを含む）は `.ipk` を使い、`opkg install` でインストールします。
- OpenWrt 25.12 以降は `.apk` を使い、`apk add --allow-untrusted` でインストールします（パッケージは署名されていないため、`--allow-untrusted` が必要です）。

`grep DISTRIB_ARCH /etc/openwrt_release` でデバイスのアーキテクチャを確認し、次の表に従って [ダウンロードページ](/ja/download) の OpenWrt グループからパッケージを選びます。

| DISTRIB_ARCH | パッケージ |
| --- | --- |
| `x86_64` | `gately_<version>_openwrt_amd64` |
| `aarch64_*` | `gately_<version>_openwrt_arm64` |
| `arm_cortex-a*_*`（VFP / NEON 対応の ARMv7） | `gately_<version>_openwrt_arm` |
| `mipsel_*` | `gately_<version>_openwrt_mipsle` |
| `mips_*` | `gately_<version>_openwrt_mips` |
| `riscv64_*` | `gately_<version>_openwrt_riscv64` |

```bash
cd /tmp
# OpenWrt 24.10 / iStoreOS（x86_64 の例）
opkg install ./gately_<version>_openwrt_amd64.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./gately_<version>_openwrt_amd64.apk
```

- インストール後に自動起動が有効になり、サービスがすぐに起動します。管理画面は `http://<ルーターのアドレス>:16680` です。設定は `/etc/gately` に保存され、ファームウェアの更新（sysupgrade）後も保持されます。
- アップグレード：新しいパッケージをダウンロードし、もう一度 `opkg install` または `apk add --allow-untrusted` を実行します。設定は保持されます。自動起動を無効にしていた場合は、アップグレード後も無効のままです。
- アンインストール：`opkg remove gately` または `apk del gately` を実行します。設定ディレクトリは残るため、完全に削除するには `rm -rf /etc/gately` も実行してください。
- インストール前にデバイスのアーキテクチャを確認します。アーキテクチャが合わない場合、opkg はインストールを中止します。OpenWrt 25.12 の apk はインストールを続行します。動作中の gately がすでに入っている場合（アップグレードや上書きインストール）は元のプログラムを残し、サービスもそのままで、元のプログラムを残した旨を表示します。初回インストールではパッケージは入りますがサービスを起動しないため、`apk del gately` を実行してから正しいパッケージを入れ直してください。
- パッケージをファームウェアに組み込む場合やオフラインのディレクトリからインストールする場合は、そのディレクトリにデバイスのアーキテクチャに合った gately パッケージだけを置いてください（`luci-app-gately` は全アーキテクチャ共通なので一緒に置けます）。
- バイナリは約 32 MB で、同程度の空き容量が必要です（`df -h /overlay` で確認できます）。x86 のソフトルーターや ARM64 ボックスなどストレージに余裕のあるデバイス向けで、フラッシュが 16 MB / 32 MB のルーターには収まりません。
- arm パッケージにはハードウェア浮動小数点に対応した ARMv7 が必要です。ARMv5 / ARMv6 のデバイスや、`arm_cortex-a9` のような FPU を持たないコアには現在対応していません。

手動でデプロイすることもできます。Linux 用のアーカイブをダウンロードし、procd 用の起動スクリプト [deploy/openwrt/gately.init](https://github.com/wangwanjie/gately/blob/main/deploy/openwrt/gately.init) を使います。

```bash
cp gately /usr/bin/gately && chmod +x /usr/bin/gately
cp gately.init /etc/init.d/gately && chmod +x /etc/init.d/gately
/etc/init.d/gately enable && /etc/init.d/gately start
```

#### LuCI アプリ {#openwrt-luci}

各リリースにはアーキテクチャに依存しない LuCI アプリ `luci-app-gately_<バージョン>_openwrt_all.ipk` / `.apk` も含まれます。Gately をインストールしたあとに導入します：

```bash
# OpenWrt 24.10 / iStoreOS
opkg install ./luci-app-gately_<バージョン>_openwrt_all.ipk
# OpenWrt 25.12
apk add --allow-untrusted ./luci-app-gately_<バージョン>_openwrt_all.apk
```

インストール後、LuCI の「サービス → Gately」で次の操作ができます：

- 実行状態、バージョン、メモリ使用量、自動起動の状態を確認する；
- サービスの開始・停止・再起動、自動起動の有効化・無効化；
- Gately の管理画面をワンクリックで開く（グローバル設定のセキュリティ入口もリンクに含まれます）；
- 管理画面のポートを設定する。ポートは `/etc/config/gately` に保存され、入力するとグローバル設定の待ち受けアドレスのポートを置き換えます（ループバックや LAN アドレスなどのホスト部分はそのまま）。ポートの競合や設定ミスで管理画面が開けないときにここで戻せます。空欄ならグローバル設定に従います。
- セキュリティエントランスを設定する。入力するとグローバル設定のセキュリティエントランスを置き換え、訪問者はまずそのパスを開かないとログインページに到達できません。空欄ならグローバル設定に従います。ページには常に有効なエントランスが表示され、Gately 側で変更した内容は保存されて、この欄を空にすると有効になります。

その他の機能は引き続き Gately の管理画面で設定します。アプリは LuCI の言語設定に従い、簡体字中国語、繁体字中国語、英語、日本語、韓国語、ドイツ語、フランス語、スペイン語、ロシア語、ポルトガル語（ブラジル）に対応しています。アンインストールするときは先に `opkg remove luci-app-gately` または `apk del luci-app-gately` を実行し、そのあと gately を削除します。

## Homebrew（macOS / Linux） {#homebrew}

macOS（Apple シリコンと Intel）および Linux（x86_64 / arm64）では、Homebrew で Gately をインストールし、バックグラウンドサービスとして実行できます。

```bash
brew install vanjayak/tap/gately
brew services start gately
```

- `brew services` は現在のユーザーとして Gately を実行し、ログイン時に自動起動して、クラッシュ後も復帰させます。管理画面は `http://localhost:16680`、初期アカウントは `admin`、パスワードは `gately.cn` です。
- 設定ディレクトリは `$(brew --prefix)/var/gately`、サービスの出力は `$(brew --prefix)/var/log/gately.log` に書き込まれます。サービスを使わずに実行するには `gately -c "$(brew --prefix)/var/gately"` を実行します。
- formula が入れるバイナリはリリースページと同じものです。macOS 版は Developer ID で署名され、Apple の公証を受けています。
- アップグレードは `brew upgrade gately` を実行し、続けて `brew services restart gately` を実行します。設定は保持されます。「バージョン情報」ページのオンラインアップグレードと「アップグレードパッケージをアップロード」は Homebrew 導入には適用されず、brew を使うよう案内が表示されます。
- アンインストールは `brew services stop gately` と `brew uninstall gately` を実行します。設定ディレクトリは残るため、不要になったら自分で削除してください。
- macOS では一般ユーザーでも 80、443 などのポートで待ち受けできます。Linux で 1024 未満のポートを使うには権限（capability）が必要で、アップグレードのたびに次のコマンドを再実行します。

```bash
sudo setcap cap_net_bind_service=+ep "$(readlink -f "$(brew --prefix)/opt/gately/bin/gately")"
```

root として実行する場合は、`sudo gately service install` でシステムサービスを登録します（[自動起動](#service)を参照）。サービスは `$(brew --prefix)/opt/gately/bin/gately` を指し、このパスはバージョンが変わっても変化しないため、アップグレード後も動作します。Homebrew のディレクトリは現在のユーザーの所有なので、このコマンドは権限昇格のリスクを警告します。多くの環境では `brew services` の利用をおすすめします。

## fnOS ネイティブアプリ {#fnos}

各リリースには fnOS 向けのオフラインパッケージ `gately_<version>_fnos_x86.fpk`（Intel / AMD）と `gately_<version>_fnos_arm.fpk`（ARM）が含まれます。公式のアプリセンターには掲載されていないため、手動でインストールします。

1. [ダウンロードページ](/ja/download#fnos) から、デバイスのアーキテクチャに合った `.fpk` を取得します。
2. fnOS で「アプリセンター → 手動インストール」（左下のボタン）を開き、ファイルを選んでウィザードを完了します。
3. fnOS デスクトップの Gately アイコンをクリックすると、管理画面が開きます。

### fnOS 統一ゲートウェイに対応

デスクトップのアイコンは、fnOS へのアクセスに使っているアドレスの `/app/gately/` で、fnOS 統一ゲートウェイ経由で管理画面を開き、同じアクセス入口を共用します。LAN のアドレスでも fnOS のリモートドメインでもそのまま使え、16680 ポートを開放・転送する必要はありません。

ゲートウェイ経由のアクセスは fnOS が制御し、fnOS 管理者だけが開けます。セキュアエントリーと「LAN 内からのみ許可」は 16680 ポートへの直接アクセスにのみ適用されます。LAN 内では `http://<NAS のアドレス>:16680` も引き続き使えます。

Gately 自身のサイトで fnOS の管理画面をリバースプロキシしている場合も、追加設定なしでデスクトップのアイコンから Gately を開いてログインできます。v0.8.1 以前ではログイン画面のままになるため、そのサイトのバックエンドオプションで「管理 Cookie を転送」を有効にしてください。

### fnOS 管理者のログイン状態でログイン

「設定 → 管理画面アクセス」で「fnOS のログイン状態で自動ログイン」を有効にすると、fnOS にログイン済みの管理者はデスクトップのアイコンからパスワードや 2 段階認証コードなしでそのまま Gately に入れます。

- 自動ログインの対象は fnOS 管理者だけで、Gately の管理者としてログインします。一般の fnOS ユーザーは引き続きユーザー名とパスワードを入力します。
- 統一ゲートウェイ経由のアクセスにのみ適用されます。16680 ポートへの直接アクセスでは通常のログインが必要です。
- ログアウトした後は自動で再ログインせず、ログイン画面に「fnOS アカウント &lt;ユーザー名&gt; でログイン」ボタンが表示されます。
- この設定は既定で無効で、fnOS パッケージでのみ表示されます。

### 注意事項

- アプリは `root` で動作するため、80/443 の待ち受け、`docker.sock` を通じた Docker の管理、実際の Web ターミナルが利用できます。自分で管理している NAS にのみインストールしてください。
- 設定はアプリの `var` ディレクトリに保存され、アンインストール時も保持されます。アンインストールウィザードで「すべて削除」を選んだ場合のみ消去されます。
- パッケージには `/usr/local/bin/gately` コマンドも含まれ、`gately ctl`、`gately mcp`、`gately reset-password` を使えます。
- 16680 ポートは Docker イメージと共通です。ネイティブアプリを起動する前に `gately` コンテナを停止してください。

## 初回ログイン

管理画面はデフォルトで `16680` ポートを待ち受けます。デフォルトのアカウントは `admin`、パスワードは `gately.cn` です。自動デプロイでは環境変数 `GATELY_INITIAL_PASSWORD` で、デフォルトのパスワードの代わりに使う初期パスワードを指定できます。

デフォルトのパスワードは公開されています。デフォルトのパスワードまたは強度不足のパスワードでログインすると、まず閉じられないパスワード変更ダイアログが表示され、規則を満たす新しいパスワード（10～72 バイト、よく使われる脆弱なパスワードは不可、gately やユーザー名を含めることも不可など）に変更するまで使い続けられません。詳しくは [セキュリティモデル](/ja/docs/guide/security) を参照してください。その後「Gately を何に使いますか？」が表示され、用途（内部サービスの公開、ポート転送、ダイナミック DNS、拠点間ネットワーク、ファイル共有、VPS の入口など）を複数選択すると、関連する機能モジュールだけが残り、保存後に 1 回自動で再起動します。スキップするか「すべての機能」を選ぶとすべてのモジュールが残り、あとから「設定 → 機能モジュール」で調整できます。概要を開くと、上部の「はじめに」チェックリストが選んだ用途に応じて次の手順（最初のサイトの公開、HTTPS の有効化、ダイナミックドメインの追加など）と、2 段階認証または Passkey の有効化、ネットワーク自己診断の実行、既存設定のインポート、通知の設定を並べ、完了した項目は自動でチェックが付きます。

## パスワードと 2 段階認証のリセット {#reset}

管理者パスワードを忘れたときや、2 段階認証（TOTP）のアプリを紛失したときは、Gately が稼働しているサーバー上でコマンドを実行してリセットします。コマンドは設定ディレクトリの読み書きが必要で、サーバーの権限を持つことと同等なため、ネットワーク経由では使えません。

- `gately reset-password`：管理者パスワードをデフォルトの `gately.cn` にリセットします。`-p <新しいパスワード>` で新しいパスワードを直接指定することもできます。
- `gately reset-totp`：管理者の 2 段階認証を無効にします。ログイン後に再び有効にできます。

実行前に管理者のユーザー名と実行する操作が表示され、誤操作を防ぐため `yes` と入力して確認する必要があります。スクリプトなどの非対話環境では `-y` を付けると確認を省略できます。稼働中の Gately には再起動なしで数秒以内に反映され、稼働していない場合は次回起動時に反映されます。リセット後はログイン中のすべてのセッションが無効になり、ログイン失敗によるロックも解除されます。ユーザー名、Passkey、読み取り専用アカウント、その他の設定は変わりません。

| インストール方法 | コマンド |
| --- | --- |
| Docker | `docker exec -it gately gately reset-password` |
| systemd / apt | `sudo gately reset-password` |
| OpenWrt / iStoreOS | `gately reset-password` |
| fnOS | `sudo gately reset-password` |
| その他 | `./gately reset-password -c <設定ディレクトリ>` |

`-c` を指定しない場合は、`GATELY_CONFIG_DIR`、カレントディレクトリの `data`、`/etc/gately`、fnOS パッケージの設定ディレクトリ `/var/apps/gately/var/config` の順に探し、実際に使ったディレクトリを表示します。リセット操作はシステムログと監査ログに記録されます。

## アップグレード

### 自動更新チェックとセキュリティ通知 {#update-check}

Gately はデフォルトで 12 時間ごとに GitHub にアクセスし、Gately のリリース一覧と[公開済みのセキュリティアドバイザリー](https://github.com/wangwanjie/gately/security/advisories)を読み込み、オンラインインストール済みの管理プログラム（frp、Cloudflare トンネル、Tailscale、NetBird、File Browser）の最新バージョンも照会します。リクエストはすべて匿名の GET で、端末・設定・利用状況などの情報は一切含みません。

- **新しいバージョン**：管理画面の上部に表示され、更新内容を確認したり、そのバージョンをスキップしたりできます；
- **セキュリティ更新**：現在のバージョンがアドバイザリーの影響範囲に含まれる場合や、現在より新しいリリースのノートにセキュリティ修正の章がある場合、上部に赤い通知で該当するアドバイザリーとバージョンを表示します。セキュリティ通知は 24 時間までしか延期できず、新しいセキュリティ問題が出るとすぐに再表示されます；
- **通知**：新しいバージョンや新しいセキュリティ問題が見つかると `system.update` / `system.security` イベントを、管理プログラムの新しいバージョンでは `program.update` を発行します。[通知センター](/ja/docs/modules/notify)で「アップデート」テンプレートからルールを追加すると受け取れます。同じバージョン・同じセキュリティ問題の通知は 1 回だけで、再起動しても繰り返しません。

結果は設定ディレクトリの `update-check.json` に保存され、アップグレード後は再チェックなしで新しいバージョンに基づいて判定し直します。最初のチェックは起動の約 3 分後に行い（前回の成功から 12 時間未満の場合は 12 時間経つまで待ちます）、失敗した場合は 1 時間後に再試行します。GitHub へのアクセスには後述の更新プロキシを使います。自動チェックは「バージョン情報」ページで無効にでき、無効にすると「更新を確認」をクリックしたときだけ GitHub にアクセスします。自動チェックは通知するだけで、ダウンロードやインストールは一切行いません。「アップデートを確認」ボタンは管理者にのみ表示されます。読み取り専用アカウントと読み取り権限のみの API トークンがチェック API を呼ぶと、GitHub にアクセスせず前回の結果を返します。

### オンラインアップグレード {#online-upgrade}

Linux バイナリ導入（systemd、PVE の LXC コンテナ、手動で導入した OpenWrt など）では、管理画面の「バージョン情報」ページからオンラインでアップグレードできます。「アップデートを確認」をクリックし、新しいバージョンが見つかったら「今すぐアップグレード」をクリックします。PVE で OCI イメージから作成した LXC コンテナも対象で、削除して作り直す必要はありません。Gately は次の順に処理します。

1. このプラットフォーム用の `gately_<バージョン>_linux_<アーキテクチャ>.tar.gz` を GitHub からダウンロードします。
2. 同じリリースの `checksums.txt` と `checksums.txt.minisig` をダウンロードし、プログラムに組み込まれた公開鍵で署名を検証してから SHA-256 を照合します。署名が無効、または未知の鍵による署名ならアップグレードを拒否します。署名導入前に公開されたバージョンには署名ファイルがなく、未署名である旨を警告したうえでアップグレードします（[リリースの検証](/ja/docs/guide/verify) を参照）。
3. 新しいバイナリを `-version` で試験実行し、このマシンで動くことを確認します。
4. 実行ファイルを置き換えて同じ引数で再起動します。旧バージョンは同じディレクトリに `gately.old` として残ります。

すべてダイアログ内で進みます。まずそのバージョンの更新内容が表示され、開始後は現在のステップ、ダウンロードの進捗と速度が表示されます。プログラムを置き換える前（バージョン取得・ダウンロード・検証の段階）なら、いつでも「アップグレードを取消」をクリックでき、現在のプログラムは変更されません。

GitHub への接続が不安定な場合は、「バージョン情報」ページで**更新用プロキシ**を設定できます。`http://`、`https://`、`socks5://` に対応し、更新確認とダウンロードの両方がこのプロキシを経由します。空欄の場合は直接接続し、`HTTPS_PROXY` 環境変数があればそれに従います。

インターネットに接続できない環境では、[ダウンロードページ](/ja/download) から tar.gz を入手し、「バージョン情報」ページの「アップグレードパッケージをアップロード」でアップグレードできます。アップロードはバージョンの新旧を問わないため、旧バージョンへのロールバックにも使えます。

OpenWrt の `.ipk` / `.apk` パッケージでインストールした Gately もオンラインでアップグレードできます。対応アーキテクチャの `gately_<バージョン>_openwrt_<アーキテクチャ>.ipk` または `.apk` をダウンロードし、上記と同じく署名と SHA-256 を検証してから `opkg install` または `apk add --allow-untrusted` に渡します。パッケージのスクリプトがサービスを再起動し、パッケージマネージャーの版数記録も正しく保たれ、設定は保持されます。この方式では「アップグレードパッケージのアップロード」は使えません。オフラインの場合はパッケージを自分でダウンロードし、パッケージマネージャーでインストールしてください。

deb パッケージ（[apt リポジトリ](#apt)またはダウンロードした `.deb`）でインストールした Gately もオンラインでアップグレードできます。対応アーキテクチャの `gately_<バージョン>_linux_<アーキテクチャ>.deb` をダウンロードし、上記と同じく署名と SHA-256 を検証してから `dpkg -i` に渡します。インストール後にサービスが自動で再起動し、apt に記録されたバージョンと実際に動作しているバージョンが一致し、設定は保持されます。この方式でも「アップグレードパッケージのアップロード」は使えません。オフラインの場合は `.deb` をダウンロードし、`sudo apt install ./<ファイル名>` でインストールしてください。

[カスタムビルド](/ja/docs/modules/#custom-build)ではオンラインアップグレードを利用できません。オンラインアップグレードがダウンロードするのは完全版で、取り除いたモジュールが戻ってしまうためです。新しいバージョンが出たら [build.gately.cn](https://build.gately.cn) で同じオプション（「バージョン情報」ページのリンクに含まれています）のまま生成し直し、「アップグレードパッケージをアップロード」でアップグレードしてください。Docker のカスタムイメージは新しいタグを pull するだけです。

オンラインアップグレードは管理者が操作したときだけ実行され、Gately が自動でダウンロードやインストールを行うことはありません。新しいバージョンが起動しない場合は、残しておいた旧バージョンで手動でロールバックできます（systemd の例）。

```bash
mv /usr/local/bin/gately.old /usr/local/bin/gately
systemctl restart gately
```

`setcap` でバイナリに低番号ポートの権限を付与している場合は、アップグレード後にもう一度 `setcap` を実行してください。

### その他のデプロイ方式

- Docker：新しいイメージを `docker pull` してからコンテナを再作成します（設定ディレクトリをマウントしたままにしておけば問題ありません）。
- fnOS：アプリセンターで新しい `.fpk` を手動インストールします。設定は保持されます。
- Debian / Ubuntu（apt）：`sudo apt update && sudo apt upgrade` を実行します。設定は保持されます（[Debian / Ubuntu](#apt) を参照）。
- Homebrew：`brew upgrade gately` を実行し、続けて `brew services restart gately` を実行します。設定は保持されます（[Homebrew](#homebrew) を参照）。
- OpenWrt パッケージ：新しい `.ipk` / `.apk` をダウンロードして `opkg install` / `apk add --allow-untrusted` を実行します。設定は保持されます（[OpenWrt](#openwrt) を参照）。
- Windows、macOS、FreeBSD：実行ファイルを置き換えて、サービスを再起動します。

アップグレード前に設定のバックアップをエクスポートするか、設定ディレクトリごと git に入れておくことをおすすめします。ダウンロードしたアーカイブやイメージは、[リリースの検証](/ja/docs/guide/verify) に従って署名を確認できます。

## オンラインデモを自分で公開する {#demo}

`gately -demo`（または環境変数 `GATELY_DEMO=1`）で閲覧専用のデモインスタンスが起動します。データプレーンのサービスは一切起動せず、プロセスが待ち受けるのは管理ポートだけです。ログイン画面にはワンクリックで入れる「デモアカウント」があり、画面上部にデモバナーが表示されます。どのアカウントでも、書き込み、Web ターミナル、Docker 管理、ファイル読み書き、スクリプト実行、オンラインアップグレード、バックアップの復元、外部へのリクエストはすべて利用できず、データは 1 時間ごとに起動時のスナップショットへ戻ります。デモデータは `go run ./tools/demo -out <ディレクトリ>` で生成します（ドキュメント用に予約されたアドレスとドメインのみ使用）。リポジトリの `deploy/demo` に Docker のデプロイ用ファイルがあります。デモインスタンスには専用の設定ディレクトリを使ってください。同じディレクトリを後で通常モードで起動すると、公開されたパスワードのままのデモアカウント `demo` は自動的に削除されます。
