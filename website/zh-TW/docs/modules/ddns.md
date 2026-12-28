# 動態網域（DDNS）

家用寬頻的公網 IP 會變動，DDNS 在 IP 變動後自動更新 DNS 解析，讓網域始終指向目前的位址。

## 支援的服務商

阿里雲（Alibaba Cloud）、Cloudflare、騰訊雲、DNSPod、華為雲、GoDaddy、Porkbun、dynv6、DuckDNS、Amazon Route 53、OVHcloud、Gandi、NS1、Bunny DNS、Namecheap、DynDNS2、騰訊雲 EdgeOne、阿里雲 ESA、百度智慧雲、火山引擎、DNS.LA、雨雲、時代互聯（Now.cn）、新網互聯（Eranet）、Tnet.hk、HiPM DNSMgr、Vercel、NameSilo、Dynadot、Spaceship、Name.com、Gcore、ClouDNS、deSEC，以及自訂回呼（用於未內建的服務商或自建介面）。

| 服務商 | 憑據 | 可用於憑證 DNS 驗證 |
| --- | --- | --- |
| DuckDNS | Token | 是 |
| Amazon Route 53 | Access Key ID / Secret Access Key，可選託管區域 ID | 是 |
| OVHcloud | Application Key / Secret 與 Consumer Key，接入點 ovh-eu / ovh-ca / ovh-us | 是 |
| Gandi | Personal Access Token | 是 |
| NS1 | API Key | 是 |
| Bunny DNS | Account API Key | 是 |
| 騰訊雲 EdgeOne | SecretId / SecretKey | 是 |
| 阿里雲 ESA | AccessKey ID / AccessKey Secret | 是 |
| 百度智慧雲 | AccessKey ID / SecretAccessKey | 是 |
| 火山引擎 | Access Key ID / Secret Access Key | 是 |
| DNS.LA | APIID / APISecret | 是 |
| 雨雲 | API Key | 是 |
| 時代互聯（Now.cn） | AccessInstanceID / AccessKeySecret | 是 |
| 新網互聯（Eranet） | AccessInstanceID / AccessKeySecret | 是 |
| Tnet.hk | AccessInstanceID / AccessKeySecret | 是 |
| HiPM DNSMgr | Base URL / API Token | 是 |
| Vercel | Access Token | 是 |
| NameSilo | API Key | 是 |
| Dynadot | Dynamic DNS 密碼 | 否 |
| Spaceship | API Key / API Secret | 是 |
| Name.com | Username / API Token | 是 |
| Gcore | Permanent API Token | 是 |
| ClouDNS | Auth ID / Auth Password | 是 |
| deSEC | API Token | 是 |
| Namecheap | 網域的 Dynamic DNS 密碼（僅 A 記錄） | 否 |
| DynDNS2 | 使用者名稱、密碼與更新網址，適用於 No-IP、Dynu 等相容 dyndns2 協定的服務 | 否 |

## 儲存常用憑證 {#saved-credentials}

DNS 服務商憑證可以儲存一次，在 DDNS 任務、SSL 憑證和快速建站中重複使用。在動態網域頁的「更多 → DNS 憑證」或 SSL 憑證頁的「DNS 憑證」中新增，填寫名稱、服務商與 API 憑證。

- 編輯 DDNS 任務或 SSL 憑證時，「憑證」選「已儲存的憑證」並選擇一份，服務商隨所選憑證決定；選「直接填寫」則在表單裡填寫，與以前相同。
- 已有憑證時，新增任務、SSL 憑證和快速建站預設選用第一份可用的憑證。SSL 憑證和快速建站只列出支援 DNS 驗證的服務商。
- 直接填寫時點「存為常用憑證」，可以把目前填寫的內容（包括已儲存的密鑰）存成一份憑證，表單隨即改用它。
- 修改憑證後，引用它的 DDNS 任務立即用新憑證重新同步，SSL 憑證在下次簽發或續期時使用新憑證。Cloudflare 的任務級「代理狀態」也儲存在憑證裡。
- 憑證清單顯示每份憑證被多少個任務或 SSL 憑證使用。仍被使用的憑證不能刪除，也不能更換服務商。
- 憑證儲存在設定目錄的 `dnscreds.json`，隨設定備份一起備份。API 權杖需要 `dnscreds` 權限才能讀寫憑證，查看密鑰明文需要寫入權限。

## TTL、Cloudflare 代理狀態與自訂回呼 {#ttl}

