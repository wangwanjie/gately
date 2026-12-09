# 主備部署

Gately 沒有內建叢集功能。需要避免單點故障時，可以用兩台 Gately 加 [keepalived](https://www.keepalived.org/) 做主備：keepalived 在兩台機器之間漂移一個虛擬 IP（VIP），路由器的連接埠對應或 DNS 指向這個 VIP；主節點故障時，VIP 在數秒內轉到備節點。也可以把 keepalived 換成既有的負載平衡器（HAProxy、雲端服務商負載平衡等）。

這套做法由三部分組成：

1. **健康檢查**：`/api/health` 告訴 keepalived 或負載平衡器本機能否繼續提供服務；
2. **設定同步**：主節點定時把站台、連接埠轉發等共用設定複製到備節點，備節點透過 [宣告式設定](/zh-TW/docs/guide/configuration#apply) 在重新啟動時套用；
3. **憑證**：備節點從主節點 [拉取憑證](/zh-TW/docs/modules/ssl#url)，只有主節點簽發與續期。

## 健康檢查 {#health}

`GET /api/health` 無需登入。本機正常時回傳 200 與 `{"status":"ok"}`，否則回傳 503 與 `{"status":"unavailable"}`，回應中不含其他資訊。

- 預設檢查 Web 服務、連接埠轉發與協定分流（未啟用的模組略過），任一模組有監聽啟動失敗（連接埠被佔用、憑證無效等）即為不可用，與總覽頁的紅色狀態一致；
- `?modules=webservice,portforward` 改為檢查列出的模組，列出的模組未啟用或不存在時為不可用；`?modules=` 留空只檢查行程與管理介面能否回應。未登入時只能列出 `webservice`、`portforward`、`protoroute`，其他模組回傳 400；帶任意有效的 API 權杖或登入工作階段時可以列出任意模組（如 `?modules=webservice,frp`）；
- 介面走管理連接埠，封鎖、僅限內網存取與隱藏管理連接埠照常生效。設定了 [安全入口](/zh-TW/docs/guide/hardening) 時，請求需帶任意有效的 [API 權杖](/zh-TW/docs/reference/api)（`Authorization: Bearer gtl_xxxx`），建議專門建立一個只勾選「監控指標（Prometheus）」唯讀權限的權杖。

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Docker Compose 中可作為容器健康檢查（映像檔內建 curl）：

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker 只會把容器標記為 unhealthy，不會自動重新啟動；需要自動重新啟動時請搭配 autoheal 等工具。

## 部署步驟

以下以兩台區域網路主機為例：主節點 `192.168.1.11`、備節點 `192.168.1.12`、VIP `192.168.1.10`，網卡 `eth0`，管理連接埠為預設的 16680。

### 1. 兩台機器分別安裝 Gately

兩台各自安裝並完成首次登入，管理員帳號、API 權杖與全域設定各自獨立。建議 Docker 部署使用 `network_mode: host`，或至少把 80、443 等資料面連接埠對應到主機的全部位址。

Web 服務的監聽位址留空（所有位址），不要填寫 VIP 或某台機器的 IP：備節點在沒有 VIP 時也要能成功監聽，否則健康檢查會一直不可用。站台後端填寫兩台機器都能存取的位址，`127.0.0.1` 只在兩台都有該後端服務時才可用。

### 2. 設定同步

只在主節點修改共用設定。下面的指令碼在主節點執行，比較檔案內容，有變化時複製到備節點的宣告式設定目錄，並重新啟動備節點上的 Gately。需要主節點能以 SSH 金鑰登入備節點，兩邊都裝有 rsync。

```bash
#!/bin/sh
# 主節點執行：把共用設定同步到備節點，內容有變化時重新啟動備節點上的 Gately
set -eu
SRC_DIR=/etc/gately                     # 主節點設定目錄
PEER=root@192.168.1.12                  # 備節點 SSH 位址
APPLY_DIR=/etc/gately-shared            # 備節點的宣告式設定目錄
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Docker 部署改為 docker restart gately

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
# -c 按內容比較，-i 只在有檔案變化時輸出
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

備節點先建立該目錄：`install -d -m 700 /etc/gately-shared`。指令碼用 cron 或 systemd timer 每分鐘執行一次即可。備節點以 `-apply /etc/gately-shared` 啟動（Docker 設定環境變數 `GATELY_APPLY_DIR` 並掛載該目錄），每次啟動時把目錄裡的檔案覆寫到設定目錄，舊內容保存在設定歷史中。`APPLY_DIR` 與設定目錄一樣含有金鑰，權限保持 0700。

同步的檔案：

| 檔案 | 內容 |
| --- | --- |
| `webservice.json` | Web 服務的監聽、站台、存取控制、站台使用者、導覽面板；網頁認證的簽章金鑰也在其中，訪客在主節點的站台登入狀態切到備節點後仍然有效 |
| `portforward.json` | 連接埠轉發規則 |
| `protoroute.json` | 協定分流規則 |
| `waf.json` | WAF 實例與規則 |

視需要同步的檔案：`guard.json`（入侵防護規則）、`knock.json`（連接埠敲門）、`fileusers.json` 與檔案服務設定等。下面這些檔案保持各自獨立，不要同步：

- `account.json`、`tokens.json`、`gately.json`：管理員帳號、權杖與全域設定（含管理連接埠），`-apply` 本來也拒絕覆寫前兩個；
- `ssl.json`：憑證由主節點簽發，備節點用下一步的方式取得；
- `ddns.json`、`stun.json`、`cron.json`、`backup.json`、`notify.json`：排程任務與對外動作，兩台同時執行會重複執行，只在主節點設定；
- Tailscale、NetBird、EasyTier、frp、cloudflared 等組網設定：其中含有節點身分，複製後兩台機器會互相衝突；
- 執行資料：日誌、訪客稽核、封鎖清單、流量統計、`fwopen-*.json` 等。

備節點上對同步檔案的修改會在下次同步時被覆寫，請在主節點修改後等待同步。

### 3. 憑證

主節點照常簽發與續期憑證，建議使用 DNS-01 驗證：HTTP-01 驗證要求 VIP 恰好在主節點上。備節點為每張憑證新增一筆來源為「從 URL 拉取」的憑證，位址填主節點的：

```text
http://192.168.1.11:16680/api/ssl/certs/<憑證標識>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<憑證標識>/download?type=key
```

請求標頭填 `Authorization: Bearer <主節點上的 API 權杖>`，權杖需要憑證模組的寫入權限（下載內容含私鑰）。備節點每 30 分鐘拉取一次，主節點離線時繼續使用現有憑證。站台依網域名稱比對憑證，兩台機器的憑證標識不必相同。主節點啟用了 [管理介面 HTTPS](/zh-TW/docs/guide/hardening) 時改用 `https://` 位址；下載內容含私鑰，兩台機器之間不是可信內網時務必使用 HTTPS。

### 4. keepalived

兩台機器都安裝 keepalived（Debian/Ubuntu：`apt install keepalived`），主節點的 `/etc/keepalived/keepalived.conf`：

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

備節點相同，把 `state` 改為 `BACKUP`、`priority` 改為 `100`。設定了安全入口時，在 curl 指令中加上 `-H 'Authorization: Bearer gtl_xxxx'`。漏帶權杖時健康檢查一直回傳 404，該節點停在 FAULT 狀態、不會接管 VIP。

健康檢查連續失敗 2 次（約 4 秒）後，主節點進入 FAULT 狀態並釋放 VIP，備節點接管；主節點恢復後 VIP 自動轉回。最後把路由器的連接埠對應、內網 DNS 或 DDNS 記錄指向 VIP `192.168.1.10`。

### 使用負載平衡器

已有 HAProxy 等負載平衡器時不需要 keepalived，把兩台 Gately 作為後端，用健康檢查介面判斷是否可用。以 HTTPS 由 Gately 終結為例：

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` 傳遞訪客真實 IP，需要在 Gately 的監聽上開啟「接收 PROXY 協定」，並把負載平衡器加入「可信 PROXY 來源」。去掉 `backup` 即為兩台同時接入流量；此時登入失敗計數、封鎖、WAF 計數等狀態在兩台之間不共用，同一訪客的請求建議用工作階段保持固定到一台。

## 切換時的影響

- 已建立的連線（下載、WebSocket、TCP 轉發）會中斷，用戶端重新連線後到達新節點；
- 站台網頁認證的登入狀態繼續有效；管理介面的登入狀態兩台各自獨立，請分別透過各自的位址管理；
- 備節點接管期間，DDNS、憑證簽發、排程任務、通知等只在主節點設定的功能不執行，主節點恢復後照常繼續；
- 共用使用者在備節點上自助修改的密碼、註冊的 Passkey 寫在備節點本機，主節點恢復後的下一次同步會覆寫它們；
- 訪客稽核、日誌與流量統計分別記錄在各自的機器上。
