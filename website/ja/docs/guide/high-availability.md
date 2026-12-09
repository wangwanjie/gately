# 冗長構成（アクティブ/スタンバイ）

Gately にクラスター機能は内蔵されていません。単一障害点を避けたい場合は、2 台の Gately と [keepalived](https://www.keepalived.org/) でアクティブ/スタンバイ構成にできます。keepalived が 2 台のあいだで仮想 IP（VIP）を移動させ、ルーターのポートマッピングや DNS をこの VIP に向けます。プライマリノードが故障すると、VIP は数秒でスタンバイノードに移ります。keepalived の代わりに、既存のロードバランサー（HAProxy、クラウド事業者のロードバランサーなど）も使えます。

この構成は次の 3 つで成り立ちます。

1. **ヘルスチェック**：`/api/health` が、このマシンでサービスを続けられるかを keepalived やロードバランサーに伝えます。
2. **設定の同期**：プライマリノードがサイトやポート転送などの共有設定を定期的にスタンバイノードへコピーし、スタンバイノードは再起動時に [宣言的設定](/ja/docs/guide/configuration#apply) で適用します。
3. **証明書**：スタンバイノードがプライマリノードから [証明書を取得](/ja/docs/modules/ssl#url) します。発行と更新はプライマリノードだけが行います。

## ヘルスチェック {#health}

`GET /api/health` はログイン不要です。このマシンが正常なら 200 と `{"status":"ok"}` を返し、異常なら 503 と `{"status":"unavailable"}` を返します。レスポンスにそれ以外の情報は含まれません。

- 既定では Web サービス、ポート転送、プロトコル振り分けを確認します（無効なモジュールは対象外）。いずれかのモジュールでリスナーの起動に失敗している（ポートが使用中、証明書が無効など）と利用不可になり、概要ページの赤い状態と一致します。
- `?modules=webservice,portforward` を付けると、列挙したモジュールだけを確認します。列挙したモジュールが無効または存在しない場合は利用不可です。`?modules=` を空にすると、プロセスと管理画面が応答するかだけを確認します。未ログインで列挙できるのは `webservice`、`portforward`、`protoroute` だけで、それ以外のモジュールは 400 を返します。有効な API トークンまたはログインセッションがあれば任意のモジュールを列挙できます（例: `?modules=webservice,frp`）。
- このエンドポイントは管理ポートで提供されるため、ブロック、LAN 限定アクセス、管理ポートの非公開は通常どおり有効です。[セキュアエントリー](/ja/docs/guide/hardening)を設定している場合、リクエストには有効な [API トークン](/ja/docs/reference/api)（`Authorization: Bearer gtl_xxxx`）が必要です。専用のトークンを作り、「監視メトリクス（Prometheus）」の読み取り権限だけを選択することをおすすめします。

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Docker Compose ではコンテナのヘルスチェックとして使えます（イメージには curl が含まれています）。

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker はコンテナを unhealthy とマークするだけで、自動では再起動しません。自動再起動が必要な場合は autoheal などのツールと組み合わせます。

## 構築手順

以下は 2 台の LAN ホストを例にします。プライマリノード `192.168.1.11`、スタンバイノード `192.168.1.12`、VIP `192.168.1.10`、NIC `eth0`、管理ポートは既定の 16680 です。

### 1. 2 台それぞれに Gately をインストールする

2 台それぞれにインストールして初回ログインを済ませます。管理者アカウント、API トークン、全体設定はそれぞれ独立します。Docker では `network_mode: host` を使うか、少なくとも 80、443 などのデータ面のポートをホストのすべてのアドレスにマッピングしてください。

Web サービスの待ち受けアドレスは空欄（すべてのアドレス）にし、VIP や特定のマシンの IP は入力しません。スタンバイノードは VIP を持たない状態でも待ち受けに成功する必要があり、そうでないとヘルスチェックが常に利用不可になります。サイトのバックエンドには 2 台のどちらからも到達できるアドレスを指定します。`127.0.0.1` は、バックエンドのサービスが 2 台とも動いている場合だけ使えます。

### 2. 設定の同期

共有設定の変更はプライマリノードでだけ行います。次のスクリプトはプライマリノードで実行し、ファイルの内容を比較して、変更があればスタンバイノードの宣言的設定ディレクトリへコピーし、スタンバイノードの Gately を再起動します。プライマリノードからスタンバイノードへ SSH 鍵でログインでき、両方に rsync が入っている必要があります。

```bash
#!/bin/sh
# プライマリノードで実行：共有設定をスタンバイノードへ同期し、内容に変更があればスタンバイ側の Gately を再起動する
set -eu
SRC_DIR=/etc/gately                     # プライマリノードの設定ディレクトリ
PEER=root@192.168.1.12                  # スタンバイノードの SSH アドレス
APPLY_DIR=/etc/gately-shared            # スタンバイノードの宣言的設定ディレクトリ
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Docker の場合は docker restart gately に変更

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c は内容で比較し、-i は変更のあったファイルだけ出力する
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

スタンバイノードでは先にこのディレクトリを作成します：`install -d -m 700 /etc/gately-shared`。スクリプトは cron か systemd timer で 1 分ごとに実行すれば十分です。スタンバイノードは `-apply /etc/gately-shared` で起動します（Docker では環境変数 `GATELY_APPLY_DIR` を設定してそのディレクトリをマウントします）。起動のたびにディレクトリ内のファイルが設定ディレクトリに上書きされ、古い内容は設定履歴に保存されます。`APPLY_DIR` は設定ディレクトリと同様にシークレットを含むため、権限は 0700 のままにしてください。

同期するファイル：

| ファイル | 内容 |
| --- | --- |
| `webservice.json` | Web サービスのリスナー、サイト、アクセス制御、サイトユーザー、ナビゲーションパネル。Web 認証の署名鍵も含まれるため、プライマリノードのサイトにログインした訪問者のセッションは、スタンバイノードに切り替わっても有効です |
| `portforward.json` | ポート転送ルール |
| `protoroute.json` | プロトコル振り分けルール |
| `waf.json` | WAF インスタンスとルール |

必要に応じて同期するファイル：`guard.json`（侵入防御ルール）、`knock.json`（ポートノッキング）、`fileusers.json` とファイルサービスの設定など。次のファイルは各マシンで独立させ、同期しません。

- `account.json`、`tokens.json`、`gately.json`：管理者アカウント、トークン、全体設定（管理ポートを含む）。`-apply` は前の 2 つの上書きを元から拒否します。
- `ssl.json`：証明書はプライマリノードが発行し、スタンバイノードは次の手順の方法で取得します。
- `ddns.json`、`stun.json`、`cron.json`、`backup.json`、`notify.json`：スケジュールタスクと外部への動作です。2 台で同時に動くと二重に実行されるため、プライマリノードだけに設定します。
- Tailscale、NetBird、EasyTier、frp、cloudflared などのネットワーク設定：ノードの ID を含むため、コピーすると 2 台が互いに競合します。
- 実行時データ：ログ、訪問者監査、ブロックリスト、トラフィック統計、`fwopen-*.json` など。

スタンバイノードで同期対象ファイルを変更しても、次の同期で上書きされます。プライマリノードで変更し、同期を待ってください。

### 3. 証明書

プライマリノードは通常どおり証明書を発行・更新します。DNS-01 検証をおすすめします。HTTP-01 検証では、その時点で VIP がプライマリノードにある必要があるためです。スタンバイノードでは、証明書ごとに取得元を「URL から取得」にした証明書を追加し、アドレスにはプライマリノードのものを入力します。

```text
http://192.168.1.11:16680/api/ssl/certs/<証明書キー>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<証明書キー>/download?type=key
```

リクエストヘッダーには `Authorization: Bearer <プライマリノードの API トークン>` を入力します。トークンには証明書モジュールの書き込み権限が必要です（ダウンロードには秘密鍵が含まれるため）。スタンバイノードは 30 分ごとに取得し、プライマリノードがオフラインのあいだは既存の証明書を使い続けます。サイトはドメイン名で証明書を照合するため、2 台の証明書キーは同じでなくてかまいません。プライマリノードで [管理画面の HTTPS](/ja/docs/guide/hardening) を有効にしている場合は `https://` のアドレスを使います。ダウンロード内容には秘密鍵が含まれるため、2 台の間が信頼できる LAN でない場合は必ず HTTPS を使ってください。

### 4. keepalived

2 台とも keepalived をインストールします（Debian/Ubuntu：`apt install keepalived`）。プライマリノードの `/etc/keepalived/keepalived.conf` は次のとおりです。

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

スタンバイノードも同じ内容で、`state` を `BACKUP`、`priority` を `100` に変更します。セキュアエントリーを設定している場合は、curl コマンドに `-H 'Authorization: Bearer gtl_xxxx'` を追加します。トークンを付け忘れるとヘルスチェックは 404 を返し続け、そのノードは FAULT 状態のまま VIP を引き継ぎません。

ヘルスチェックが 2 回連続で失敗する（約 4 秒）と、プライマリノードは FAULT 状態になって VIP を解放し、スタンバイノードが引き継ぎます。プライマリノードが復旧すると VIP は自動で戻ります。最後に、ルーターのポートマッピング、社内 DNS、DDNS レコードを VIP `192.168.1.10` に向けます。

### ロードバランサーを使う場合

HAProxy などのロードバランサーが既にある場合は keepalived が不要です。2 台の Gately をバックエンドにし、ヘルスチェック用エンドポイントで利用可否を判断します。HTTPS を Gately で終端する例：

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` は訪問者の実際の IP を渡します。Gately のリスナーで「PROXY プロトコルを受信」をオンにし、ロードバランサーを「信頼する PROXY 送信元」に追加してください。`backup` を外すと 2 台に同時にトラフィックが流れます。その場合、ログイン失敗回数、ブロック、WAF のカウンターなどの状態は 2 台のあいだで共有されないため、同じ訪問者のリクエストはセッション維持で 1 台に固定することをおすすめします。

## 切り替え時の影響

- 確立済みの接続（ダウンロード、WebSocket、TCP 転送）は切断され、クライアントが再接続すると新しいノードにつながります。
- サイトの Web 認証のログイン状態は有効なままです。管理画面のログイン状態は 2 台でそれぞれ独立しているため、各マシンのアドレスで別々に管理してください。
- スタンバイノードが引き継いでいるあいだは、DDNS、証明書の発行、スケジュールタスク、通知など、プライマリノードだけに設定した機能は動きません。プライマリノードの復旧後は通常どおり再開します。
- 共有ユーザーがスタンバイノードで自分で変更したパスワードや登録した Passkey は、スタンバイノードのローカルに書き込まれ、プライマリノードの復旧後の次回の同期で上書きされます。
- 訪問者監査、ログ、トラフィック統計は、それぞれのマシンに別々に記録されます。