- **TTL**：記錄的 TTL 為 0 時新建記錄使用服務商的預設值（各家不同，例如 Cloudflare 為 1，即「自動」），更新已有記錄時按服務商的介面沿用原有 TTL 或使用預設值；此時記錄值沒有變化的解析不會因為 TTL 與服務商處不同而被改寫。
- **Cloudflare 代理狀態**：服務商選擇 Cloudflare 時，「基本」頁的「代理狀態」可選「不修改」「代理（橘色雲朵）」「僅 DNS（灰色雲朵）」：選代理或僅 DNS 時，同步會把已有記錄的代理改成該狀態；選「不修改」時不改動已有記錄的代理狀態，新建的記錄不開啟代理。「記錄」頁每筆 A、AAAA、CNAME 記錄還可以單獨設為「代理」或「僅 DNS」，覆蓋任務設定；預設「跟隨任務」。開啟代理後訪客連到的是 Cloudflare，只有 HTTP/HTTPS 常用連接埠可用；個人 NAS 通常選僅 DNS。修改代理狀態後儲存，下一輪檢查會重新同步。開啟代理的記錄 TTL 固定為 1（自動）。
- **自訂回呼**：回呼位址、請求標頭與請求本文中可以使用變數 `{ip}`、`{domain}`（完整網域）、`{subDomain}`（主機記錄）、`{zone}`（主網域）、`{recordType}`、`{ttl}`（TTL 為 0 時取 600）與 `{timestamp}`（目前 Unix 時間，單位為秒），位址中的變數值會做 URL 編碼。

## 取得 IP 的方式

- **URL**：請求公網 IP 查詢位址（可自行替換為任意服務，或自建）；
- **網卡**：直接讀取指定網卡的位址，適合擁有公網 IP 的裝置；
- **命令**：執行命令並取其輸出，適合特殊網路環境；
- **DHCPv6 租約**（僅 IPv6）：Gately 執行在 OpenWrt 路由器上時，依 DUID 從 odhcpd 的 DHCPv6 租約中取得區域網路裝置目前的 IPv6 位址，用於為區域網路裝置做 AAAA 解析。編輯任務時從租約列表選擇裝置（顯示主機名稱、DUID 與目前位址），裝置離線時也可直接填寫 DUID；資料優先透過 `ubus call dhcp ipv6leases` 讀取，讀不到時回退到 odhcpd 的租約檔案（`dhcp.odhcpd.leasefile`，預設 `/tmp/odhcpd.leases`）。「篩選正則」留空時只取公網位址，ULA（`fd00::/8`）與鏈路本地位址需要用正則（如 `^fd`）明確選擇；裝置有多個位址時優先剩餘有效期最長的。

支援 IPv4 與 IPv6。

## 記錄值變數 {#record-vars}

記錄值可以使用以下變數，每輪同步時替換為目前的值：

- `{ipv4Addr}`、`{ipv6Addr}`：本任務取得的 IPv4、IPv6 位址（A、AAAA 記錄留空時預設使用）；
- `{STUN_規則名_PORT}`、`{STUN_規則名_IP}`、`{STUN_規則名_ADDR}`：STUN 穿透規則目前的公網連接埠、IP、IP:連接埠，規則名中可以含底線。例如 TXT 記錄寫 `port={STUN_ssh_PORT}`，A 記錄寫 `{STUN_ssh_IP}`。

STUN 規則的公網位址變化後，引用它的任務會立即同步，不必等到下個檢查週期；規則未啟用或尚未穿透成功時，該記錄本輪略過，記錄狀態中會顯示原因。STUN 變數同樣可以在本任務的 Webhook 中使用。只在 Webhook 中引用時，位址變化後也會呼叫一次 Webhook。規則名稱也可以換成規則的 key。

## 批次新增記錄 {#batch}

編輯工作的「解析記錄」頁點「批次新增」，在文字框中每行輸入一個網域：

- 可以寫完整網域，也可以只寫主機記錄（如 `emby`），只寫主機記錄時掛在「預設主網域」下；
- 完整網域優先依預設主網域與既有記錄的主網域拆分，其餘依公共後綴推斷（如 `example.com.cn`），預覽中可以核對拆分結果；
- 網域後可以接類型與記錄值；不寫類型時依勾選的類型（A、AAAA）各新增一筆，記錄值預設 `{ipv4Addr}`、`{ipv6Addr}`；只寫 IP 位址時依位址推斷 A 或 AAAA；
- TTL、線路與備註對本次新增的記錄統一生效；空行與 `#` 開頭的行忽略，誤貼的 `https://`、連接埠與路徑會自動去掉。

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

與既有記錄重複的行會略過；有無效行時依行號列出原因，修改後才能新增。新增的記錄會出現在編輯表格中，儲存工作後生效。

## 通知

IP 變動或同步失敗時可呼叫 Webhook。回呼網址直連不通時，可在 Webhook 的「代理」中選擇全域更新代理或填寫 `http://`、`https://`、`socks5://` 代理位址；STUN 穿透與排程任務的 HTTP 請求同樣有這個選項。

Webhook 頁下方的「傳送測試」用目前填寫的內容（不必先儲存，也不要求已啟用）實際呼叫一次：IPv4 / IPv6 依任務的 IP 來源現取，`{successDomains}` 等網域變數以任務中已啟用的記錄作範例。結果視窗列出每個變數本次的取值（拿不到真實值的標為「範例」）、實際送出的請求（替換後的網址、請求標頭與內容）和回應，範本裡寫錯的變數名稱、引用了但目前沒有公網位址的 STUN 規則也會提示出來。

