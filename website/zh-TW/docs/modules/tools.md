# 檔案與維運工具

## WebDAV

在側邊欄「檔案服務 → 檔案共用」頁的「WebDAV」分頁中設定。

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `enable` | 關閉 | 啟用服務，啟用時至少需要一位使用者 |
| `listenIp` | 空 | 監聽位址，留空監聽所有位址 |
| `port` | 18800 | 監聽連接埠 |
| `tls` | 關閉 | 啟用 HTTPS，憑證由 [SSL 憑證](/zh-TW/docs/modules/ssl) 模組依 SNI 提供 |
| `mdns` | 關閉 | 在區域網路中廣播本服務（`_webdav._tcp`，開啟 HTTPS 時為 `_webdavs._tcp`），見[區域網路發現](#discovery) |
| `mdnsName` | 空 | 廣播時顯示的名稱，留空為「主機名 (Gately)」；不超過 63 位元組，不能包含點號 |
| `users` | 無 | 多使用者，每位使用者包含 `name`、`password`、`root`（絕對路徑目錄）與 `readOnly`，或使用 `mounts` 掛載多個目錄 |
| `sharedUsers` | 關閉 | 允許[共用使用者](#shared-users)登入本服務 |

每位使用者可以對應到一個目錄，也可以掛載多個目錄：

- **單一目錄**：填寫 `root` 與 `readOnly`，登入後根目錄就是該目錄。
- **多個目錄**：在介面中點「掛載多個目錄」，或在 `mounts` 中填寫多項，每項包含 `name`（顯示名稱，不能含 `/`，同一使用者內不可重複）、`path`（絕對路徑）與 `readOnly`。登入後根目錄依名稱列出各目錄，根目錄本身無法寫入，檔案也無法在不同目錄之間移動。
- 目錄（`root` 與 `mounts` 中的 `path`）不能是 Gately 的設定目錄或其中的目錄：設定目錄裡保存著登入金鑰，能登入檔案服務的使用者讀到它就能取得管理員身分。升級前已經儲存的這類目錄不再提供任何內容，其餘目錄與使用者照常使用，執行日誌會提示修改。包含設定目錄的目錄（例如把 `/vol1` 整個磁碟分享，Gately 的資料目錄就在其中）可以照常使用，設定目錄會被自動隱藏：列目錄時看不到，按路徑、經 `..`、符號連結或大小寫不同的寫法都存取不到，檔案也不能更名、移動或複製進出，包含它的上層目錄不能更名或刪除。[共用使用者](#shared-users)、儲存掛載的本機目錄與 Web 服務靜態站台的目錄同樣如此；File Browser 由外部程式直接讀取目錄，無法隱藏其中的設定目錄，共用目錄與設定目錄重疊（包括包含它）時一律拒絕。
- **備註**：`remark` 記錄帳號的用途（例如「客廳電視」「手機備份」），最多 200 個字元，只在管理介面顯示；[共用使用者](#shared-users)同樣可以填寫。
- **啟用與停用**：每位使用者（含[共用使用者](#shared-users)）都有啟用開關，欄位 `disabled` 為 `true` 表示停用，舊設定沒有該欄位即為啟用。停用的使用者保留全部設定，但即使密碼正確也不能登入；停用的本機使用者仍佔用其使用者名稱，同名的共用使用者在該服務中也不能登入。停用後已登入的連線隨服務重啟中斷（共用使用者在 WebDAV 中從下一個請求起拒絕）。停用的使用者仍算作已新增的使用者，使用者全部停用時服務照常啟用。
- **從儲存掛載選擇目錄**：目錄輸入框右側的硬碟按鈕列出已啟用的「儲存掛載」中的本機目錄，點選即可填入路徑（多個目錄時名稱為空會順便填入掛載點名稱）；File Browser 的共用目錄同樣可以這樣選擇。遠端 WebDAV 與 SMB 掛載不是本機目錄，不在清單中。

**登入限流**：WebDAV、FTP 與 SMB 對每個來源位址限制密碼錯誤的次數，15 分鐘內累計 10 次失敗後，該來源在視窗結束前的登入一律被拒絕（WebDAV 回傳 `429`，FTP 與 SMB 回傳登入失敗，SMB 同時在執行記錄寫入「登入失敗次數過多，已拒絕」），即使隨後輸入正確的密碼；成功登入不會清零失敗次數，IPv6 來源依 /64 網段合併統計。經 Gately Web 服務等本機反向代理存取 WebDAV 時，依代理傳來的訪客位址統計。失敗次數保存在各服務的模組中，修改設定或共用使用者後服務重新啟動也不會清零。每次登入失敗（含被拒絕）還會發布 `fileauth.failed` 事件，可在[入侵防護](/zh-TW/docs/modules/guard)中用「檔案服務登入失敗」範本依次數封鎖來源，事件說明見[通知中心](/zh-TW/docs/modules/notify)。

**連線逾時**：閒置的保持連線（keep-alive）2 分鐘後關閉，用戶端下次請求時重新連線；上傳時請求本文連續 2 分鐘沒有資料到達則中斷。穩定的慢速上傳與長時間的上傳下載不受影響。

**符號連結**：共享目錄經 os.Root 存取，目錄內指向共享目錄之外的符號連結無法被跟隨，讀取、寫入、列出目錄、更名、複製與移動都不會越出共享目錄，存取會被拒絕；指向共享目錄內的符號連結照常可用。

## FTP

在「檔案服務 → 檔案共用」頁的「FTP」分頁中設定，支援 FTP 與 FTPS。

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `enable` | 關閉 | 啟用服務，啟用時至少需要一位使用者 |
| `listenIp` | 空 | 監聽位址，留空監聽所有位址 |
| `port` | 2121 | 監聽連接埠 |
| `passiveStart` / `passiveEnd` | 0 | 被動模式資料連接埠範圍，均為 0 時由系統隨機分配；填寫時需滿足 1 ≤ 起始 ≤ 結束 ≤ 65535，並在防火牆與連接埠對應中放行該範圍 |
| `publicHost` | 空 | 被動模式對外通告的 IP，位於 NAT 之後時填寫公網或轉發後的 IP，僅支援 IP 位址，留空自動取連線位址 |
| `tlsMode` | 0 | 0 為明文與 FTPS 均可，1 為必須使用顯式 FTPS（`AUTH TLS`），2 為隱式 FTPS（連線即加密）；非 0 時憑證由 [SSL 憑證](/zh-TW/docs/modules/ssl) 模組依 SNI 提供 |
| `mdns` | 關閉 | 在區域網路中廣播本服務（`_ftp._tcp`），見[區域網路發現](#discovery)；隱式 FTPS 沒有對應的發現類型，不廣播 |
| `mdnsName` | 空 | 廣播時顯示的名稱，留空為「主機名 (Gately)」；不超過 63 位元組，不能包含點號 |
| `idleTimeout` | 900 | 連線閒置多少秒後中斷 |
| `connectionTimeout` | 30 | 建立資料連線的逾時秒數 |
| `disableActiveMode` | 關閉 | 僅使用被動模式，更適合 NAT 環境 |
| `users` | 無 | 多使用者，欄位同 WebDAV：`name`、`password`、`root`、`readOnly` 或 `mounts`，使用者名稱不可重複 |
| `sharedUsers` | 關閉 | 允許[共用使用者](#shared-users)登入本服務 |

**符號連結與擁有者**：使用者目錄同樣經 os.Root 存取，指向使用者目錄之外的符號連結無法被跟隨（目錄內的連結照常可用）；`SITE CHOWN` 一律拒絕。

## SMB

在「檔案服務 → 檔案共用」頁的「SMB」分頁中設定，把本機目錄分享給 Windows 檔案總管、macOS Finder、Linux 以及手機、電視上的 SMB 用戶端。協定實作內建於 Gately（基於 [gosamba](https://github.com/ahmetozer/gosamba)），支援 SMB 2.0.2 ~ 3.1.1、NTLMv2 認證與簽章，可要求 SMB 3 加密，不支援 SMB 1。僅 Linux 與 macOS 上可用。

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `enable` | 關閉 | 啟用服務，啟用時至少需要一位使用者 |
| `listenIp` | 空 | 監聽位址，留空監聽所有位址 |
| `port` | 445 | 監聽連接埠。Windows 只能連線 445；飛牛、群暉等 NAS 內建的 Samba 已佔用 445 時需改用其他連接埠，macOS、Linux 與多數播放器可以在位址中指定連接埠 |
| `requireEncryption` | 關閉 | 要求所有連線使用 SMB 3 加密，只支援 SMB 2 的舊裝置與部分電視將無法連線 |
| `mdns` | 關閉 | 在區域網路中廣播本服務（`_smb._tcp`），macOS Finder 的「網路」中可以直接看到，見[區域網路發現](#discovery) |
| `mdnsName` | 空 | 廣播時顯示的名稱，留空為「主機名 (Gately)」；不超過 63 位元組，不能包含點號 |
| `users` | 無 | 多使用者，欄位同 WebDAV：`name`、`password`、`root`、`readOnly` 或 `mounts`，使用者名稱不區分大小寫且不可重複 |
| `sharedUsers` | 關閉 | 允許[共用使用者](#shared-users)登入本服務 |

共享依使用者劃分，使用者登入後只能看到並連線自己的共享：

- **單一目錄**：共享名稱為使用者名稱，例如使用者 `alice` 的位址為 `\\192.168.1.2\alice`。
- **多個目錄**：每個目錄是一個共享，`name` 即共享名稱（同一使用者內不區分大小寫、不重複），可分別設為唯讀。不同使用者可以有同名共享，各自指向自己的目錄。

使用者名稱與共享名稱不能包含 `" / \ [ ] : ; | = , + * ? < >`，也不能以 `.` 開頭或結尾。NTLM 認證需要明文密碼，密碼以 bcrypt 雜湊儲存的使用者需要重新設定密碼。檔案以 Gately 行程的身分讀寫。

**登入前限制**：尚未完成登入的連線受到限制，避免空連線與惡意請求占用資源：連線後 30 秒內沒有收到下一個請求（包括連上後不送協商請求），或從連線起 60 秒仍未完成登入，連線即被中斷；登入前單個請求不得超過 128 KiB，超過時中斷；未登入的連線合計最多 256 條，單一來源最多 32 條（IPv6 依 /64 合併計數），超出的新連線直接關閉，執行日誌中的拒絕記錄最多每 30 秒一條。登入成功後這些限制解除，大檔案傳輸不受影響。

頁面下方的「連線位址」依已儲存的設定列出每個共享的位址：

- Windows：檔案總管網址列輸入 `\\主機\共享名稱`，或執行 `net use Z: \\主機\共享名稱 /user:使用者名稱`
- macOS：Finder「前往 → 連接伺服器」，輸入 `smb://主機:連接埠/共享名稱`（445 連接埠可省略）
- Linux：`mount -t cifs //主機/共享名稱 /mnt -o username=使用者名稱,port=連接埠`

排查用戶端連不上或認證失敗時，可以設定環境變數 `GATELY_SMB_DEBUG=1` 後重新啟動 Gately，協定除錯日誌會寫入執行日誌；排查完成後移除該變數。

## 區域網路發現 {#discovery}

WebDAV、FTP 與 SMB 都可以開啟「區域網路廣播」，透過 mDNS（Bonjour / DNS-SD）在區域網路中廣播服務，支援的用戶端不用輸入位址就能看到並開啟：

- **SMB**：macOS Finder 側邊欄的「網路」、Linux 檔案管理員（如 Nautilus 的「其他位置」）、Android 與電視上的多數 SMB 用戶端。Windows 檔案總管的「網路」用的是另一套發現協定，看不到 mDNS 廣播。
- **WebDAV / FTP**：Linux 檔案管理員（Nautilus 的「其他位置」等基於 GVfs 的檔案管理員）與支援 Bonjour 的 App（如部分 Android 檔案管理員與播放器）。macOS Finder 與 Windows 不顯示這兩類服務。

廣播名稱預設為「主機名 (Gately)」，與 NAS 內建的同類服務區分開，可在「廣播名稱」中改成任意名稱；同類服務重名時自動加「 (2)」等後綴。監聽位址留空時廣播收到查詢的網卡上本機的 IPv4 位址（不會廣播 Docker 網橋等其他網卡的位址），填寫具體位址時廣播該位址，填寫回環位址時不廣播。[導覽面板](/zh-TW/docs/modules/web#nav-panel)的連結也可以勾選「在區域網路中廣播」。

所有廣播共用一個回應器，與系統內建的 avahi、mDNSResponder 共用 5353 連接埠，只回答本機網段內的查詢。Docker 部署需使用 host 網路，橋接網路中的廣播到不了區域網路。

## 共用使用者 {#shared-users}

WebDAV、FTP 與 SMB 共用一份「共用使用者」，欄位與各服務的本機使用者相同（使用者名稱、密碼、`root` 與 `readOnly` 或 `mounts`），儲存在設定目錄的 `fileusers.json`。共用使用者在側邊欄「檔案服務 → 檔案共用」頁的「共用使用者」分頁統一維護，儲存後三個服務同時生效；各服務原有的本機使用者不受影響。頁面上方列出各服務是否允許共用使用者登入，以及與本機使用者同名或無法用於 SMB 的共用使用者。

- 每個服務單獨決定是否接受共用使用者：在各服務分頁的「共用使用者」卡片中開啟「允許共用使用者登入」（欄位 `sharedUsers`）並儲存後，共用使用者即可登入該服務；卡片同時列出已儲存的共用使用者及其備註、啟用狀態、存取路徑與唯讀/讀寫權限，點「管理共用使用者」進入「共用使用者」分頁；
- 與本機使用者同名時只按本機使用者驗證（SMB 不區分大小寫）；
- 共用使用者名稱不區分大小寫不可重複，也不能包含冒號；
- 修改共用使用者立即生效：WebDAV 在下一個請求按新設定驗證；FTP 與 SMB 在只修改了密碼時不重新啟動服務，只中斷改了密碼的使用者已登入的連線，被中斷的用戶端用新密碼重新連線，其他使用者不受影響；新增或刪除使用者、修改目錄或唯讀設定時會重新啟動服務，已連線的用戶端需要重新連線；
- 開啟開關且至少有一個共用使用者時，沒有本機使用者也可以啟用服務；
- 只靠共用使用者啟用的服務，修改共用使用者後必須仍有可登入的共用使用者（SMB 要求能用於 SMB），否則拒絕儲存；
- `fileusers.json` 被手動改壞（如密碼為空、目錄不是絕對路徑）時，共用使用者都無法登入，頁面上會提示，修改後儲存即可恢復；
- SMB 只接受明文密碼，使用者名稱與共用名稱還要符合 SMB 的字元限制，不符合的共用使用者會在「共用使用者」分頁、「SMB」分頁與執行日誌中提示並略過，WebDAV 與 FTP 仍可使用。

介面為 `GET` / `PUT /api/fileusers`，API 權杖需要 `fileusers:read` / `fileusers:write` 權限，讀取結果中的 `services` 列出各服務的使用情況。原來各服務下的 `GET` / `PUT /api/<服務>/shared-users` 已棄用，仍可使用並讀寫同一份清單：讀取沿用所在服務的讀取權限，修改需要同時具備 `webdav:write`、`ftp:write` 與 `smb:write`。

**自助修改密碼**：在「檔案共用」頁的「共用使用者」分頁開啟「自助修改密碼」並儲存後，共用使用者可以在任一開啟網頁認證的 Web 服務站點造訪 `https://站點網域/__gately_auth/password`，輸入使用者名稱、目前密碼和新密碼（8～128 個字元）修改自己的密碼，WebDAV、FTP、SMB 隨即使用新密碼（FTP 與 SMB 不重新啟動服務，只中斷該使用者已登入的連線，用戶端用新密碼重新連線）。原密碼為明文的仍以明文儲存，為 bcrypt 雜湊的以雜湊儲存；目前密碼錯誤與網頁登入共用限流與自動封鎖。開關儲存在 `fileusers.json` 的 `selfService` 欄位，介面欄位同名。網頁登入的共用使用者見 [Web 服務的自助修改密碼](/zh-TW/docs/modules/web#self-service-password)。

## File Browser {#filebrowser}

在「檔案服務」分組的「File Browser」中設定。Gately 託管 [FileBrowser Quantum](https://github.com/gtsteffaniak/filebrowser)：一個網頁檔案管理器，可以線上預覽圖片、影片與文件、上傳下載、產生分享連結，並有自己的多使用者與權限管理。原版 filebrowser/filebrowser 已於 2026 年封存、不再修復安全問題，因此託管的是仍在維護的 Quantum 分支。

程式不內建在 Gately 中。頁面下方的「線上安裝」卡片從 GitHub 下載 FileBrowser Quantum 到設定目錄的 `bin/filebrowser`，支援更新、安裝指定版本、單獨設定下載代理、回滾與解除安裝，更新或回滾後已啟用的實例自動重新啟動，詳見 [線上安裝、更新與回滾](/zh-TW/docs/modules/tunnels#install)。頁首的「恢復預設設定」會刪除全部實例及其資料，見 [恢復預設設定](/zh-TW/docs/modules/tunnels#reset)。也可以自行放置程式並填寫路徑。程式依以下順序尋找：填寫的路徑、設定目錄下的 `bin/`、`PATH`；找到的程式不是 Quantum（例如 `PATH` 中的原版）時頁面會提示。

每個實例是一個獨立的 File Browser 行程：

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `listenIp` | 空 | 監聽位址，留空監聽全部 IPv4 位址；只透過 Web 服務反向代理存取時可填 `127.0.0.1` |
| `port` | 8080 | 監聽連接埠 |
| `baseUrl` | `/` | 存取路徑，在 Web 服務中按路徑反向代理（例如 `/files`）時填寫相同的路徑 |
| `accessUrls` | 空 | 存取位址，可填多個，例如經 Web 服務反向代理的 `https://files.example.com/`，顯示在實例卡片上；留空時依監聽位址與連接埠推測。第一個位址的協定、主機與連接埠寫入 File Browser 的 `http.externalUrl`，分享連結使用該位址 |
| `sources` | 無 | 共享目錄，每項包含 `path`（絕對路徑）、`name`（顯示名稱，留空取目錄名）與 `readOnly`；新使用者預設可以存取全部目錄；不能與 Gately 的設定目錄重疊（是它、在其中或包含它），File Browser 直接讀取目錄，無法隱藏其中的設定目錄 |
| `authMethod` | `password` | 登入方式：`password` 帳號密碼，`proxy` 信任反向代理傳入的使用者名稱標頭，`noauth` 免登入 |
| `proxyHeader` | `Remote-User` | `proxy` 方式讀取使用者名稱的標頭，不存在的使用者自動建立 |
| `adminUser` | `admin` | 管理員使用者名稱 |
| `adminPassword` | 無 | 管理員密碼，至少 8 位，`password` 方式必填 |
| `trustProxyHeaders` | 關閉 | 信任 `X-Forwarded-*` 與 `X-Real-IP`，位於反向代理之後時開啟 |
| `disableWebDav` | 關閉 | 關閉 File Browser 內建的 WebDAV 介面 |
| `locale` | 空 | 新使用者的預設介面語言，如 `zh-tw`，留空為英文 |
| `tokenHours` | 2 | 登入有效期（小時） |

- 管理員密碼在每次啟動時同步到 File Browser，以 Gately 中的設定為準；其他使用者、分享連結與個人設定在 File Browser 中管理，儲存在實例自己的資料庫裡。
- 設定檔、資料庫與快取儲存在設定目錄的 `filebrowser/<實例 key>/` 下，設定檔權限 0600；管理員密碼透過環境變數傳給行程，不寫入檔案。刪除實例會一併刪除這個目錄，共享目錄中的檔案保持原樣。
- 共享目錄不存在時實例不會啟動，卡片上顯示原因。
- 對外存取建議在 [Web 服務](/zh-TW/docs/modules/web) 中新增反向代理站點指向 `http://127.0.0.1:連接埠`，用 HTTPS 與存取控制保護，並開啟「信任代理標頭」。`proxy` 方式要搭配 Web 服務的轉發驗證把使用者名稱放進標頭，File Browser 的連接埠不能對外開放，否則可以偽造標頭登入。
- 檔案以 Gately 行程的身分讀寫。
- **附加設定**：編輯視窗中的「附加設定」按 FileBrowser Quantum `config.yaml` 的 YAML 格式填寫表單沒有的參數，儲存時逐層合併進產生的設定，同名參數以附加設定為準，例如修改站台名稱、開放註冊或開啟 OIDC 登入：

  ```yaml
  frontend:
    name: 家裡的檔案
  auth:
    methods:
      password:
        signup: true
  ```

  上表欄位對應的參數、資料庫、快取目錄、日誌，以及共享目錄 `server.sources`（Gately 會檢查共享目錄不與設定目錄重疊）不能寫在這裡，儲存時會列出衝突的參數名。可用參數見 [FileBrowser Quantum 設定文件](https://filebrowserquantum.com/en/docs/configuration/)。附加設定可能含有金鑰（如 OIDC 的 `clientSecret`），唯讀帳號與唯讀權杖看不到其內容。

## 儲存掛載

在「檔案服務」分組的「儲存掛載」中新增掛載點，在頁面內線上管理檔案。

| 欄位 | 說明 |
| --- | --- |
| `name`、`remark`、`enable` | 名稱、備註與啟用開關 |
| `type` | `local`（本機目錄）、`webdav`（遠端 WebDAV）或 `smb`（SMB 共用） |
| `path` | 本機目錄，需為已存在的絕對路徑（`local` 使用）；不能是 Gately 的設定目錄或其中的目錄；包含設定目錄的目錄（例如整個資料磁碟）可以使用，設定目錄會被自動隱藏 |
| `url`、`username`、`password` | 遠端位址與帳號，密碼在介面中遮蔽（`webdav`、`smb` 使用）。WebDAV 位址以 `http://` 或 `https://` 開頭；SMB 位址形如 `smb://主機[:連接埠]/共用名稱[/子目錄]`，支援 SMB2/3，使用者名稱留空時以來賓身分存取 |
| `skipVerify` | 略過 HTTPS 憑證驗證（`webdav` 使用） |
| `domain` | SMB 認證所用的網域或工作群組，通常留空（`smb` 使用） |
| `readOnly` | 唯讀掛載，檔案管理拒絕一切寫入操作 |

線上檔案管理支援瀏覽目錄、下載檔案、串流上傳（不把整個檔案載入記憶體）、新增目錄、重新命名和刪除。掛載點可作為備份工作的目標位置，備份檔案寫入掛載點中指定的目錄，並依保留策略清理舊檔案。

刪除或停用掛載點前，確認框列出受影響的物件：使用它的備份目的地與憑證「寫入儲存掛載點」部署；本機目錄類型還列出目錄與它重疊的 WebDAV、FTP、SMB 使用者與共用、File Browser 共用目錄、靜態站台根目錄與憑證本機目錄部署（標明是依目錄比對），並說明影響。唯讀帳號可以透過介面 `GET /api/system/refs/storage/<掛載點 key>` 檢視。

## rclone 掛載 {#rclone}

在「檔案服務」分組的「rclone 掛載」中設定。Gately 託管 [rclone](https://rclone.org)，把遠端 WebDAV 網路硬碟掛載成本機的磁碟（Windows 為磁碟機代號）或目錄。掛載之後，本機程式、Gately 的 WebDAV、FTP、SMB、File Browser 以及[儲存掛載](#儲存掛載)都可以像使用本機目錄一樣使用網路硬碟，例如把 OpenList、Nextcloud 或其他 WebDAV 服務掛到 `/mnt/cloud`，再用 SMB 分享給區域網路。

程式不內建在 Gately 中。頁面下方的「線上安裝」卡片從 GitHub 下載 rclone 官方發佈包到設定目錄的 `bin/rclone`，驗證 SHA-256，支援更新、安裝指定版本、單獨設定下載代理、回滾與解除安裝，更新或回滾後已啟用的掛載點自動重新掛載，詳見 [線上安裝、更新與回滾](/zh-TW/docs/modules/tunnels#install)。頁首的「恢復預設設定」會卸載並刪除全部掛載點及其快取，見 [恢復預設設定](/zh-TW/docs/modules/tunnels#reset)。也可以自行放置程式並填寫路徑。程式依以下順序尋找：填寫的路徑、設定目錄下的 `bin/`、`PATH`。官方提供 Linux（amd64、arm64、armv5～v7、mips、mipsle）、Windows（amd64）、macOS（Intel、Apple 晶片）與 FreeBSD（amd64）的發佈包；riscv64 沒有官方包，需要自行安裝 rclone 後填寫路徑。

**系統相依套件**：頁面頂部會檢查目前系統缺少什麼並給出安裝提示。

| 系統 | 掛載方式 | 需要安裝 |
| --- | --- | --- |
| Linux（含飛牛、群暉等 NAS） | FUSE | `/dev/fuse` 裝置與 `fusermount3`（或 `fusermount`）。Debian、Ubuntu：`apt install fuse3`；通常已內建 |
| OpenWrt | FUSE | `kmod-fuse` 與 `fuse3-utils`：`opkg install kmod-fuse fuse3-utils`（OpenWrt 25.12 起用 `apk add kmod-fuse fuse3-utils`） |
| Docker | FUSE | Gately 官方映像檔已含 `fusermount3`；容器需要 `--device /dev/fuse --cap-add SYS_ADMIN --security-opt apparmor:unconfined`，掛載點目錄用 `:rshared` 掛入容器，主機與其他容器才能看到掛載內容（見下方範例）；該目錄在容器裡本身就是掛載點，需在進階參數中開啟「允許非空目錄」 |
| macOS | NFS（預設）或 FUSE | 預設使用 rclone 的 NFS 方式（`nfsmount`），不需要安裝任何驅動；安裝了 macFUSE 或 FUSE-T 時自動改用 FUSE。「掛載方式」也可以手動指定 |
| Windows | WinFsp | 安裝 [WinFsp](https://winfsp.dev)；掛載點可以填磁碟機代號（如 `X:`，填 `*` 自動分配）或一個不存在的目錄；磁碟機代號只在啟動 Gately 的登入工作階段中可見，以 Windows 服務執行時檔案總管看不到，此時請使用不存在的目錄作為掛載點 |
| FreeBSD | FUSE | 載入 `fuse` 核心模組（`kldload fuse`）並安裝 `fusermount` |

Docker Compose 範例（把網路硬碟掛載到主機的 `/mnt/cloud`）：

```yaml
services:
  gately:
    image: ghcr.io/wangwanjie/gately:latest
    network_mode: host
    stop_grace_period: 40s
    devices:
      - /dev/fuse:/dev/fuse
    cap_add:
      - SYS_ADMIN
    security_opt:
      - apparmor:unconfined
    volumes:
      - ./gately-data:/etc/gately
      - /mnt/cloud:/mnt/cloud:rshared
```

每個掛載點是一個獨立的 rclone 行程：

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `name`、`remark`、`group`、`enable` | 無 | 名稱、備註、分組與啟用開關；啟用時掛載，停用或刪除時卸載；只改名稱、備註、分組不會重新掛載 |
| `url` | 無 | WebDAV 位址，以 `http://` 或 `https://` 開頭，不能帶帳號、查詢參數或錨點 |
| `username`、`password` | 空 | 帳號與密碼，留空為匿名存取；密碼在介面中遮罩，用「顯示」查看明文 |
| `vendor` | 空 | WebDAV 服務類型：`nextcloud`、`owncloud`、`sharepoint`、`sharepoint-ntlm`、`fastmail`、`rclone`，留空為通用 WebDAV |
| `skipVerify` | 關閉 | 略過 HTTPS 憑證驗證，自簽憑證時使用 |
| `rootPath` | 空 | 只掛載遠端的某個子目錄，留空掛載根目錄 |
| `mountPoint` | 無 | 掛載點。Linux、macOS 為絕對路徑，不存在時自動建立，已存在的目錄必須為空（開啟「允許非空目錄」後例外）；Windows 為磁碟機代號或不存在的目錄；不能是根目錄，也不能與 Gately 的設定目錄重疊；已啟用的掛載點之間不能相同或互相巢狀；不能位於 `/etc`、`/usr`、`/boot`、`/proc`、`/var/spool` 等系統目錄或任何 `.ssh` 目錄中，也不能與快取根目錄重疊；檔案系統名稱（`df`、`mount` 顯示的名稱）依掛載點名稱產生，不含 FUSE 選項不允許的字元 |
| `mountMode` | `auto` | `auto` 依系統自動選擇，`fuse` 使用 FUSE / WinFsp，`nfs` 使用 NFS（Windows 不支援） |
| `readOnly` | 關閉 | 唯讀掛載 |
| `preset` | `standard` | 參數預設，見下表 |
| `options` | 空 | 進階參數，留空的項目沿用預設：`vfsCacheMode`（`off`、`minimal`、`writes`、`full`）、`vfsCacheMaxSize`、`vfsCacheMaxAge`、`dirCacheTime`、`readAhead`、`bufferSize`、`readChunkSize`、`attrTimeout`、`uid`、`gid`、`umask`、`allowOther`、`allowNonEmpty`、`noModTime`、`volName`（Windows、macOS）、`networkMode`（Windows） |
| `extraArgs` | 空 | 原樣附加到 rclone 命令列，支援引號與反斜線跳脫；`--rc`、`--config`、`--daemon`、`--password-command`、`--cache-dir` 等由 Gately 管理或有安全風險的選項會被拒絕；`--addr`、`--metrics-addr`、`--cpuprofile`、`--temp-dir`、`--ca-cert`、`--dump` 等會開放網路服務、讀寫任意檔案或把認證資訊寫進日誌的選項同樣會被拒絕 |

| 預設 | 適用情境 | 參數 |
| --- | --- | --- |
| `standard` | 日常文件與大多數 WebDAV 服務 | `vfsCacheMode=writes`、`dirCacheTime=5m` |
| `media` | 播放影片與音樂 | `vfsCacheMode=full`、`vfsCacheMaxSize=10G`、`vfsCacheMaxAge=12h`、`dirCacheTime=30m`、`readAhead=128M`、`bufferSize=32M` |
| `lowmem` | 路由器等記憶體與快閃都很小的裝置 | `vfsCacheMode=minimal`、`dirCacheTime=5m`、`bufferSize=4M`、`readChunkSize=8M` |
| `custom` | 完全自己填寫 | 不使用預設值，沒填的項目用 rclone 預設值 |

- 帳號、密碼與憑證開關透過環境變數傳給 rclone，命令列裡看不到；密碼以 rclone 的隱藏格式傳遞，rclone 使用的設定檔是空檔案，不會讀取機器上已有的 `rclone.conf`。
- rclone 異常結束時 Gately 自動重新啟動它，重新啟動前先清理殘留的失聯掛載（Linux 上 `Transport endpoint is not connected`）；Gately 結束、掛載點停用與刪除時會卸載。Gately 只會卸載 rclone 自己的掛載，其他檔案系統不會被動到。卡片狀態顯示「已掛載」「失聯」或錯誤原因。
- 快取預設儲存在設定目錄的 `rclone/<掛載點 key>/cache` 下。`media` 預設與 `full` 快取模式會佔用較多空間，路由器等快閃很小的裝置請在頁面的「快取根目錄」填寫外接磁碟上的絕對路徑；設定頁面「儲存佔用」中的 rclone 分類統計這部分空間。刪除掛載點會一併刪除它的快取。快取根目錄不能位於系統目錄、Gately 的設定目錄或任一掛載點之中。
- 寫入網路硬碟的檔案在 `writes` 與 `full` 快取模式下先寫入本機快取，預設約 5 秒後上傳。停用、重新啟動或結束時 rclone 先卸載，再把快取中待上傳的內容傳完，Gately 最多等待 30 秒，逾時強制結束，所以不要在大檔案上傳中途停用掛載點。需要寫入立即落盤時使用 `off` 快取模式。Windows 上停用或結束時 rclone 會被直接終止，不會等待上傳；Docker 預設在停止容器 10 秒後強制結束程序，使用寫入快取時請在 Compose 中設定 `stop_grace_period: 40s`（`docker stop -t 40`），否則快取中尚未上傳的內容要等下次掛載時才繼續上傳。
- 在 Lucky 中開啟了「掛載到系統」的 WebDAV 儲存，匯入 `lucky_storagemanagement.lkcf` 時會同時建立對應的 rclone 掛載點（預設停用，確認相依套件後再啟用；匯入時選擇保留啟用狀態則依 Lucky 中的狀態啟用），見 [從 Lucky 遷移](/zh-TW/docs/guide/migration)。
- 刪除或停用掛載點前，確認框列出目錄與掛載點重疊的物件：WebDAV、FTP、SMB 使用者與共用、File Browser 共用目錄、靜態站台根目錄、憑證本機目錄部署與本機目錄類型的儲存掛載，並說明影響；介面為 `GET /api/system/refs/rclone/<掛載點 key>`。
- 具寫入權限的 API 權杖可以把網路硬碟掛載到伺服器上的任意目錄並執行 rclone 命令列參數，等同於檔案與命令的寫入權限，只應授予完全信任的腳本。

## 網路喚醒

在「網路喚醒」中管理裝置，向裝置發送魔術封包（6 位元組 `0xFF` 後接 16 次 MAC）。

| 欄位 | 預設值 | 說明 |
| --- | --- | --- |
| `name` | 無 | 裝置名稱，必填 |
| `macs` | 無 | MAC 位址，每行一個，至少一個，可為同一裝置填多個 |
| `broadcastIps` | 空 | IPv4 廣播位址，留空時向 `255.255.255.255` 及各啟用網卡的廣播位址發送 |
| `port` | 9 | 目標 UDP 連接埠 |
| `repeat` | 3 | 每個 MAC 重複發送次數，上限 20 |
| `checkAddr` | 空 | 上線偵測位址，格式 `主機:連接埠`，如 `192.168.1.10:3389`，留空不偵測 |
| `shutdownMode` | 空 | 遠端關機方式：`agent`（裝置上的用戶端）、`ssh`（SSH 命令）、`http`（HTTP 請求），留空不支援關機 |
| `shutdownConn` | 空 | `ssh` 方式使用的 [Web 終端](/zh-TW/docs/modules/terminal) SSH 連線 |
| `shutdownCommand` | 無 | `ssh` 方式的關機命令，單行，如 `shutdown -h now`、`shutdown /s /t 0` |
| `agentToken` | 自動產生 | `agent` 方式的用戶端憑據，介面中遮蔽顯示 |
| `shutdownHttp` | 空 | `http` 方式的請求：`method`、`url`、`headers`、`body`、`insecure` |
| `bemfaTopic` | 空 | 巴法雲主題，留空不接入語音控制，不能與其他裝置重複 |
| `remark` | 空 | 備註 |

在裝置清單上點擊喚醒即發送魔術封包，並依 `checkAddr` 顯示裝置是否在線。

### 遠端關機

在裝置的「遠端關機」中選擇一種方式後，裝置卡片上出現關機按鈕，介面為 `POST /api/wol/devices/{key}/shutdown`，請求本文可省略，或用 `{"action": "reboot"}`、`{"action": "sleep"}` 重新開機、睡眠（只有用戶端方式支援）。同一裝置同時只執行一次，最長 30 秒；關機、睡眠成功後把巴法雲開關狀態寫為關。

| 方式 | 適用情境 | 支援的操作 |
| --- | --- | --- |
| 用戶端 | Windows、Linux、macOS、OpenWrt，裝置不必開放連接埠或開啟 SSH | 關機、重新開機、睡眠 |
| SSH 命令 | 已開啟 SSH 服務、已在 Web 終端中儲存的主機 | 關機 |
| HTTP 請求 | Home Assistant、智慧插座、裝置上已有的關機工具等提供 HTTP 介面的服務 | 關機 |

#### 用戶端 {#agent}

被控裝置上執行一個用戶端指令碼，由它主動連線 Gately、長輪詢取指令，收到後在本機執行關機、重新開機或睡眠。用戶端只認這三種固定操作，Gately 無法讓它執行其他命令；裝置不必開放任何連接埠，Gately 也不儲存裝置的登入憑據。

1. 把裝置的關機方式設為「用戶端」並儲存，Gately 為裝置產生憑據並開啟安裝說明（之後可在裝置卡片的「用戶端」中再次開啟）；
2. 確認「Gately 位址」是裝置能存取到的管理後台位址（預設為瀏覽器目前位址；經飛牛統一閘道存取時需改為直連位址），Gately 使用自簽憑證時開啟「不驗證憑證」；
3. 選擇裝置的系統，複製安裝命令到裝置上執行：

| 系統 | 在哪裡執行 | 安裝為 | 日誌 |
| --- | --- | --- | --- |
| Windows | 以系統管理員身分執行的 PowerShell | SYSTEM 帳戶的開機排程工作「Gately Agent」 | `C:\ProgramData\GatelyAgent\agent.log` |
| Linux | 終端機（需要 sudo，以及 curl 或 wget） | systemd 或 OpenRC 服務 `gately-agent` | `journalctl -u gately-agent` 或 `/var/log/gately-agent.log` |
| macOS | 終端機（需要系統管理員密碼） | launchd 常駐程式 `cn.gately.agent` | `/var/log/gately-agent.log` |
| OpenWrt | SSH（root），可用 curl 或系統內建的 wget | procd 服務 `gately-agent`，升級系統時保留設定 | `logread -e gately-agent` |

安裝命令從 Gately 下載指令碼（也可在安裝說明中直接下載），先用 SHA-256 校驗（Linux、OpenWrt 用 `sha256sum`，macOS 用 `shasum -a 256`，Windows 用 `Get-FileHash`），與 Gately 給出的校驗值不一致時報 `gately-agent: checksum mismatch` 並停止，一致時安裝的就是這份已校驗的指令碼。憑據經請求本文與環境變數傳遞，不出現在網址與任何處理程序的命令列參數中：curl、wget 從 `mktemp` 新建的暫存檔讀取憑據，sudo 用 `--preserve-env` 傳遞環境變數。因此經明文 HTTP 或「不驗證憑證」下載時，被竄改的指令碼也不會執行；憑據則仍以明文傳輸，建議使用 HTTPS 位址。用戶端連上後裝置卡片顯示在線，以及用戶端回報的主機名稱、系統與來源位址；用戶端方式的裝置不需要填寫上線偵測位址。

- 憑據等同於該裝置的電源開關，設定檔只有 root（Windows 為 SYSTEM 與系統管理員）可讀；同一憑據只能用於一台裝置，另一台機器用同一憑據連線時會被拒絕，並在日誌中提示；
- 指令只在發出後 10 秒內有效：用戶端先確認、Gately 回覆後才執行，用戶端離線時直接報錯，不會排隊到下次上線再執行；
- 「重新產生」憑據或把關機方式改為其他方式後，舊用戶端立即中斷，需要用新命令重新安裝；
- 用戶端每 25 秒輪詢一次，連線中斷後按 5 秒起、最長 60 秒的間隔重試；
- 安裝位置：Linux 為 `/usr/local/bin/gately-agent`，macOS 為 `/Library/Gately/gately-agent`（`/usr/local/bin` 常被 Homebrew 交給一般使用者），OpenWrt 為 `/usr/bin/gately-agent`，安裝目錄必須屬於 root 且其他使用者不可寫入，否則拒絕安裝；Windows 為 `C:\ProgramData\GatelyAgent`，目錄權限整體替換為只有 SYSTEM 與系統管理員可存取，該目錄已存在但是連結（junction 或符號連結）或擁有者不是 SYSTEM、系統管理員時拒絕安裝，並提示確認後刪除該目錄；
- 解除安裝：在安裝說明中複製解除安裝命令，Windows 為 `powershell -ExecutionPolicy Bypass -File "$env:ProgramData\GatelyAgent\gately-agent.ps1" uninstall`，Linux 為 `sudo sh /usr/local/bin/gately-agent uninstall`，macOS 為 `sudo sh /Library/Gately/gately-agent uninstall`，OpenWrt 為 `sh /usr/bin/gately-agent uninstall`；
- 睡眠：Windows 暫停到記憶體（關閉了睡眠的機器會失敗並在日誌中提示），Linux 為 `systemctl suspend`，macOS 為 `pmset sleepnow`；要用網路喚醒叫醒睡眠中的裝置，需在網卡或系統中允許網路喚醒。

用戶端介面掛在 `/api/wol/public/agent/` 下，不需要登入，只認裝置憑據；設定了安全入口時帶有效憑據的請求同樣可以存取，「僅限內網存取」與封鎖清單照常生效。管理介面 `GET /api/wol/agent-scripts` 回傳各用戶端指令碼的 SHA-256，按檔名索引。

#### SSH 命令

選擇一個 Web 終端中的 SSH 連線並填寫關機命令：

- 該連線必須已在 Web 終端中連線過一次、記錄了主機金鑰，Gately 不會無人值守地信任未知主機；
- 每次關機新建一條 SSH 連線，執行完即關閉，裝置重新開機後不會用到已失效的舊連線；
- 關機常使 SSH 連線在返回結束碼之前中斷，這種情況視為已開始關機；
- 介面提供 Linux（`shutdown -h now`）、Windows（`shutdown /s /t 0`）與 macOS（`sudo -n shutdown -h now`）的常用命令。Windows 需開啟 OpenSSH 伺服器；Linux 非 root 使用者可改用 `sudo -n shutdown -h now` 並為該命令設定免密碼 sudo。

#### HTTP 請求

填寫請求位址（`http://` 或 `https://`）、方法、請求標頭與請求本文，回應狀態碼為 2xx 視為成功，回應內容顯示在結果中。方法選「自動」時有請求本文用 `POST`，否則用 `GET`；請求本文以 `{` 或 `[` 開頭且沒有指定 `Content-Type` 時按 JSON 發送。憑據（如 `Authorization: Bearer …`）放在請求標頭中，唯讀帳號看到的值被遮蔽；日誌中的位址不含查詢參數。目標使用自簽憑證時可開啟「不驗證憑證」。

API 權杖新增、修改、複製裝置或觸發關機時，除 `wol:write` 外還需要 `webterminal:write`（SSH 方式能設定或執行經 SSH 連線執行的命令）；列出可選的 SSH 連線需要 `wol:read` 與 `webterminal:read`；檢視用戶端憑據（`GET /api/wol/devices/{key}/secrets`）與重新產生憑據（`POST /api/wol/devices/{key}/agent-token`）需要 `wol:write`。

### 巴法雲語音控制 {#bemfa}

接入[巴法雲](https://cloud.bemfa.com)後，可以用小愛同學、小度、Google Assistant 等語音助理開關裝置：

1. 在巴法雲控制台的 MQTT 裝置雲中新增主題，名稱以 `001`（插座）或 `006`（開關）結尾，例如 `pc001`；
2. 在裝置中填寫同名的巴法雲主題，在「網路喚醒 → 巴法雲」中填寫控制台中的使用者私鑰並啟用；
3. 在米家（小愛同學）、小度等 App 中綁定巴法雲帳號並同步裝置。

之後說「打開」會喚醒裝置，說「關閉」會遠端關機（裝置需設定遠端關機），執行成功後把開關狀態寫回巴法雲。Gately 以 MQTT 3.1.1 經 TLS 連線 `bemfa.com:9503` 並驗證憑證，私鑰作為用戶端 ID，只在這條加密連線中使用，介面中遮蔽顯示。連線中斷後按 5 秒起、最長 5 分鐘的間隔重連；伺服器在訂閱時補發的上一次狀態（保留訊息及訂閱後 3 秒內收到的訊息）不會執行，10 秒內重複的同一指令只執行一次；從介面或 API 喚醒、關機成功後同樣寫回開關狀態。同一私鑰同時只能有一個用戶端在線，其他程式或另一台 Gately 用同一私鑰連線時雙方會互相擠下線。

## 排程工作

依 cron 運算式定時執行命令或發起 HTTP 請求。

- `spec` 支援標準 5 段運算式、可選的秒欄位（6 段，如 `*/30 * * * * *`）以及 `@every 10m`、`@daily` 等描述符；
- `type` 為 `command` 時，透過 `sh -c`（Windows 為臨時 `.bat`）執行 `command`，環境變數中注入 `taskName` 及帶 `GATELY_` 前綴的同名大寫變數；
- `type` 為 `http` 時依 `http` 設定發起請求，欄位包括 `url`、`method`（GET、POST、PUT、PATCH、DELETE）、`headers`（每項 `Key: Value`）、`body`、`successContent`（回應本文需包含其中任意一項才算成功，為空時只檢查 2xx）、`timeout`、`insecureSkipVerify` 與 `proxy`（留空不指定代理，`update` 使用全域更新代理，或 `http://`、`https://`、`socks5://` 代理位址）；
- 工作可啟用或停用，頁面顯示下次執行時間，可手動立即執行；
- 同一工作上一次尚未結束時，本次觸發會被略過；
- 每個工作保留最近 20 次執行記錄，包含開始時間、耗時、成功與否、是否手動觸發，以及輸出（最多保留 4000 字元摘要）；
- 任務可設定失敗重試：`retries`（0 到 5 次）與 `retryInterval`（秒，1 到 3600，開啟重試未填時為 10）。重試期間任務保持執行中，期間到點的觸發同樣被跳過，歷史記錄裡每次執行只佔一條並標註嘗試次數；
- 定時執行在用盡重試後仍失敗時發布 `cron.failed` 事件，在通知中心新增規則訂閱它（或 `cron.*`）即可由選定渠道收到；手動執行的失敗不通知；任務編輯框裡的「失敗通知」開關預設開啟，關閉後只有該任務的失敗不再通知（對應任務欄位 `muteFail`），其他任務不受影響。
- 編輯框中的「日誌輸出」（任務欄位 `logOutput`）決定該任務的執行是否寫入執行日誌：`all`（全部，預設）；`failure`（僅失敗：記錄每次失敗的嘗試、最終失敗，以及重試後成功的結果，一次就成功的執行不寫）；`none`（不輸出）。它只影響執行日誌，執行紀錄、失敗通知與上次執行狀態照舊，任務排程失敗始終記錄。全域日誌級別仍然有效。沒有寫入執行日誌的執行在執行紀錄裡不顯示「本次執行記錄」按鈕，紀錄頂部有一行說明（對應紀錄欄位 `logged` 為 `false`）；每分鐘執行的任務適合選「僅失敗」；
- 編輯框中的「測試執行」/「傳送測試」用目前填寫的內容（不必先儲存）執行一次，命令顯示結束碼與輸出，HTTP 請求顯示變數取值、實際請求與回應；測試不計入執行歷史、不重試、不發失敗通知。對應介面 `POST /api/cron/test`（僅登入工作階段可用，API 權杖回傳 403）；
- 建立表單提供運算式解析驗證。

## 概覽與執行日誌

- 「概覽」頁最上方的「需要處理的事」彙整各模組的警告與錯誤（錯誤在前，點擊進入對應模組，預設顯示 5 筆，可展開），沒有問題時只顯示一行「一切正常」；不打算處理的項目可以點「忽略」，內容變化或恢復後再次出現時會重新提示，點「恢復顯示」取消全部忽略，忽略紀錄保存在目前的瀏覽器；旁邊的「最近事件」卡片顯示過去 24 小時內最近 5 筆警告與錯誤，來自[故障時間線](/zh-TW/docs/guide/timeline)，隨狀態每分鐘重新整理；
- 「概覽」頁顯示主機資訊：CPU 型號、使用率與負載，記憶體，磁碟，網卡位址與即時速率，公網 IPv4 與 IPv6（點擊複製；預設取 DDNS 任務取得的位址，沒有 DDNS 任務時點「取得公網 IP」按需查詢一次，網路自我檢查查到的位址也會顯示在這裡），各模組的服務狀態，以及 Gately 程序的版本、提交、建置時間、啟動時間、PID、CPU、常駐記憶體、Go 堆積與 goroutine 數；
- Gately 託管外部程式（frp、Tailscale、NetBird、Cloudflare 隧道、File Browser）時，「概覽」頁另有「託管程序」卡片，逐一列出這些程序所屬的模組與實例、程式名、PID、執行時長、重新啟動次數、CPU 與常駐記憶體，卡片標題顯示合計，點擊一列進入對應模組；只統計程序本身，不含它再啟動的子程序，也不顯示路徑與啟動參數；
- 「日誌」頁的「執行日誌」分頁彙整系統與各模組的執行日誌，包括 Docker、FTP、排程工作等模組的執行記錄，可跨模組合併檢視，見[執行日誌](/zh-TW/docs/guide/configuration#log-filter)。

## 主題

介面提供 15 個色系，分為 Gately 原創（翠綠、海洋、清新、櫻花、暮光、午夜、龐克）與經典配色（GitHub, Nord, Dracula, Catppuccin, Tokyo Night, Gruvbox, Rosé Pine, Solarized），每個色系都有亮色與暗色兩種版本。模式可選亮色、暗色或跟隨系統，跟隨系統時使用目前色系對應的亮色或暗色版本。主色可在任一色系上改為 10 種預設顏色之一，或用系統取色器自選，Logo 與登入頁漸層隨之變化，重新選擇色系會清除自訂主色；圓角可選直角、跟隨色系或圓潤。主題偏好（色系、亮暗、主色、圓角）儲存在伺服器端，同一管理位址在電腦與手機上保持一致；伺服器端尚未儲存時，以目前裝置的選擇作為初始值；唯讀帳號沿用已儲存的主題。
