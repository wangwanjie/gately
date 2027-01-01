# Tailscale / NetBird / EasyTier / WireGuard / frp / cloudflared

Tailscale、NetBird、EasyTier、frp 與 cloudflared 以行程託管方式整合官方程式：自動重啟、日誌彙整到介面、設定在介面中完成。Gately 本體並未內建這些程式，可以在頁面中線上安裝、更新與回滾。WireGuard 內建在 Gately 中，不需要安裝外部程式，見 [WireGuard](#wireguard)。

## 線上安裝、更新與回滾 {#install}

frp、Cloudflare 通道、Tailscale、NetBird、EasyTier、[File Browser](/zh-TW/docs/modules/tools#filebrowser) 與 [rclone 掛載](/zh-TW/docs/modules/tools#rclone) 頁面下方都有「線上安裝」卡片：

- **下載安裝 / 更新到最新版**：從上游下載最新正式版，依上游記錄的 SHA-256 校驗，確認能在本機執行後安裝到設定目錄的 `bin/`，完成後自動重啟使用該程式的行程。已經是最新版時不會重複下載；
- **檢查更新**：只查詢上游最新正式版，不下載；有新版本時卡片標題旁顯示「新版本」。開啟[自動檢查更新](/zh-TW/docs/guide/install#update-check)時，Gately 每 12 小時為已安裝的程式檢查一次，發現新版本時發布 `program.update` 通知；
- **安裝指定版本**：填寫版本號（例如 frp 的 `v0.65.0`、cloudflared 的 `2025.8.0`、Tailscale 的 `1.90.2`），可用於降級；
- **下載代理**：每個程式可以單獨設定，支援 http、https 與 socks5，開始安裝時儲存；留空時使用「關於」頁的更新代理；
- **舊版本與回滾**：被更新或回滾替換下來的版本儲存在 `bin/.versions/` 下，最多保留 3 個。新版本有問題時在清單中點「回滾」即可切回，目前版本同樣會保留，之後還能再切回來；
- **解除安裝**：刪除 `bin/` 下安裝的程式與全部舊版本，模組設定保留。之後使用該程式的行程會重啟，`PATH` 中有同名程式時改用它，沒有時無法執行。

| 程式 | 來源 | 安裝的檔案 |
| --- | --- | --- |
| frp | GitHub fatedier/frp | `frpc`、`frps` |
| cloudflared | GitHub cloudflare/cloudflared | `cloudflared` |
| Tailscale | pkgs.tailscale.com 靜態套件，僅 Linux | `tailscale`、`tailscaled` |
| NetBird | GitHub netbirdio/netbird，Linux、macOS、Windows | `netbird` |
| EasyTier | GitHub EasyTier/EasyTier，Linux（amd64、arm64、armv7、armhf、arm、mips、mipsel、riscv64、loongarch64）、macOS、Windows、FreeBSD | `easytier-core`、`easytier-cli`（發布包裡的 zip，安裝 SHA-256 取自 GitHub 記錄的摘要） |
| FileBrowser Quantum | GitHub gtsteffaniak/filebrowser | `filebrowser` |

Tailscale 在 macOS 與 Windows 上沒有可直接執行的程式套件，請使用官方安裝程式，再於設定中填寫路徑。卡片會提示目前平台不支援的情況。

## 恢復預設設定 {#reset}

頁首的「恢復預設設定」與解除安裝分開處理：停止該模組的全部行程，把設定（包括程式路徑與下載代理）恢復為預設值，並刪除 Gately 為它產生的檔案，安裝的程式保留。

| 模組 | 清除的內容 |
| --- | --- |
| frp | 全部 frpc / frps 實例、代理與程式設定，`frp/` 下產生的設定檔 |
| Cloudflare 通道 | 全部通道與程式設定 |
| Tailscale | 全部實例與程式設定，預設狀態目錄中的登入狀態；使用預設狀態目錄的託管 tailscaled 執行中時先登出。自訂的狀態目錄與系統已有的 tailscaled 不處理 |
| NetBird | 全部實例與程式設定，預設狀態目錄中的登入狀態與金鑰；使用預設狀態目錄的託管常駐程式執行中時先登出，本機從組網中刪除。自訂的狀態目錄與系統既有的 NetBird 服務不處理 |
| EasyTier | 全部實例與程式設定（含網路金鑰）；EasyTier 不在設定目錄保存其他狀態 |
| File Browser | 全部實例與程式設定，各實例的使用者、分享連結與快取；共享目錄中的檔案不受影響 |
| rclone 掛載 | 先卸載全部掛載點，再清除掛載點、程式設定與快取；網路硬碟中的檔案不受影響 |

舊設定保存在 [設定歷史](/zh-TW/docs/guide/audit) 中，誤操作時可以還原。要徹底移除，先解除安裝程式，再恢復預設設定。介面為 `DELETE /api/{module}/install`（解除安裝）與 `POST /api/{module}/reset`（恢復預設設定）。

## 程式放置

依以下順序尋找可執行檔：

1. 模組設定中填寫的路徑；
2. 設定目錄下的 `bin/` 子目錄（線上安裝的位置）；
3. `PATH`。

填寫了路徑時線上安裝的版本不會生效，卡片會提示。也可以自行把執行檔放進設定目錄，Docker 部署時例如 `./gately-data/bin/frpc`。Tailscale 需要同時提供 `tailscale` 與 `tailscaled`；使用系統既有的 tailscaled 時，安裝的 `tailscale` 指令最好與常駐程式版本一致。

權杖與金鑰以 0600 權限儲存，cloudflared 的權杖透過環境變數傳遞，不會出現在行程清單中。

## Tailscale

支援多個實例：每個實例執行一個獨立的 tailscaled（狀態目錄、控制通訊端、WireGuard 連接埠與行程互不相同），可以把同一台機器分別加入不同的 tailnet，例如一個核心 TUN 實例連遠端 Headscale、一個使用者態實例連本地 Headscale。

- 新實例的狀態目錄預設為設定目錄下的 `tailscale/<實例 key>`；也可以填寫已有的狀態目錄（例如原先 tailscale 容器掛載的目錄），沿用原節點身分，無需重新註冊；
- 同時啟用的核心模式（託管且未開啟使用者態網路）實例最多一個：tailscaled 的路由表與防火牆標記是固定的，兩個核心實例會互相覆蓋。控制通訊端、狀態目錄與固定的 WireGuard 連接埠也不能被兩個實例共用，儲存或啟用時會提示衝突；
- 修改、啟停一個實例只重新啟動它自己的 tailscaled，日誌來源帶實例名稱（如 `tailscaled:家裡`）；
- 從 0.6.4 及更早版本升級時，原來的單一設定自動遷移為名為 `tailscale` 的實例，狀態目錄、控制通訊端與啟動參數保持不變；
- 程式路徑（tailscaled、tailscale）與線上安裝為所有實例共用。

每個實例支援：

- 託管 `tailscaled`（使用者空間網路，對容器友善）或接入系統既有的常駐程式；
- 驗證金鑰或登入連結，支援 Headscale；
- 子網路由與出口節點；
- 節點清單與 SOCKS5 代理。該代理沒有認證，監聽位址不限於本機（如 `0.0.0.0` 或區域網路 IP）時介面會提示，建議只監聽 `127.0.0.1`；
- 固定 WireGuard UDP 連接埠，方便在防火牆放行直連；
- **自動放行防火牆**（託管的核心模式實例，新實例預設開啟，僅 Linux）：tailscaled 自己的放行規則寫在單獨的表裡，OpenWrt fw4 等防火牆仍會丟棄來自 `tailscale0` 的連線，其他節點存取本機的 Tailscale IP 或經本機存取子網路由時不通。開啟後 Gately 放行來自該網卡的入站與經它進出的轉送（tailscaled 額外參數用 `--tun` 改了網卡名時用改後的名字），固定了 WireGuard 連接埠時一併放行該 UDP 連接埠。規則與 EasyTier 的自動放行相同：防火牆重載後 30 秒內補回，實例停用、刪除或 Gately 結束時撤銷。使用者態網路與不託管常駐程式的實例沒有這個開關；
- tailscaled 額外參數與環境變數。主機 iptables 是 nf_tables 後端時，在環境變數中加入 `TS_DEBUG_FIREWALL_MODE=nftables`，子網轉發才會生效。

### Serve / Funnel {#tailscale-serve}

已啟用且連線到 tailnet 的實例，狀態卡片裡有「Serve / Funnel」規則清單，用來把本機或內網的服務對應到節點的 HTTPS 位址 `https://<節點名>.<tailnet>.ts.net`：

- 每條規則包含協定、連接埠、存取路徑（預設 `/`）與後端位址。後端位址只寫連接埠表示本機（如 `8080`），也可以寫完整位址 `http://192.168.1.5:5000`；後端使用自簽憑證時寫 `https+insecure://主機:連接埠`；
- 協定可選 HTTPS（預設，連接埠預設 443）或 HTTP（連接埠預設 80，只在 tailnet 內可用）。HTTPS 需要控制伺服器簽發憑證；Headscale 不支援，`tailscale serve --https` 會回傳 `501 Not Implemented`，清單會提示改用 HTTP。規則依節點的 MagicDNS 名稱回應，直接用節點 IP 存取會得到 404，請用清單中顯示的位址；
- 預設只對 tailnet 內的裝置開放；開啟 **對公網開放（Funnel）** 後任何人都能存取，此時連接埠只能用 443、8443、10000，同一連接埠上的規則需要統一開啟或關閉；
- 規則儲存後在背景逐條套用，清單裡顯示每條規則是否已生效、存取位址（可複製）與失敗原因；實例尚未登入時規則只儲存，登入完成後自動套用；
- 規則清單是唯一事實來源：套用時會先清空節點上既有的 Serve 設定再逐條新增，命令列裡手動新增的設定會被覆蓋，介面會提示這類設定的數量；規則全部刪除、有規則的實例停用或刪除時同樣會清空（使用系統內建的 tailscaled 時 Funnel 不會在 Gately 之外繼續開放）；
- 使用前需要在 Tailscale 管理後台開啟 HTTPS 憑證，Funnel 還需要在存取控制裡給該節點授予 `funnel` 屬性；Headscale 不支援 Funnel。命令等待授權逾時時，錯誤訊息裡帶有開啟連結。

### Services：每個應用程式獨立的名稱 {#tailscale-services}

「Services」清單用來發布 [Tailscale Services](https://tailscale.com/docs/features/tailscale-services)：每個應用程式在 tailnet 內有自己的名稱，例如 `https://flowplan.<tailnet>.ts.net`，不需要按連接埠區分，也不需要為每個應用程式單獨執行一個 Tailscale 實例。

使用步驟：

1. 在 Tailscale 存取控制的 `tagOwners` 中定義一個標籤（如 `tag:server`），編輯實例把它填入「節點標籤」。只有帶標籤的節點才能發布 Service，修改標籤後可能需要重新登入；
2. 在實例卡片的「Services」中新增 Service，填寫名稱與一個或多個連接埠。例如 `forgejo` 可以同時有 HTTPS 443 → `3000` 與 TCP 22 → `2222`；
3. 在 Tailscale 管理後台的 Services 頁面定義同名的 Service（連接埠需一致）並核准本節點，或在存取控制中用 `autoApprovers.services` 自動核准。核准後狀態由「等待核准」變為「已生效」。

說明：

- 連接埠協定可選 HTTPS、HTTP 與 TCP。TCP 連接埠可附帶 PROXY 協定 v1 / v2，支援該協定的後端能看到用戶端的 Tailscale 位址；HTTPS 需要 tailnet 開啟 HTTPS 憑證；
- 儲存後只套用有變化的連接埠，其他 Service 不中斷；停用、刪除 Service 或停用實例時停止發布，Gately 或容器重新啟動後自動恢復；
- 同一節點上由命令列或其他工具發布的 Service 會列出名稱，不會被更動，套用 Serve / Funnel 規則時也會保留；
- 需要 Tailscale 1.86 或更高版本。Headscale 不支援 Services；Tailscale 不支援為單一 Service 開啟 Funnel。

自動建立定義：預設需要在 Tailscale 管理後台手動定義 Service。也可以在管理後台建立一個只有 Services 寫入權限的 OAuth 用戶端，把 Client ID 與 Client Secret 填入實例進階設定的「自動建立 Service 定義」：

- 儲存 Service 時自動建立缺少的定義，連接埠與標籤變化時同步更新，後台填寫的備註、位址等內容保留。定義中的連接埠與 Gately 保持一致，因為發布同一個 Service 的節點必須設定定義中的全部連接埠；多個節點發布同一個 Service 時請使用相同的連接埠；
- 可以為 Service 填寫標籤，搭配 `autoApprovers.services` 依標籤自動核准，例如 `"tag:web": ["tag:server"]`。沒有自動核准策略時仍需在後台核准節點。在 Gately 中移除的標籤會從定義中移除，沒有在 Gately 中填寫過的標籤保留，在清單和編輯框中灰顯，只能在後台移除；
- 憑證無效或 Tailscale 介面無法使用時，清單會顯示原因，本機的發布與停用不受影響；
- 刪除 Service 或修改名稱時，原來的定義一併從 tailnet 刪除；停用 Service、刪除整個實例時保留。刪除失敗時清單會顯示原因，可以重試或選擇保留定義；
- Gately 在定義的註解 `gately.cn/owners` 中記錄由哪個實例管理，只修改和刪除自己管理的定義。在後台、由其他工具或其他 Gately 實例建立的同名定義標為外部建立，點「接管」後才由該實例管理。在管理後台編輯定義會清掉這筆記錄，定義重新顯示為外部建立時再點一次「接管」即可；
- 使用 Headscale 等自建控制伺服器時不能填寫 OAuth 憑證。

## NetBird

支援多個實例：每個實例執行一個獨立的 NetBird 常駐程式（狀態目錄、控制位址、WireGuard 連接埠與行程互不相同），可以把同一台機器分別加入不同的 NetBird 網路，例如一個核心模式實例連官方雲、一個使用者態實例連自建管理服務。

- 新實例的狀態目錄預設為設定目錄下的 `netbird/<實例 key>`，控制位址預設為狀態目錄下的 `netbird.sock`；也可以填寫已有的狀態目錄（例如原先 NetBird 容器掛載的 `/var/lib/netbird`），沿用原節點身分，無需重新註冊；
- 同時啟用的核心模式（託管且未開啟使用者態網路）實例最多一個：NetBird 核心模式使用固定的路由表、防火牆標記與 nftables 表，預設網卡名都是 `wt0`，兩個核心實例會互相覆蓋。狀態目錄與控制位址不能被兩個實例共用；託管實例的 WireGuard 連接埠不能相同（0 視為預設的 51820，連接埠被占用時 NetBird 會悄悄換成隨機連接埠）；託管的使用者態實例的 SOCKS5 位址不能相同（留空視為 `127.0.0.1:1080`）；儲存、啟用、批次啟用與複製時都會提示衝突，手動改出衝突的設定中，排在後面的衝突實例不會啟動並顯示原因；
- 系統中另裝的 NetBird 服務也受這條限制：啟用或啟動託管的核心模式實例前，Gately 會查詢已啟用的外部實例與系統預設控制通訊端 `/var/run/netbird.sock`（存在時），並檢查本機是否已有 `wt` 加數字的 NetBird 網卡（不屬於 Gately 託管的實例時）。發現另一個已連線的核心模式 NetBird 時，儲存或啟用會提示衝突，實例不啟動並顯示原因；停止對方或為本實例開啟使用者態網路後重新啟動實例即可。殘留網卡可用 `ip link delete wt0` 刪除。外部服務改了網卡名稱且控制通訊端不可見（例如 Docker 未掛載）時無法發現，這種組合不受支援；
- 修改、啟停一個實例只重新啟動它自己的常駐程式，日誌來源帶實例名（如 `daemon:家裡`、`netbird:家裡`）；登入連結、裝置碼、節點列表與登出也按實例顯示；
- 刪除實例時，使用預設狀態目錄的託管實例會先登出再刪除該目錄；自訂狀態目錄與遷移來的舊目錄保留，便於新建實例時沿用；
- 從 0.6.4 及更早版本升級時，原來的單個設定自動遷移為名為 `netbird` 的實例，狀態目錄（設定目錄下的 `netbird`）、控制位址、啟動參數與環境變數保持不變；
- 程式路徑與線上安裝為所有實例共用。

每個實例支援：

- 加入 NetBird 官方雲或自建管理服務（填寫管理服務位址）的組網；
- 設定金鑰或登入連結認證。Linux 下的登入連結是裝置碼登入，可以在任意裝置上開啟；macOS 與 Windows 上通常只能在執行 Gately 的這台電腦上用瀏覽器完成登入，遠端管理時請使用設定金鑰。連結過期後自動更新；
- 託管 `netbird` 常駐程式（使用者態網路，容器友善）或接入系統已安裝的 NetBird 服務；
- 使用者態網路下預設允許其他節點存取本機服務（包括只監聽 127.0.0.1 的服務，仍受管理端存取策略限制），本機程式透過 SOCKS5 代理（預設 `127.0.0.1:1080`）存取組網內的裝置；
- SOCKS5 代理沒有認證，監聽位址不限於本機時介面會提示。0.75 之前的 NetBird 在使用者態網路下會忽略設定的位址，總是在 `0.0.0.0` 上提供無認證的 SOCKS5 代理，其他裝置可以經由它存取組網；Gately 託管守護行程時偵測到這類版本會在日誌中警告，請升級到 0.75 或更新版本；
- 網路路由、出口節點與存取策略在 NetBird 管理端設定，Gately 中可以選擇是否接受路由、是否作為路由節點、是否接受 DNS 以及拒絕入站；
- 節點清單顯示直連或中繼、延遲與網路路由；
- 固定 WireGuard 連接埠，常駐程式額外參數與環境變數（NetBird 文件中以 `NB_` 開頭的進階選項）；
- 關閉使用者態網路時使用核心 WireGuard：需要 root 與 TUN 裝置，會建立 `wt0` 網路介面並自行加入防火牆規則（在 OpenWrt fw4 等防火牆的 input / forward 鏈中放行 `wt0`，firewalld 系統中把網卡加入 trusted 區域，因此 NetBird 不需要「自動放行防火牆」開關），本機服務要監聽在所有位址或組網位址上才能被其他節點存取；
- `netbird` 程式約 41 MB，執行時記憶體約 60 MB，線上安裝還會在 `bin/.versions/` 保留最多 3 個舊版本。快閃記憶體較小的路由器請留意剩餘空間，可在安裝卡片中刪除舊版本，或把程式放在外部儲存並在設定中填寫路徑；
- 恢復預設設定與 `POST /api/netbird/instances/{key}/logout` 會從管理服務註銷本機，節點從組網中刪除，再次加入需要重新認證。

## EasyTier

支援多個實例：每個實例執行一個獨立的 `easytier-core` 行程，可以把同一台機器分別加入不同的組網。組網名稱與網路金鑰相同的節點互通；優先 P2P 打洞，打不通時經公共節點或自建節點中繼，連線協定支援 tcp / udp / ws / wss / quic / wg 等。

- **網路金鑰**：透過環境變數 `ET_NETWORK_SECRET` 傳給行程，不會出現在命令列，日誌中也會遮蔽；介面裡是帶「顯示 / 隱藏」的密碼框，列表與介面回傳的是遮蔽後的值。沒有金鑰時，知道組網名稱的人就能加入組網，所以共享本地網段或允許作為出口節點時必須設定金鑰；金鑰不能寫在額外參數裡（會出現在行程命令列中）；
- **節點位址（peers）**：每行一個，例如 `tcp://public.easytier.cn:11010`；
- **監聽位址（listeners）**：必須寫成 `協定://位址:連接埠`，留空則不監聽任何連接埠，只主動連線。作為中繼或公網節點時需要在防火牆放行這些連接埠，開啟「自動放行防火牆」後由 Gately 放行；
- **虛擬 IP**：自動分配（DHCP）或填寫固定 IPv4；兩者都沒有時只轉發資料，不建立網卡；
- **執行方式**：TUN 網卡需要 root 與 `/dev/net/tun`，Docker 需要 `NET_ADMIN` 與 `/dev/net/tun`；建立失敗時實例會顯示原因，行程不會結束。「使用者態網路」無需特權，適合容器，透過「連接埠轉發」存取組網內的服務；
- **不提供 SOCKS5 選項**：EasyTier 的 SOCKS5 監聽全部位址且沒有認證。連接埠轉發的綁定位址由你填寫，建議 `127.0.0.1`；綁定到非回環位址時介面會提示（轉發入口沒有認證）；
- **其他選項**：子網代理（`proxyNetworks`，可寫 `192.168.1.0/24->10.1.0.0/24` 對應）、出口節點（作為出口 / 使用出口）、延遲優先、KCP / QUIC 代理（在 UDP 掉包的網路上降低延遲）、網卡名，以及額外參數與環境變數（`ET_` 開頭的選項見 EasyTier 文件；唯讀帳號與唯讀權杖只能看到環境變數名，看不到額外參數）；
- **管理連接埠**：Gately 在 `127.0.0.1` 上為每個實例隨機分配並限定本機存取，狀態（本機虛擬 IP、NAT 類型、公網位址、監聽位址、節點的直連 / 中繼、延遲、掉包、流量）透過 `easytier-cli` 讀取；`easytier-core` 與 `easytier-cli` 一起安裝；
- **衝突檢查**：同時啟用的實例不能監聽同一個連接埠（TCP 與 UDP 分別判斷），不能綁定同一個本機轉發連接埠，使用 TUN 時網卡名不能相同；實例名稱不能重複。儲存、啟用與複製時都會檢查；
- 修改某個實例只重啟它自己；只改分組或備註不重啟；
- **自動放行防火牆**（新實例預設開啟，僅 Linux）：放行監聽位址的連接埠（只監聽 `127.0.0.1` 的不放行）；使用 TUN 網卡時，還在 input 鏈放行來自該網卡的流量、在 forward 鏈放行經該網卡進出的轉發，組網內的其他節點可以存取本機的虛擬 IP 與共享的區域網路網段。轉發到該網卡的流量只放行已建立連線的回包與內網私有位址（`10.0.0.0/8`、`172.16.0.0/12`、`192.168.0.0/16`、`fc00::/7`）發起的連線，區域網路裝置可以經本機存取組網，路由器 WAN 側發往組網網段的連線不放行；iptables 的 FORWARD 鏈中有 Docker 的 `DOCKER-USER` 或 ufw 的 `ufw-before-forward` 跳轉時，轉發規則插在它們之後，在那裡寫的限制對組網網卡照常生效。規則帶 Gately 的標記，插在系統防火牆（OpenWrt fw4 / fw3、ufw 等的 nftables 或 iptables；firewalld 系統改用 `firewall-cmd`，網卡加入 trusted 區域）已有鏈的最前面，防火牆重載後 30 秒內補回，實例停用、刪除或 Gately 結束時撤銷。為了讓規則在網卡出現前就寫好，未填寫網卡名時 Gately 依實例產生固定的網卡名（`et-` 加 8 位十六進位，實例卡片上可以看到），多個實例互不衝突；填寫了網卡名時使用填寫的。未設定網路金鑰時知道組網名稱的人都能加入，因此只放行連接埠、不放行網卡，介面會提示。連接埠轉發多用於本機或區域網路存取組網內的服務，不自動放行；
- **OpenWrt / iStoreOS / ImmortalWrt**：開啟自動放行後無需再手動新增網卡與防火牆區域。關閉自動放行時，EasyTier 的 TUN 網卡（預設名 `tun0`，可用「網卡名」固定）不屬於任何防火牆區域，fw4 的 input 預設丟棄，其他節點主動存取本機的虛擬 IP 會不通（本機存取別人沒問題），需要手動把網卡加入 lan 區域：`uci add_list firewall.@zone[0].device='tun0'`、`uci commit firewall`、`/etc/init.d/firewall reload`（`@zone[0]` 通常是 lan，請依實際區域調整；網卡名改過時使用改後的名字）。另外 ImmortalWrt 等精簡韌體預設沒有 `/dev/net/tun`，需要先安裝 `kmod-tun`（`apk add kmod-tun` 或 `opkg install kmod-tun`），否則 `easytier-core` 會啟動失敗並被反覆重啟，實例上會顯示原因；也可以改用「使用者態網路」；
- **Windows**：線上安裝會把 `easytier-core.exe`、`easytier-cli.exe` 與同目錄依賴的 `wintun.dll`、`Packet.dll`、`WinDivert64.sys` 一併安裝（缺少這些 DLL 程式無法啟動）；使用 TUN 網卡需要以管理員身分執行 Gately（作為服務執行時即為 SYSTEM）；
- 程式體積隨平台不同：Linux x86_64 上 `easytier-core` 約 7.5 MB、`easytier-cli` 約 3 MB，macOS arm64 上分別約 21 MB 與 9 MB；Windows x86_64 的完整發布包（含依賴庫）約 32 MB。

在 UDP 打洞困難（NAT 類型嚴格、與中繼之間 UDP 掉包率高）的網路裡，可以比較 EasyTier 與 Tailscale 的直連效果；EasyTier 的中繼節點可自選，包括中國大陸節點。

## WireGuard {#wireguard}

在本機建立 WireGuard 網卡，把多台伺服器、VPS、路由器（如 MikroTik、OpenWrt）與內網連成私有網路。WireGuard 內建在 Gately 中，不需要安裝外部程式。每個實例是一張網卡，可以同時作為伺服器（監聽連接埠，等對端連入）與用戶端（主動連線填寫了位址的對端），一台 Gately 就能當多地組網的中心節點。

- **網卡與驅動**：Linux 上優先建立核心 WireGuard 網卡，效能最好，只需要 `NET_ADMIN` 權限（官方 Docker 部署方式已帶）；核心沒有 WireGuard 模組時自動改用內嵌的使用者態實作（wireguard-go），這時需要 `/dev/net/tun`（Docker 加 `--device /dev/net/tun`）。也可以在「進階」裡固定驅動。macOS 只有使用者態，網卡名由系統分配（`utunN`），需要以 root 執行。Windows 與 FreeBSD 暫不支援。兩種驅動都開放與官方工具相同的控制介面，主機上的 `wg show` 能看到 Gately 建立的網卡；
- **網卡位址**：本機在隧道中的位址，例如 `10.8.0.1/24`，可同時寫 IPv6（如 `fd08::1/64`），遮罩決定隧道網段；
- **私鑰**：新增時留空由 Gately 產生，公鑰顯示在列表中，可一鍵複製給對端；私鑰在介面與 API 中會被遮蔽；
- **監聽連接埠**：作為伺服器時填寫固定 UDP 連接埠（常用 `51820`），並在路由器或雲端伺服器安全群組放行；只主動連線對端時可以填 0（隨機連接埠）；
- **對端**：每個對端填寫公鑰、AllowedIPs，可選預共享金鑰、對端位址與保活間隔：
  - **AllowedIPs** 是經該對端收發的位址：對端的隧道位址（如 `10.8.0.2/32`），以及對端後面的區域網路網段（如 `192.168.2.0/24`）。同一網段不能屬於兩個啟用的對端。Gately 為這些網段新增經該網卡的路由，但不新增預設路由（`0.0.0.0/0`、`::/0`，以及 `0.0.0.0/1` + `128.0.0.0/1` 這類前綴短於 /8、IPv6 短於 /7 的大網段）：接管本機預設路由會讓本機（包括管理介面）的流量全部進入隧道。與系統已有路由衝突的網段（例如誤寫成本機所在的區域網路）也不新增，運行狀態中會提示；
  - **對端位址**留空表示等對端連入（伺服器用法）；填寫 `主機:連接埠` 後本機主動連線對端（用戶端用法）。網域會在交握超過約 2 分鐘沒有更新時重新解析，適合對端使用 DDNS；
  - **保活間隔**：本機在 NAT 之後、又需要對端能隨時存取本機時填 25；
- **產生對端設定**：點「新增對端」會自動產生金鑰對，並按網卡網段分配下一個空閒位址。金鑰對由 Gately 產生的對端，儲存後可以點對端旁的「設定」查看 wg-quick 格式的設定檔與 QR Code：手機 WireGuard App 掃碼匯入，電腦或路由器下載 `.conf` 匯入。匯出的設定以本機為 `[Peer]`，`Endpoint` 取「本機公網位址」（可以填 DDNS 網域），`AllowedIPs` 預設為本網卡的網段，可以按對端改成 `0.0.0.0/0, ::/0` 讓對端全部流量經本機（需開啟轉發與來源位址轉換），還可以寫入 DNS。對端自己產生金鑰時，填寫它的公鑰即可，這類對端不能匯出設定；
- **允許轉發**（僅 Linux）：對端可以經本機存取本機所在的區域網路或其他網路。Gately 開啟核心 IP 轉發，在獨立的 nftables 表中放行該網卡的轉送，並在系統防火牆已有的 forward 鏈（OpenWrt fw4、firewalld 等）開頭插入帶 Gately 標記的放行規則；沒有 nftables 時使用 iptables。Docker 等使用 iptables-nft 的 `ip filter FORWARD` 鏈改用 iptables 命令寫入，並插在 Docker 的 `DOCKER-USER` 與 ufw 的 `ufw-before-forward` 跳轉之後，在那裡寫的限制對 WireGuard 對端照常生效；開啟 IPv6 轉發前，會把 `accept_ra` 為 1 的網卡改為 2，本機仍能透過路由通告取得 IPv6 預設路由。防火牆重載或 `nft flush ruleset` 清掉規則後，約 1 分鐘內補回。容器內 `/proc/sys` 唯讀、主機又沒開 IP 轉發時，運行狀態會提示在主機執行 `sysctl -w net.ipv4.ip_forward=1`；停用時不關閉 IP 轉發（它是全域開關，可能被其他程式依賴）；
- **來源位址轉換**：開啟轉發後可以再開啟，對端經本機存取其他網路時把來源改成本機位址（masquerade），區域網路裡的裝置不需要新增回到隧道網段的路由；
- **自動放行防火牆**（僅 Linux）：放行監聽連接埠（UDP）與該網卡的入站；
- **修改即生效**：只改金鑰、連接埠或對端時原地更新網卡，其他對端的連線不中斷；修改網卡名、驅動、MTU 或位址時重建網卡。同時啟用的實例網卡名與監聽連接埠不能相同；
- **不動系統已有的網卡**：同名網卡已存在且不是 Gately 建立的（例如 OpenWrt 用 UCI 設定的 `wg0`）時，實例不啟動並提示換一個網卡名。Gately 停止時刪除自己建立的網卡與規則；行程異常結束留下的核心網卡在下次啟動時清理；
- **運行狀態**：每個對端的在線狀態（3 分鐘內有過交握）、目前位址、最近一次交握與收發流量。

### 範例：一台 VPS 連接兩地內網 {#wireguard-example}

1. 在 VPS 的 Gately 新增網卡：位址 `10.8.0.1/24`，監聽連接埠 `51820`，本機公網位址填 `vps.example.com:51820`，開啟「允許轉發」；
2. 新增對端「家裡路由器」，AllowedIPs 寫 `10.8.0.2/32, 192.168.1.0/24`（家裡的區域網路）；新增對端「公司」，AllowedIPs 寫 `10.8.0.3/32, 192.168.2.0/24`；
3. 儲存後點對端旁的「設定」，把設定檔匯入兩地的路由器（MikroTik、OpenWrt 等原生 WireGuard 均可；如果兩地也執行 Gately，就在那裡新增網卡，把私鑰、位址與 VPS 的公鑰填進去）。匯出的 `AllowedIPs` 按需改為 `10.8.0.0/24, 192.168.1.0/24, 192.168.2.0/24`，兩地內網就能經 VPS 互訪；
4. 兩地路由器需要把對方網段的流量交給 WireGuard 網卡，並允許轉發；如果不想在兩地新增路由，可以在 VPS 上開啟來源位址轉換。

## frp

- **frpc 用戶端**：可新增多個 frpc 實例，每個實例連線一台 frps，獨立執行、單獨啟停與重新啟動；代理歸屬某個實例，支援 tcp / udp / http / https / stcp / xtcp，增刪改後只重新啟動所屬實例；
- **代理存取位址**：frpc 不知道 frps 的 HTTP / HTTPS 連接埠和子網域根網域，可在 frpc 實例的「存取位址」中填寫（本機也有 frps 實例時可一鍵填入；frps 前面還有反向代理或 CDN 時填訪客實際使用的協定和連接埠）。填寫後 http / https 代理的網域（含子網域拼出的完整網域）可點擊開啟、可複製完整位址，未填寫時照常顯示文字。存取位址只用於產生連結，修改後 frpc 不重新啟動。自訂網域儲存時與 Web 服務一樣統一為小寫和 punycode，帶連接埠、路徑的寫法會被拒絕；子網域只能填一級名稱（如 `nas`），與 frps 的要求一致；
- **frps 伺服器端**：可新增多個 frps 實例（使用不同連接埠），每個實例有連接埠白名單、子網域、控制台；
- **從舊版本升級**：0.5.9 及更早版本的單一 frpc / frps 設定會自動遷移為名為 `frpc` / `frps` 的實例，原有代理歸屬該 frpc 實例，程式路徑移到頁面下方的「程式」卡片；
- **frps 監聽位址**：「監聽位址」決定 frpc 連線連接埠監聽在哪，「代理監聽位址」決定 HTTP / HTTPS 連接埠和 tcp / udp 代理的遠端連接埠監聽在哪，留空都監聽所有位址。frps 放在 Gately 等反向代理之後時，把監聽位址填 `127.0.0.1`，在 Web 服務中把一個站點反代到 `127.0.0.1:<綁定連接埠>`，frpc 的傳輸協定選 websocket 或 wss 並連線該站點；代理監聽位址保持留空，tcp 代理的遠端連接埠照常對外開放。匯入 frps 設定時，原設定未寫 `proxyBindAddr` 會沿用 `bindAddr`，與 frps 的行為一致；
- **frps 的 KCP / QUIC 連接埠**：frps 執行個體可以另設「KCP 連接埠（UDP）」與「QUIC 連接埠（UDP）」（`kcpBindPort` / `quicBindPort`，0 表示不啟用），frpc 選擇 kcp 或 quic 傳輸協定時把伺服器連接埠填成對應的連接埠。KCP 連接埠可以與繫結連接埠相同，KCP 與 QUIC 連接埠不能相同；匯入 frps 設定與從 Lucky 遷移時一併讀取這兩個連接埠；
- **QUIC 調整**：frpc（傳輸協定為 quic 時）與 frps（設定了 QUIC 連接埠時）可以分別設定 QUIC 保活間隔、閒置中斷時間與最大並行串流，0 表示使用 frp 預設值（10 秒、30 秒、100000）。保活間隔必須小於閒置中斷時間，最大並行串流不超過 1000000；
- **frps 自動放行防火牆**：frps 執行個體開啟「自動放行防火牆」後，Gately 在執行個體執行期間於本機防火牆（nftables / iptables、飛牛 fnOS 系統防火牆）放行連線連接埠（TCP）、KCP / QUIC 的 UDP 連接埠與 HTTP / HTTPS 連接埠；填寫了監聽位址時只放行該位址，只監聽 `127.0.0.1` 的連接埠不放行。執行個體停止、停用、刪除或 Gately 結束時撤銷規則。frpc 申請的代理遠端連接埠是動態的，不在放行範圍內，需要時請在防火牆中手動放行；
- **frps 來源 IP 存取控制**：每個 frps 實例可設定白名單或黑名單，依來源 IP 決定 frpc 能否登入（連線綁定連接埠）。名單由手填的 IP / 網段和 Web 服務中的訂閱 IP 清單組成，符合任一項即視為在名單中；訂閱清單由 Web 服務模組定時下載，更新後立即生效，frps 不必重新啟動，下載成功前視為空清單。判斷在 frps 驗證權杖之前進行：Gately 在本機迴環位址開一個檢查端點，並在產生的 frps 設定末尾寫入 `[[httpPlugins]]`（`ops = ["Login"]`），因此只對 frpc 登入生效，tcp / udp 代理的遠端連接埠與 HTTP / HTTPS 連接埠照常對外開放。入侵防護的封鎖優先於名單：被封鎖的位址即使落在白名單網段內也無法登入，未設定存取控制的實例同樣遵守封鎖表，與是否開啟防火牆同步無關。被拒絕的 frpc 會收到 `gately: client address ... is not in the allowlist` 之類的錯誤，實例卡片顯示 Gately 啟動以來的拒絕次數。名單在 frpc 登入時檢查，作用於 frpc 連線 frps 的綁定連接埠：名單收緊或位址被封鎖後，已登入的 frpc 保持連線，下次登入時才被拒絕，需要立即生效時重新啟動該 frps 實例；stcp / xtcp 的 visitor 連線不經過登入檢查，需要限制時搭配[入侵防護](/zh-TW/docs/modules/guard)的防火牆同步。frps 放在反向代理之後（監聽位址填 `127.0.0.1`）時，frps 看到的來源是代理的位址，請改在 Web 服務站點上做 IP 存取控制；放在協定分流或連接埠轉發後面時，frps 看到的來源是本機位址，名單無法依訪客判斷，請在分流或轉發規則上設定來源 IP 存取控制；
- **frps 優先拒絕名單**：每個 frps 實例還可以設定「優先拒絕名單」（`ipDenyList` / `ipDenySets`），與白名單、黑名單模式無關：命中的來源一律拒絕，先於白名單、黑名單判斷，同時在白名單中的位址也會被拒絕；可手填 IP / 網段或引用訂閱清單，登入檢查的時機與限制與上一條相同，拒絕原因為 `client address ... is in the deny list`；
- **匯入既有設定**：頁首的「匯入設定」支援舊版 `frpc.ini` / `frps.ini`（含 `[common]` 段）與 frp 0.52+ 的 `toml`，可選擇檔案或貼上內容，並選擇匯入到既有實例或新增實例。先預覽解析結果與被忽略的欄位，再確認匯入；匯入到既有 frpc 實例時可選擇附加（同名代理保持不變）或取代該實例的全部代理。匯入到既有實例時沿用其啟用狀態，新增的實例預設停用；也可透過介面 `POST /api/frp/import` 呼叫。從 Lucky 遷移時，Lucky 中的每個 frpc / frps 實例都會匯入為 Gately 的實例。
- **加密與壓縮傳輸**：每個 frpc 代理有「加密傳輸」「壓縮傳輸」開關，產生的 frpc 設定寫作 `transport.useEncryption` / `transport.useCompression`；匯入 frpc 的 `toml`（`transport.*`）與舊版 INI（`use_encryption` / `use_compression`）時一併讀取。加密無需在 frps 上做對應設定；壓縮以 CPU 開銷換取頻寬。

### 執行狀態 {#frp-status}

- **frpc 代理狀態**：每個代理卡片顯示所屬 frpc 回報的狀態（執行中、啟動失敗、等待啟動、健康檢查失敗），啟動失敗時顯示 frpc 給出的原因，例如遠端連接埠不在 frps 允許的範圍內（`port not allowed`）或連接埠已被佔用；frpc 實例卡片彙總執行中的代理數。[網路自檢](/zh-TW/docs/modules/nettools)同樣會列出啟動失敗的代理。
- **frps 執行狀態**：frps 實例卡片顯示線上用戶端、線上代理與目前連線數，點「執行狀態」開啟詳情：近 60 分鐘每分鐘新連線的趨勢圖；代理清單含狀態、遠端連接埠或網域、目前連線、本分鐘與近 1 小時的連線數、今日流量、上線時間與來訪來源（來源 IP、所在地與連線次數），可依代理名稱、連接埠、網域或來源 IP 搜尋；用戶端清單含主機名稱、來源 IP、使用者名稱、版本與連線時間（需要 frps 0.65 以上）。手機上以卡片列出。
- **資料來源**：狀態來自 frp 內建的 webServer 介面。frps 沒有填寫控制台、frpc 的附加設定沒有設定 `webServer.port` 時，Gately 在本機回環位址的隨機連接埠開啟它，使用者名稱為 `gately`，密碼每次執行隨機產生，只寫入權限 0600 的設定檔；填寫了控制台時直接使用控制台的位址與帳號。webServer 開啟了 HTTPS（附加設定設定了 `webServer.tls.certFile`）時，位址為回環位址或本機網卡位址則不驗證憑證，自簽憑證也能讀取；其他位址照常驗證，驗證失敗時狀態中顯示原因。來訪來源由 Gately 從 frps 的連線日誌統計，只涵蓋 tcp 代理，保存在記憶體中（每個代理最近 64 個來源與近 60 分鐘的每分鐘計數），重新啟動 Gately 後清空；frps 日誌等級高於 info 時沒有來源資料。

### 附加設定 {#frp-extra}

表單只提供常用參數。frpc 與 frps 實例編輯視窗中的「附加設定」可以按 frp 設定檔的 TOML 格式貼上其餘參數，例如提高連線穩定性的連線池與心跳設定：

```toml
transport.poolCount = 5
transport.tcpMux = true
transport.tcpMuxKeepaliveInterval = 20
transport.heartbeatInterval = 20
transport.heartbeatTimeout = 90
transport.dialServerTimeout = 15
transport.dialServerKeepalive = 30
```

- 點號寫法與 `[transport]` 小節兩種寫法都可以，參數名與取值見 [frpc 設定](https://gofrp.org/zh-cn/docs/reference/client-configures/) 與 [frps 設定](https://gofrp.org/zh-cn/docs/reference/server-configures/)。同一個表不能同時用兩種寫法（frp 同樣會拒絕）。
- 儲存時附加設定逐層合併進 Gately 產生的設定，同名參數以附加設定為準（例如 `loginFailExit`）。本機有 frpc / frps 程式時還會用 `frpc verify` / `frps verify` 檢查合併後的設定，寫錯的參數名在儲存時就會提示，執行中的通道不受影響。
- 表單中已有的參數不能寫在附加設定裡，儲存時會列出衝突的參數名，請改在表單中填寫：frpc 的伺服器位址與連接埠、使用者名稱、權杖、傳輸協定與 QUIC 調節；frps 的監聽位址與各連接埠、代理監聽位址、子網域根網域、權杖、連接埠白名單、QUIC 調節與主控台的位址、連接埠、帳號密碼。由代理清單產生的 `proxies`、會讀取其他檔案或只啟動部分代理的 `includes` / `start` / `visitors`，以及 Gately 用來做來源 IP 存取控制的 frps `httpPlugins` 同樣不能寫。沒有填寫權杖時，可以在附加設定中改用 `auth.method = "oidc"` 等其他驗證方式。
- 匯入 frp 0.52+ 的 `toml` 時，表單沒有對應項的欄位自動放進附加設定，匯入預覽會列出這些欄位。
- 附加設定可能含有金鑰，唯讀帳號與唯讀權杖看不到其內容。

## Cloudflare 通道

- 權杖通道與 trycloudflare 臨時通道；
- 多通道、自動重啟；
- 顯示公網位址；
- 附加參數：通道編輯視窗中的「附加參數」附加在 `cloudflared tunnel` 之後、`run`（臨時通道為 `--url`）之前，例如 `--retries 10 --grace-period 60s --edge-bind-address 192.168.1.2`，支援引號，可用參數見 [cloudflared 執行參數](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/configure-tunnels/run-parameters/)。權杖、本機服務位址、`--config` 與憑證檔、協定、邊緣 IP 版本、日誌等級與自動更新由 Gately 管理，不能寫在這裡；唯讀帳號與唯讀權杖看不到附加參數。

### 路由規則 {#cloudflared-ingress}

權杖通道的公網主機名稱與回源服務（路由規則）儲存在 Cloudflare 上，執行中的 cloudflared 會自動拉取。在通道設定中填寫選填的 **API 權杖** 後，卡片上的「路由規則」可以直接編輯這些規則：

- 權杖需要「Cloudflare Tunnel：編輯」權限；要自動建立 DNS 記錄，還需要對應網域的「DNS：編輯」權限。帳號與通道 ID 從通道權杖中解析，無需另外填寫。
- 每條規則包含主機名稱、選填的路徑正規表示式與服務（如 `http://localhost:8080`、`ssh://localhost:22`、`http_status:404`），依序比對，符合第一條即轉送；可設定「不驗證回源憑證」和回源 Host 標頭，其他回源設定原樣保留。所有規則都未符合時使用預設服務，預設 `http_status:404`。
- 儲存後立即生效，無需重新啟動通道。若規則在此期間被 Cloudflare 控制台或其他地方修改，儲存會提示並顯示「重新載入」，避免覆蓋別人的修改。HTTP 類服務不能帶路徑，結尾單獨的 `/`（如 `http://nas:5000/`）儲存時會自動去掉，否則 cloudflared 會拒絕整份設定。
- 通道由本機設定檔管理時（介面會提示遠端規則不生效），儲存前需要再確認一次：寫入遠端設定後通道改為遠端管理，本機設定檔中的路由規則不再生效。
- 開啟「同步 DNS」時，為每個主機名稱建立開啟代理、指向 `<通道ID>.cfargotunnel.com` 的 CNAME 記錄；主機名稱已有其他記錄，或已有指向通道但未開啟代理的 CNAME（這時流量不會進入通道）時保持原樣並在結果中列出。只在通道所屬帳號下尋找網域。刪除規則時 DNS 記錄保留，需要時在 Cloudflare 中刪除。

## 如何選擇

| 情境 | 建議 |
| --- | --- |
| 在多台裝置之間組成私有網路 | Tailscale |
| 組網，並希望用戶端與管理端都開源、可以自建 | NetBird |
| 在 UDP 打洞困難或需要自選中繼節點的網路裡組網 | EasyTier |
| 用標準 WireGuard 連接伺服器、路由器與多地內網，不依賴第三方協調服務 | WireGuard |
| 自己有公網伺服器，把內網服務對應出去 | frp |
| 沒有公網 IP 也沒有伺服器，快速公開 Web 服務 | Cloudflare 通道 |
| 電信業者提供了可打洞的 NAT | [STUN 穿透](/zh-TW/docs/modules/stun) |