同步失敗通知（`ddns.failed`）在連續 3 輪同步失敗、或 2 輪失敗且間隔超過 5 分鐘後才發送，同一次連續失敗只發送一次；同步成功後計數歸零。日誌仍記錄每一次失敗。呼叫 DNS 服務商介面遇到 HTTP 5xx、逾時或連線錯誤時，會就地短暫退避後最多重試 2 次；4xx 不重試。

## 備註 {#remark}

記錄可以填寫「備註」，同步時寫入 DNS 服務商，在服務商後台的解析列表中可以看到。記錄備註留空時使用工作備註；兩者都為空時不改動服務商處已有的備註。只修改備註也會觸發一次同步。超過 100 個字元的部分不會寫入（Cloudflare 免費方案的上限）；阿里雲的備註最多 50 個字元，只能含中文、英文字母、數字與 `_ - , . ，。`，空格和其他符號會換成底線。

支援寫入備註的服務商：阿里雲、Cloudflare、騰訊雲、DNSPod（國內站與國際站）、華為雲。其他服務商的備註只儲存在 Gately 中。

## 刪除記錄與工作 {#delete}

刪除記錄（列表中記錄右側的刪除圖示，或在編輯頁移除已儲存的記錄後儲存）和刪除工作時，會彈出確認框，可以勾選「同時從 DNS 服務商刪除解析」：

- 勾選後先刪除服務商處的解析，全部成功才刪除 Gately 中的設定；任一筆失敗時顯示失敗原因，Gately 中的設定保持不變，可以重試或取消勾選；
- 只刪除由 Gately 同步的那一筆：同名、同類型（同線路）且值與 Gately 最近一次同步結果相同的解析；
- 以下情況不刪除，並提示原因：Gately 還沒有同步過這筆記錄（值未知）；服務商處的值與最近同步的值不一致（例如在主控台改過）；以記錄集管理的服務商（華為雲、Route 53、Gandi、NS1、GoDaddy）記錄集裡還有其他值。可以先同步一次，或到服務商主控台處理；
- 服務商處已經沒有這筆解析時視為成功；
- 編輯工作時刪掉記錄並勾選該項，儲存時先驗證待儲存的設定，驗證不通過時不刪除服務商處的解析；
- DuckDNS 的介面只能同時清除 A 與 AAAA。只刪除其中一種時，Gately 清除後會立即把另一種位址寫回，期間該網域會短暫沒有解析；刪除前向 DuckDNS 的權威 DNS 核對目前位址，本地網路接管了對外 DNS、無法核對時不刪除；
- Namecheap、DynDNS2 與自訂回呼不提供刪除介面，確認框中不顯示該選項，服務商處的記錄需要手動刪除。

勾選框的預設狀態在「全域設定」中設定。

## 全域設定 {#settings}

頁首「更多」選單中的「全域設定」包含：

- **啟用模組**：停用期間不檢查 IP，也不更新任何解析記錄；
- **刪除時同時刪除服務商記錄**：刪除記錄或工作時「同時從 DNS 服務商刪除解析」勾選框的預設狀態，預設不勾選，每次刪除時仍可修改。

## 使用建議

- 為 DNS 服務商建立僅具備解析編輯權限的子帳號金鑰，不要使用主帳號金鑰；
- 新增工作後點擊「強制同步」確認記錄已更新；
- 不再需要的記錄可以點擊列表中該記錄右側的刪除圖示直接移除，無需進入編輯頁；工作至少保留一筆記錄，是否同時刪除服務商處的解析見[刪除記錄與工作](#delete)；
- 任務清單為空時，可以從常見情境開始：「Cloudflare 家用寬頻 IPv4」「阿里雲 IPv4 + IPv6」「DNSPod 僅 IPv6」，點擊後開啟預先填好的任務表單；
- 主機記錄儲存為小寫，並以小寫傳給服務商（舊設定同樣處理）；A / AAAA 記錄值按位址比較，服務商回傳展開寫法或大寫的 IPv6 不會被視為變化；
- 公網 IP 查詢位址不再依賴任何專案方服務，可以在工作中隨時更換。

## 分組與排序

任務可以填寫「分組」（最長 64 個字元）。清單按分組顯示可摺疊的區塊：分組按首次出現的順序排列，未分組的任務排在最後，摺疊狀態儲存在瀏覽器中；頁首的搜尋框依任務與記錄篩選：任務的名稱、分組、備註或服務商相符時顯示該任務的全部記錄，否則只列出網域、類型、分組、備註或目前值相符的記錄；搜尋期間摺疊的任務卡片與記錄分組會自動展開。

點選「排序」進入排序模式：用箭頭上移、下移任務或整組移動；勾選多個任務後拖動其中任一項會一起移動，拖到其他分組的任務或分組標題上即加入該分組；工具列可以把選中的任務批次移到指定分組，留空則移出分組。順序和分組只影響清單顯示，修改後不會重新啟動任務。

滑鼠移到分組標題上，點鉛筆按鈕可以重新命名分組：組內條目一起改為新名稱，位置和順序不變；改成已有分組的名稱時，確認後兩個分組合併。
