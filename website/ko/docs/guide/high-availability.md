# 이중화 구성(액티브/스탠바이)

Gately에는 클러스터 기능이 내장되어 있지 않습니다. 단일 장애점을 피하려면 Gately 두 대와 [keepalived](https://www.keepalived.org/)로 액티브/스탠바이를 구성할 수 있습니다. keepalived가 두 장비 사이에서 가상 IP(VIP)를 이동시키고, 공유기의 포트 매핑이나 DNS가 이 VIP를 가리킵니다. 주 노드에 장애가 생기면 VIP가 몇 초 안에 백업 노드로 넘어갑니다. keepalived 대신 기존 로드 밸런서(HAProxy, 클라우드 로드 밸런서 등)를 사용해도 됩니다.

구성은 세 부분으로 이루어집니다.

1. **헬스 체크**: `/api/health`가 keepalived나 로드 밸런서에 이 장비가 계속 서비스할 수 있는지 알려 줍니다.
2. **설정 동기화**: 주 노드가 사이트, 포트 포워딩 등 공유 설정을 주기적으로 백업 노드에 복사하고, 백업 노드는 재시작할 때 [선언적 설정](/ko/docs/guide/configuration#apply)으로 적용합니다.
3. **인증서**: 백업 노드는 주 노드에서 [인증서를 가져오며](/ko/docs/modules/ssl#url), 발급과 갱신은 주 노드에서만 이루어집니다.

## 헬스 체크 {#health}

`GET /api/health`는 로그인이 필요 없습니다. 이 장비가 정상이면 200과 `{"status":"ok"}`를, 그렇지 않으면 503과 `{"status":"unavailable"}`를 반환하며 응답에 다른 정보는 없습니다.

- 기본으로 웹 서비스, 포트 포워딩, 프로토콜 분기를 검사하고(켜지 않은 모듈은 건너뜀), 어느 모듈이든 리스너 시작에 실패하면(포트 사용 중, 인증서 무효 등) 사용 불가로 판단합니다. 개요 페이지의 빨간색 상태와 같습니다.
- `?modules=webservice,portforward`는 나열한 모듈만 검사하며, 나열한 모듈이 꺼져 있거나 존재하지 않으면 사용 불가입니다. `?modules=`처럼 비워 두면 프로세스와 관리 UI가 응답하는지만 확인합니다. 로그인하지 않은 요청은 `webservice`, `portforward`, `protoroute`만 나열할 수 있고 그 밖의 모듈은 400을 반환합니다. 유효한 API 토큰이나 로그인 세션이 있으면 모든 모듈을 나열할 수 있습니다(예: `?modules=webservice,frp`).
- 이 API는 관리 포트를 사용하므로 차단, 내부망 전용 접근, 관리 포트 숨김이 그대로 적용됩니다. [보안 진입 경로](/ko/docs/guide/hardening)를 설정한 경우 요청에 유효한 [API 토큰](/ko/docs/reference/api)(`Authorization: Bearer gtl_xxxx`)이 필요하며, 「모니터링 지표 (Prometheus)」 읽기 권한만 선택한 토큰을 따로 만들어 쓰는 것을 권장합니다.

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Docker Compose에서는 컨테이너 헬스 체크로 사용할 수 있습니다(이미지에 curl이 포함되어 있습니다).

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

Docker는 컨테이너를 unhealthy로 표시할 뿐 자동으로 재시작하지 않습니다. 자동 재시작이 필요하면 autoheal 같은 도구와 함께 사용하세요.

## 배포 절차

아래는 LAN의 두 호스트를 예로 듭니다. 주 노드 `192.168.1.11`, 백업 노드 `192.168.1.12`, VIP `192.168.1.10`, 네트워크 인터페이스 `eth0`, 관리 포트는 기본값 16680입니다.

### 1. 두 장비에 각각 Gately 설치

두 장비에 각각 설치하고 첫 로그인을 마칩니다. 관리자 계정, API 토큰, 전역 설정은 장비마다 독립적입니다. Docker 배포에는 `network_mode: host`를 권장하며, 최소한 80, 443 같은 데이터 플레인 포트를 호스트의 모든 주소에 매핑하세요.

웹 서비스의 수신 주소는 비워 두고(모든 주소) VIP나 특정 장비의 IP를 입력하지 마세요. 백업 노드는 VIP가 없을 때도 리스닝에 성공해야 하며, 그렇지 않으면 헬스 체크가 계속 사용 불가가 됩니다. 사이트 백엔드에는 두 장비 모두 접근할 수 있는 주소를 입력하세요. `127.0.0.1`은 백엔드 서비스가 두 장비에 모두 있을 때만 사용할 수 있습니다.

### 2. 설정 동기화

공유 설정은 주 노드에서만 수정합니다. 아래 스크립트는 주 노드에서 실행되며 파일 내용을 비교해 변경이 있으면 백업 노드의 선언적 설정 디렉터리로 복사하고 백업 노드의 Gately를 재시작합니다. 주 노드가 SSH 키로 백업 노드에 로그인할 수 있어야 하고 양쪽에 rsync가 설치되어 있어야 합니다.

```bash
#!/bin/sh
# 주 노드에서 실행: 공유 설정을 백업 노드로 동기화하고, 내용이 바뀌면 백업 노드의 Gately를 재시작합니다
set -eu
SRC_DIR=/etc/gately                     # 주 노드 설정 디렉터리
PEER=root@192.168.1.12                  # 백업 노드 SSH 주소
APPLY_DIR=/etc/gately-shared            # 백업 노드의 선언적 설정 디렉터리
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Docker 배포라면 docker restart gately로 바꿉니다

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
# -c는 내용으로 비교하고, -i는 변경된 파일이 있을 때만 출력합니다
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

백업 노드에서 먼저 디렉터리를 만드세요: `install -d -m 700 /etc/gately-shared`. 스크립트는 cron이나 systemd timer로 1분마다 실행하면 됩니다. 백업 노드는 `-apply /etc/gately-shared`로 시작하고(Docker는 환경 변수 `GATELY_APPLY_DIR`를 설정하고 해당 디렉터리를 마운트), 시작할 때마다 디렉터리의 파일을 설정 디렉터리에 덮어쓰며 이전 내용은 설정 기록에 보관됩니다. `APPLY_DIR`에는 설정 디렉터리와 마찬가지로 키가 들어 있으므로 권한을 0700으로 유지하세요.

동기화하는 파일:

| 파일 | 내용 |
| --- | --- |
| `webservice.json` | 웹 서비스의 리스너, 사이트, 접근 제어, 사이트 사용자, 내비게이션 패널. 웹 인증의 서명 키도 여기에 있으므로 주 노드 사이트에서 로그인한 방문자의 로그인 상태가 백업 노드로 전환된 뒤에도 유효합니다 |
| `portforward.json` | 포트 포워딩 규칙 |
| `protoroute.json` | 프로토콜 분기 규칙 |
| `waf.json` | WAF 인스턴스와 규칙 |

필요에 따라 동기화할 파일: `guard.json`(침입 방지 규칙), `knock.json`(포트 노킹), `fileusers.json`과 파일 서비스 설정 등. 아래 파일은 장비마다 독립적으로 유지하고 동기화하지 마세요.

- `account.json`, `tokens.json`, `gately.json`: 관리자 계정, 토큰, 전역 설정(관리 포트 포함). `-apply`도 앞의 두 파일은 덮어쓰지 않습니다.
- `ssl.json`: 인증서는 주 노드가 발급하며 백업 노드는 다음 단계의 방식으로 받아 옵니다.
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json`: 예약 작업과 외부 동작이므로 두 대가 동시에 실행하면 중복됩니다. 주 노드에서만 설정하세요.
- Tailscale, NetBird, EasyTier, frp, cloudflared 등 네트워크 구성: 노드 ID가 들어 있어 복사하면 두 장비가 서로 충돌합니다.
- 실행 데이터: 로그, 방문자 감사, 차단 목록, 트래픽 통계, `fwopen-*.json` 등.

백업 노드에서 동기화 대상 파일을 수정하면 다음 동기화 때 덮어쓰이므로, 주 노드에서 수정한 뒤 동기화를 기다리세요.

### 3. 인증서

주 노드는 평소처럼 인증서를 발급하고 갱신하며, DNS-01 검증을 권장합니다. HTTP-01 검증은 VIP가 마침 주 노드에 있어야 합니다. 백업 노드에서는 인증서마다 소스가 「URL에서 가져오기」인 인증서를 하나씩 추가하고, 주 노드의 주소를 입력합니다.

```text
http://192.168.1.11:16680/api/ssl/certs/<인증서 키>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<인증서 키>/download?type=key
```

요청 헤더에 `Authorization: Bearer <주 노드의 API 토큰>`을 입력하세요. 다운로드에 개인 키가 포함되므로 토큰에는 인증서 모듈 쓰기 권한이 필요합니다. 백업 노드는 30분마다 내려받으며, 주 노드가 오프라인이면 기존 인증서를 계속 사용합니다. 사이트는 도메인으로 인증서를 매칭하므로 두 장비의 인증서 키가 같을 필요는 없습니다. 주 노드에서 [관리 화면 HTTPS](/ko/docs/guide/hardening)를 켠 경우 `https://` 주소를 사용합니다. 다운로드 내용에 개인 키가 포함되므로 두 머신 사이가 신뢰할 수 있는 내부망이 아니면 반드시 HTTPS를 사용하세요.

### 4. keepalived

두 장비에 keepalived를 설치하고(Debian/Ubuntu: `apt install keepalived`), 주 노드의 `/etc/keepalived/keepalived.conf`를 다음과 같이 작성합니다.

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

백업 노드는 같은 내용에서 `state`를 `BACKUP`으로, `priority`를 `100`으로 바꿉니다. 보안 진입 경로를 설정한 경우 curl 명령에 `-H 'Authorization: Bearer gtl_xxxx'`를 추가하세요. 토큰을 빠뜨리면 헬스 체크가 계속 404를 반환하여 해당 노드는 FAULT 상태에 머물고 VIP를 넘겨받지 않습니다.

헬스 체크가 연속 2회(약 4초) 실패하면 주 노드는 FAULT 상태가 되어 VIP를 해제하고 백업 노드가 넘겨받습니다. 주 노드가 복구되면 VIP가 자동으로 돌아옵니다. 마지막으로 공유기의 포트 매핑, 내부 DNS 또는 DDNS 레코드가 VIP `192.168.1.10`을 가리키게 하세요.

### 로드 밸런서 사용

HAProxy 같은 로드 밸런서가 이미 있다면 keepalived는 필요 없습니다. Gately 두 대를 백엔드로 두고 헬스 체크 API로 사용 가능 여부를 판단합니다. HTTPS를 Gately가 종단하는 예입니다.

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2`는 방문자의 실제 IP를 전달하므로, Gately 리스너에서 「PROXY 프로토콜 수신」을 켜고 로드 밸런서를 「신뢰할 PROXY 출처」에 추가해야 합니다. `backup`을 지우면 두 대가 동시에 트래픽을 받습니다. 이때 로그인 실패 횟수, 차단, WAF 카운터 같은 상태는 두 장비 사이에서 공유되지 않으므로 같은 방문자의 요청은 세션 고정(sticky session)으로 한 대에 묶는 것을 권장합니다.

## 전환 시 영향

- 이미 연결된 세션(다운로드, WebSocket, TCP 포워딩)은 끊기며, 클라이언트가 다시 연결하면 새 노드에 도달합니다.
- 사이트 웹 인증의 로그인 상태는 계속 유효합니다. 관리 UI의 로그인 상태는 장비마다 독립적이므로 각 장비의 주소로 따로 관리하세요.
- 백업 노드가 넘겨받은 동안에는 DDNS, 인증서 발급, 예약 작업, 알림처럼 주 노드에만 설정한 기능이 실행되지 않으며, 주 노드가 복구되면 평소처럼 이어집니다.
- 백업 노드에서 공유 사용자가 직접 바꾼 비밀번호와 등록한 Passkey는 백업 노드 로컬에 기록되므로, 주 노드가 복구된 뒤 첫 동기화에서 덮어쓰입니다.
- 방문자 감사, 로그, 트래픽 통계는 각 장비에 따로 기록됩니다.
