# Gately 관리 API

Gately 관리 API는 스크립트와 자동화를 통한 일괄 관리에 사용합니다.

인증: 관리 콘솔의 "API 토큰" 페이지에서 토큰을 생성하고 요청 헤더에 `Authorization: Bearer gtl_xxxx`를 포함하세요.

권한: 각 토큰은 생성 시 선택한 권한만 가지며 형식은 `<모듈>:read` 또는 `<모듈>:write`입니다. 쓰기 권한은 읽기 권한을 포함합니다. 계정, 2단계 인증, 토큰 관리, 백업, 복원, 재시작, 시스템 설정 인터페이스는 로그인 세션으로만 사용할 수 있습니다.

요청 본문은 `Content-Type: application/json`을 사용하며, 오류는 `{"error": "설명"}` 형식으로 반환됩니다.

「설정 → 기능 모듈」에서 끈 모듈은 API를 제공하지 않으며, 해당 엔드포인트는 403을 반환하고 실행 중인 인스턴스의 API 문서에도 더 이상 표시되지 않습니다. 사용자 지정 빌드(build.gately.cn)에 포함되지 않은 모듈의 엔드포인트는 404를 반환하며 해당 모듈이 이 빌드에 포함되어 있지 않다고 안내하고, 실행 중인 인스턴스의 API 문서에도 마찬가지로 표시되지 않습니다.

공식 사이트: https://gately.cn

기계가 읽을 수 있는 설명은 같은 디렉터리의 `openapi.json`(OpenAPI 3.0)을 참고하세요.

## 빠른 시작

```bash
# 시스템 상태 조회 (status:read 필요)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# 모든 DDNS 작업 나열 (ddns:read 필요)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# DDNS 작업 즉시 동기화 (ddns:write 필요, key는 이전 단계에서 반환된 목록에서 가져옴)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## 권한

| 권한 영역 | 이름 | 사용 가능 권한 |
| --- | --- | --- |
| `portforward` | 포트 포워딩 | `portforward:read`、`portforward:write` |
| `protoroute` | 프로토콜 라우팅 | `protoroute:read`、`protoroute:write` |
| `ddns` | 동적 도메인 | `ddns:read`、`ddns:write` |
| `stun` | STUN 터널링 | `stun:read`、`stun:write` |
| `tailscale` | Tailscale 네트워킹 | `tailscale:read`、`tailscale:write` |
| `netbird` | NetBird 네트워크 | `netbird:read`、`netbird:write` |
| `easytier` | EasyTier 네트워크 | `easytier:read`、`easytier:write` |
| `wireguard` | WireGuard 네트워크 | `wireguard:read`、`wireguard:write` |
| `frp` | frp 내부망 터널링 | `frp:read`、`frp:write` |
| `cloudflared` | Cloudflare 터널 | `cloudflared:read`、`cloudflared:write` |
| `ssl` | SSL 인증서 | `ssl:read`、`ssl:write` |
| `waf` | WAF 방화벽 | `waf:read`、`waf:write` |
| `webservice` | Web 서비스 | `webservice:read`、`webservice:write` |
| `guard` | 침입 방지 | `guard:read`、`guard:write` |
| `knock` | 포트 노킹 | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Web 터미널 | `webterminal:read`、`webterminal:write` |
| `cron` | 예약 작업 | `cron:read`、`cron:write` |
| `docker` | Docker 관리 | `docker:read`、`docker:write` |
| `webdav` | WebDAV 서비스 | `webdav:read`、`webdav:write` |
| `ftp` | FTP 서비스 | `ftp:read`、`ftp:write` |
| `smb` | SMB 서비스 | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | 스토리지 마운트 | `storage:read`、`storage:write` |
| `rclone` | rclone 마운트 | `rclone:read`、`rclone:write` |
| `notify` | 알림 센터 | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | 성능 모니터링 | `perf:read`、`perf:write` |
| `uptime` | 가용성 모니터링 | `uptime:read`、`uptime:write` |
| `nettools` | 네트워크 진단 | `nettools:read`、`nettools:write` |
| `backup` | 설정 백업 | `backup:read`、`backup:write` |
| `status` | 시스템 상태 | `status:read` |
| `logs` | 시스템 로그 | `logs:read` |
| `metrics` | 모니터링 지표 (Prometheus) | `metrics:read` |
| `import` | Lucky 설정 가져오기 | `import:write` |
| `fileusers` | 파일 서비스 공유 사용자 | `fileusers:read`、`fileusers:write` |
| `dnscreds` | DNS 공급자 자격 증명 | `dnscreds:read`、`dnscreds:write` |

와일드카드: `*:read`는 모든 모듈 읽기 전용, `*:write` 또는 `*`는 모든 모듈 읽기/쓰기를 의미합니다.

## 포트 포워딩

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | 모듈 실행 로그 보기 |
| GET | `/api/portforward/logs/sources` | `portforward:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/portforward/logs/export` | `portforward:read` | 모듈 로그 내보내기 |
| GET | `/api/portforward/logs/context` | `portforward:read` | 모듈 로그의 전후 보기 |
| GET | `/api/portforward/logs/stats` | `portforward:read` | 모듈 로그 이상 개요 |
| GET | `/api/portforward/logs/debug` | `portforward:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/portforward/logs/debug` | `portforward:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/portforward/logs` | `portforward:write` | 모듈 실행 로그 비우기 |
| GET | `/api/portforward/rules` | `portforward:read` | 포트 포워딩 규칙 목록 조회 |
| POST | `/api/portforward/rules` | `portforward:write` | 포트 포워딩 규칙 추가 |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | 포트 포워딩 규칙 복제 |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | 포트 포워딩 규칙 수정 |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | 포트 포워딩 규칙 삭제 |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | 포트 포워딩 규칙 사용 설정/해제 |
| PUT | `/api/portforward/rules-order` | `portforward:write` | 포트 포워딩 규칙 순서 변경 |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | 포트 포워딩 규칙 일괄 사용/사용 안 함 |
| POST | `/api/portforward/rules-delete` | `portforward:write` | 포트 포워딩 규칙 일괄 삭제 |
| PUT | `/api/portforward/rules-group` | `portforward:write` | 포트 포워딩 규칙 그룹 일괄 설정 |
| GET | `/api/portforward/settings` | `portforward:read` | 포트 포워딩 전역 설정 읽기 |
| PUT | `/api/portforward/settings` | `portforward:write` | 포트 포워딩 전역 설정 저장 |

## 프로토콜 라우팅

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | 모듈 실행 로그 보기 |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | 모듈 로그 내보내기 |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | 모듈 로그의 전후 보기 |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | 모듈 로그 이상 개요 |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | 모듈 실행 로그 비우기 |
| GET | `/api/protoroute/rules` | `protoroute:read` | 프로토콜 라우팅 규칙 목록 조회 |
| POST | `/api/protoroute/rules` | `protoroute:write` | 프로토콜 라우팅 규칙 추가 |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | 프로토콜 라우팅 규칙 복제 |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | 프로토콜 라우팅 규칙 수정 |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | 프로토콜 라우팅 규칙 삭제 |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | 프로토콜 라우팅 규칙 사용 설정/해제 |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | 프로토콜 라우팅 규칙 순서 변경 |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | 프로토콜 라우팅 규칙 일괄 사용/사용 안 함 |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | 프로토콜 라우팅 규칙 일괄 삭제 |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | 프로토콜 라우팅 규칙 그룹 일괄 설정 |
| GET | `/api/protoroute/settings` | `protoroute:read` | 프로토콜 라우팅 전역 설정 읽기 |
| PUT | `/api/protoroute/settings` | `protoroute:write` | 프로토콜 라우팅 전역 설정 저장 |

## 동적 도메인

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | 모듈 실행 로그 보기 |
| GET | `/api/ddns/logs/sources` | `ddns:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/ddns/logs/export` | `ddns:read` | 모듈 로그 내보내기 |
| GET | `/api/ddns/logs/context` | `ddns:read` | 모듈 로그의 전후 보기 |
| GET | `/api/ddns/logs/stats` | `ddns:read` | 모듈 로그 이상 개요 |
| GET | `/api/ddns/logs/debug` | `ddns:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/ddns/logs/debug` | `ddns:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/ddns/logs` | `ddns:write` | 모듈 실행 로그 비우기 |
| GET | `/api/ddns/tasks` | `ddns:read` | DDNS 작업 목록 조회 |
| POST | `/api/ddns/tasks` | `ddns:write` | DDNS 작업 추가 |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | DDNS 작업 복제 |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | DDNS 작업 수정 |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | DDNS 작업 삭제 |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | DDNS 작업 사용 설정/해제 |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | DDNS 작업 순서 변경 |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | DDNS 작업 일괄 사용/사용 안 함 |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | DDNS 작업 일괄 삭제 |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | DDNS 작업 그룹 일괄 설정 |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | 비밀 값 평문 보기 |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | DDNS 작업 즉시 동기화 |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | DDNS 작업의 레코드 하나 삭제 |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | DDNS 작업의 DNS 레코드를 DNS 제공업체에서 삭제 |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | 작업 내 DNS 레코드의 순서와 그룹 조정 |
| GET | `/api/ddns/providers` | `ddns:read` | 지원되는 DNS 서비스 제공자와 필요한 매개변수 목록 조회 |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | 이 장치의 네트워크 카드 및 주소 목록 조회 |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | OpenWrt odhcpd의 현재 DHCPv6 임대 장치 목록(DUID별로 묶음) |
| POST | `/api/ddns/iptest` | `ddns:write` | 공인 IP 가져오기 테스트 |
| POST | `/api/ddns/test-webhook` | 로그인 세션 전용 | (저장 전이어도 되는) 작업 설정으로 Webhook을 한 번 테스트 호출하고 변수 값, 렌더링된 요청과 응답을 반환 |
| GET | `/api/ddns/defaults` | `ddns:read` | DDNS 기본값 읽기 |
| GET | `/api/ddns/settings` | `ddns:read` | DDNS 전역 설정 읽기 |
| PUT | `/api/ddns/settings` | `ddns:write` | DDNS 전역 설정 저장 |

## STUN 터널링

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | 모듈 실행 로그 보기 |
| GET | `/api/stun/logs/sources` | `stun:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/stun/logs/export` | `stun:read` | 모듈 로그 내보내기 |
| GET | `/api/stun/logs/context` | `stun:read` | 모듈 로그의 전후 보기 |
| GET | `/api/stun/logs/stats` | `stun:read` | 모듈 로그 이상 개요 |
| GET | `/api/stun/logs/debug` | `stun:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/stun/logs/debug` | `stun:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/stun/logs/debug` | `stun:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/stun/logs` | `stun:write` | 모듈 실행 로그 비우기 |
| GET | `/api/stun/rules` | `stun:read` | STUN 규칙 목록 조회 |
| POST | `/api/stun/rules` | `stun:write` | STUN 규칙 추가 |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | STUN 규칙 복제 |
| PUT | `/api/stun/rules/{key}` | `stun:write` | STUN 규칙 수정 |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | STUN 규칙 삭제 |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | STUN 규칙 사용 설정/해제 |
| PUT | `/api/stun/rules-order` | `stun:write` | STUN 규칙 순서 변경 |
| PUT | `/api/stun/rules-enable` | `stun:write` | STUN 규칙 일괄 사용/사용 안 함 |
| POST | `/api/stun/rules-delete` | `stun:write` | STUN 규칙 일괄 삭제 |
| PUT | `/api/stun/rules-group` | `stun:write` | STUN 규칙 그룹 일괄 설정 |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | STUN 규칙 재시작 |
| GET | `/api/stun/netinterfaces` | `stun:read` | 이 장치의 네트워크 카드 및 주소 목록 조회 |
| GET | `/api/stun/settings` | `stun:read` | STUN 전역 설정 읽기 |
| PUT | `/api/stun/settings` | `stun:write` | STUN 전역 설정 저장 |
| POST | `/api/stun/test-hook` | 로그인 세션 전용 | (저장 전이어도 되는) 설정으로 Webhook을 한 번 호출하거나 스크립트를 한 번 실행하고 변수 값과 요청·응답 또는 스크립트 출력을 반환 |

## Tailscale 네트워킹

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | 모듈 실행 로그 보기 |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | 모듈 로그 내보내기 |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | 모듈 로그의 전후 보기 |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | 모듈 로그 이상 개요 |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | 모듈 실행 로그 비우기 |
| GET | `/api/tailscale/instances` | `tailscale:read` | Tailscale 인스턴스 목록 조회 |
| POST | `/api/tailscale/instances` | `tailscale:write` | Tailscale 인스턴스 추가 |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Tailscale 인스턴스 복제 |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Tailscale 인스턴스 수정 |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Tailscale 인스턴스 삭제 |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Tailscale 인스턴스 사용 설정/해제 |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Tailscale 인스턴스 순서 변경 |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Tailscale 인스턴스 일괄 사용/사용 안 함 |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Tailscale 인스턴스 일괄 삭제 |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Tailscale 인스턴스 그룹 일괄 설정 |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | 비밀 값 평문 보기 |
| GET | `/api/tailscale/status` | `tailscale:read` | 모든 Tailscale 인스턴스의 연결 상태 보기 |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | Tailscale 인스턴스의 연결 상태 보기 |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Tailscale 인스턴스 다시 시작 |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Tailscale 인스턴스 로그아웃 |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | 인스턴스의 Serve / Funnel 규칙과 적용 상태 보기 |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | 인스턴스의 Serve / Funnel 규칙을 저장하고 적용 |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | 인스턴스가 게시하는 Tailscale Services와 상태 보기 |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | 인스턴스가 게시하는 Tailscale Services 저장 및 적용 |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | 삭제에 실패한 정의의 재시도를 포함하여 Service 정의를 지금 다시 동기화합니다 |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | 같은 이름의 기존 Service 정의를 인계받습니다. 이후 이 인스턴스가 업데이트하고 Service를 삭제할 때 함께 삭제합니다 |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Service 정의 삭제를 포기하고 tailnet에 유지합니다 |
| GET | `/api/tailscale/settings` | `tailscale:read` | Tailscale 프로그램 설정 읽기 |
| PUT | `/api/tailscale/settings` | 로그인 세션 전용 | Tailscale 프로그램 설정 저장 |
| GET | `/api/tailscale/install` | `tailscale:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/tailscale/install` | `tailscale:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/tailscale/install/check` | `tailscale:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/tailscale/install` | `tailscale:write` | 관리 프로그램 제거 |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | 저장된 이전 버전 삭제 |
| POST | `/api/tailscale/reset` | `tailscale:write` | 모듈 기본 설정 복원 |

## NetBird 네트워크

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | 모듈 실행 로그 보기 |
| GET | `/api/netbird/logs/sources` | `netbird:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/netbird/logs/export` | `netbird:read` | 모듈 로그 내보내기 |
| GET | `/api/netbird/logs/context` | `netbird:read` | 모듈 로그의 전후 보기 |
| GET | `/api/netbird/logs/stats` | `netbird:read` | 모듈 로그 이상 개요 |
| GET | `/api/netbird/logs/debug` | `netbird:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/netbird/logs/debug` | `netbird:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/netbird/logs` | `netbird:write` | 모듈 실행 로그 비우기 |
| GET | `/api/netbird/instances` | `netbird:read` | NetBird 인스턴스 목록 조회 |
| POST | `/api/netbird/instances` | `netbird:write` | NetBird 인스턴스 추가 |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | NetBird 인스턴스 복제 |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | NetBird 인스턴스 수정 |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | NetBird 인스턴스 삭제 |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | NetBird 인스턴스 사용 설정/해제 |
| PUT | `/api/netbird/instances-order` | `netbird:write` | NetBird 인스턴스 순서 변경 |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | NetBird 인스턴스 일괄 사용/사용 안 함 |
| POST | `/api/netbird/instances-delete` | `netbird:write` | NetBird 인스턴스 일괄 삭제 |
| PUT | `/api/netbird/instances-group` | `netbird:write` | NetBird 인스턴스 그룹 일괄 설정 |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | 비밀 값 평문 보기 |
| GET | `/api/netbird/status` | `netbird:read` | 모든 NetBird 인스턴스의 연결 상태 보기 |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | NetBird 인스턴스의 연결 상태 보기 |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | NetBird 인스턴스 다시 시작 |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | NetBird 인스턴스 로그아웃 |
| GET | `/api/netbird/settings` | `netbird:read` | NetBird 프로그램 설정 읽기 |
| PUT | `/api/netbird/settings` | 로그인 세션 전용 | NetBird 프로그램 설정 저장 |
| GET | `/api/netbird/install` | `netbird:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/netbird/install` | `netbird:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/netbird/install/check` | `netbird:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/netbird/install/rollback` | `netbird:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/netbird/install` | `netbird:write` | 관리 프로그램 제거 |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | 저장된 이전 버전 삭제 |
| POST | `/api/netbird/reset` | `netbird:write` | 모듈 기본 설정 복원 |

## EasyTier 네트워크

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | 모듈 실행 로그 보기 |
| GET | `/api/easytier/logs/sources` | `easytier:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/easytier/logs/export` | `easytier:read` | 모듈 로그 내보내기 |
| GET | `/api/easytier/logs/context` | `easytier:read` | 모듈 로그의 전후 보기 |
| GET | `/api/easytier/logs/stats` | `easytier:read` | 모듈 로그 이상 개요 |
| GET | `/api/easytier/logs/debug` | `easytier:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/easytier/logs/debug` | `easytier:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/easytier/logs` | `easytier:write` | 모듈 실행 로그 비우기 |
| GET | `/api/easytier/instances` | `easytier:read` | EasyTier 인스턴스 목록 조회 |
| POST | `/api/easytier/instances` | `easytier:write` | EasyTier 인스턴스 추가 |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | EasyTier 인스턴스 복제 |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | EasyTier 인스턴스 수정 |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | EasyTier 인스턴스 삭제 |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | EasyTier 인스턴스 사용 설정/해제 |
| PUT | `/api/easytier/instances-order` | `easytier:write` | EasyTier 인스턴스 순서 변경 |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | EasyTier 인스턴스 일괄 사용/사용 안 함 |
| POST | `/api/easytier/instances-delete` | `easytier:write` | EasyTier 인스턴스 일괄 삭제 |
| PUT | `/api/easytier/instances-group` | `easytier:write` | EasyTier 인스턴스 그룹 일괄 설정 |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | 비밀 값 평문 보기 |
| GET | `/api/easytier/status` | `easytier:read` | 모든 EasyTier 인스턴스의 실행 상태 보기 |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | EasyTier 인스턴스의 실행 상태 보기 |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | EasyTier 인스턴스 다시 시작 |
| GET | `/api/easytier/settings` | `easytier:read` | EasyTier 프로그램 설정 읽기 |
| PUT | `/api/easytier/settings` | 로그인 세션 전용 | EasyTier 프로그램 설정 저장 |
| GET | `/api/easytier/install` | `easytier:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/easytier/install` | `easytier:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/easytier/install/check` | `easytier:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/easytier/install/rollback` | `easytier:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/easytier/install` | `easytier:write` | 관리 프로그램 제거 |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | 저장된 이전 버전 삭제 |
| POST | `/api/easytier/reset` | `easytier:write` | 모듈 기본 설정 복원 |

## WireGuard 네트워크

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | 모듈 실행 로그 보기 |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | 모듈 로그 내보내기 |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | 모듈 로그의 전후 보기 |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | 모듈 로그 이상 개요 |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | 모듈 실행 로그 비우기 |
| GET | `/api/wireguard/instances` | `wireguard:read` | WireGuard 인터페이스 목록 조회 |
| POST | `/api/wireguard/instances` | `wireguard:write` | WireGuard 인터페이스 추가 |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | WireGuard 인터페이스 복제 |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | WireGuard 인터페이스 수정 |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | WireGuard 인터페이스 삭제 |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | WireGuard 인터페이스 사용 설정/해제 |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | WireGuard 인터페이스 순서 변경 |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | WireGuard 인터페이스 일괄 사용/사용 안 함 |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | WireGuard 인터페이스 일괄 삭제 |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | WireGuard 인터페이스 그룹 일괄 설정 |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | 비밀 값 평문 보기 |
| GET | `/api/wireguard/status` | `wireguard:read` | 모든 WireGuard 인터페이스의 실행 상태 보기 |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | WireGuard 인터페이스의 실행 상태 보기 |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | WireGuard 인터페이스 재생성 |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | 피어 설정 파일 내보내기 |
| POST | `/api/wireguard/keypair` | `wireguard:write` | WireGuard 키 쌍 생성 |
| POST | `/api/wireguard/psk` | `wireguard:write` | 사전 공유 키 생성 |
| POST | `/api/wireguard/reset` | `wireguard:write` | 모듈 기본 설정 복원 |

## frp 내부망 터널링

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | 모듈 실행 로그 보기 |
| GET | `/api/frp/logs/sources` | `frp:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/frp/logs/export` | `frp:read` | 모듈 로그 내보내기 |
| GET | `/api/frp/logs/context` | `frp:read` | 모듈 로그의 전후 보기 |
| GET | `/api/frp/logs/stats` | `frp:read` | 모듈 로그 이상 개요 |
| GET | `/api/frp/logs/debug` | `frp:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/frp/logs/debug` | `frp:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/frp/logs/debug` | `frp:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/frp/logs` | `frp:write` | 모듈 실행 로그 비우기 |
| GET | `/api/frp/clients` | `frp:read` | frp 클라이언트 목록 조회 |
| POST | `/api/frp/clients` | `frp:write` | frp 클라이언트 추가 |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | frp 클라이언트 복제 |
| PUT | `/api/frp/clients/{key}` | `frp:write` | frp 클라이언트 수정 |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | frp 클라이언트 삭제 |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | frp 클라이언트 사용 설정/해제 |
| PUT | `/api/frp/clients-order` | `frp:write` | frp 클라이언트 순서 변경 |
| PUT | `/api/frp/clients-enable` | `frp:write` | frp 클라이언트 일괄 사용/사용 안 함 |
| POST | `/api/frp/clients-delete` | `frp:write` | frp 클라이언트 일괄 삭제 |
| PUT | `/api/frp/clients-group` | `frp:write` | frp 클라이언트 그룹 일괄 설정 |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | 비밀 값 평문 보기 |
| GET | `/api/frp/servers` | `frp:read` | frp 서버 목록 조회 |
| POST | `/api/frp/servers` | `frp:write` | frp 서버 추가 |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | frp 서버 복제 |
| PUT | `/api/frp/servers/{key}` | `frp:write` | frp 서버 수정 |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | frp 서버 삭제 |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | frp 서버 사용 설정/해제 |
| PUT | `/api/frp/servers-order` | `frp:write` | frp 서버 순서 변경 |
| PUT | `/api/frp/servers-enable` | `frp:write` | frp 서버 일괄 사용/사용 안 함 |
| POST | `/api/frp/servers-delete` | `frp:write` | frp 서버 일괄 삭제 |
| PUT | `/api/frp/servers-group` | `frp:write` | frp 서버 그룹 일괄 설정 |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | 비밀 값 평문 보기 |
| GET | `/api/frp/proxies` | `frp:read` | frp 프록시 목록 조회 |
| POST | `/api/frp/proxies` | `frp:write` | frp 프록시 추가 |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | frp 프록시 복제 |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | frp 프록시 수정 |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | frp 프록시 삭제 |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | frp 프록시 사용 설정/해제 |
| PUT | `/api/frp/proxies-order` | `frp:write` | frp 프록시 순서 변경 |
| PUT | `/api/frp/proxies-enable` | `frp:write` | frp 프록시 일괄 사용/사용 안 함 |
| POST | `/api/frp/proxies-delete` | `frp:write` | frp 프록시 일괄 삭제 |
| PUT | `/api/frp/proxies-group` | `frp:write` | frp 프록시 그룹 일괄 설정 |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | 비밀 값 평문 보기 |
| POST | `/api/frp/import` | `frp:write` | 기존 frpc / frps 설정 가져오기 (구버전 ini와 신버전 toml 지원). apply가 false이면 미리보기만 수행 |
| GET | `/api/frp/status` | `frp:read` | 활성화된 모든 인스턴스의 실행 상태 읽기 (frpc 프록시 상태와 frps 요약) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | frps 인스턴스의 프록시, 클라이언트, 연결 출발지 읽기 |
| GET | `/api/frp/install` | `frp:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/frp/install` | `frp:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/frp/install/check` | `frp:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/frp/install/rollback` | `frp:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/frp/install` | `frp:write` | 관리 프로그램 제거 |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | 저장된 이전 버전 삭제 |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | frpc 인스턴스 재시작 |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | frps 인스턴스 재시작 |
| GET | `/api/frp/settings` | `frp:read` | 프로그램 경로와 버전 조회 |
| PUT | `/api/frp/settings` | `frp:write` | 프로그램 경로 저장 |
| POST | `/api/frp/reset` | `frp:write` | 모듈 기본 설정 복원 |

## Cloudflare 터널

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | 모듈 실행 로그 보기 |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | 모듈 로그 내보내기 |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | 모듈 로그의 전후 보기 |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | 모듈 로그 이상 개요 |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | 모듈 실행 로그 비우기 |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | Cloudflare 터널 목록 조회 |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Cloudflare 터널 추가 |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Cloudflare 터널 복제 |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Cloudflare 터널 수정 |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Cloudflare 터널 삭제 |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Cloudflare 터널 사용 설정/해제 |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Cloudflare 터널 순서 변경 |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Cloudflare 터널 일괄 사용/사용 안 함 |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Cloudflare 터널 일괄 삭제 |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Cloudflare 터널 그룹 일괄 설정 |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | 비밀 값 평문 보기 |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Cloudflare 터널 재시작 |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | 토큰 터널의 라우팅 규칙 조회 |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | 토큰 터널의 라우팅 규칙 저장 |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Cloudflare 터널 설정 읽기 |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Cloudflare 터널 설정 저장 |
| GET | `/api/cloudflared/install` | `cloudflared:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/cloudflared/install` | `cloudflared:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | 관리 프로그램 제거 |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | 저장된 이전 버전 삭제 |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | 모듈 기본 설정 복원 |

## SSL 인증서

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | 모듈 실행 로그 보기 |
| GET | `/api/ssl/logs/sources` | `ssl:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/ssl/logs/export` | `ssl:read` | 모듈 로그 내보내기 |
| GET | `/api/ssl/logs/context` | `ssl:read` | 모듈 로그의 전후 보기 |
| GET | `/api/ssl/logs/stats` | `ssl:read` | 모듈 로그 이상 개요 |
| GET | `/api/ssl/logs/debug` | `ssl:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/ssl/logs/debug` | `ssl:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/ssl/logs` | `ssl:write` | 모듈 실행 로그 비우기 |
| GET | `/api/ssl/certs` | `ssl:read` | 인증서 목록 조회 |
| POST | `/api/ssl/certs` | `ssl:write` | 인증서 추가 |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | 인증서 복제 |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | 인증서 수정 |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | 인증서 삭제 |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | 인증서 사용 설정/해제 |
| PUT | `/api/ssl/certs-order` | `ssl:write` | 인증서 순서 변경 |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | 인증서 일괄 사용/사용 안 함 |
| POST | `/api/ssl/certs-delete` | `ssl:write` | 인증서 일괄 삭제 |
| PUT | `/api/ssl/certs-group` | `ssl:write` | 인증서 그룹 일괄 설정 |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | 비밀 값 평문 보기 |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | 인증서 즉시 발급 또는 갱신 |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | 인증서와 개인 키 다운로드 |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | 인증서 지금 배포 |
| POST | `/api/ssl/test-script` | `ssl:write` | (저장 전이어도 되는) 매핑 설정으로 인증서 변경 스크립트를 한 번 테스트 실행하고 변수 값, 종료 코드와 출력을 반환 |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | 선택 가능한 배포 대상 목록 |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | fnOS 시스템 인증서 목록 |
| GET | `/api/ssl/providers` | `ssl:read` | 지원되는 DNS 검증 서비스 제공자 목록 조회 |
| GET | `/api/ssl/settings` | `ssl:read` | 인증서 전역 설정 읽기 |
| PUT | `/api/ssl/settings` | `ssl:write` | 인증서 전역 설정 저장 |

## WAF 방화벽

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | 모듈 실행 로그 보기 |
| GET | `/api/waf/logs/sources` | `waf:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/waf/logs/export` | `waf:read` | 모듈 로그 내보내기 |
| GET | `/api/waf/logs/context` | `waf:read` | 모듈 로그의 전후 보기 |
| GET | `/api/waf/logs/stats` | `waf:read` | 모듈 로그 이상 개요 |
| GET | `/api/waf/logs/debug` | `waf:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/waf/logs/debug` | `waf:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/waf/logs/debug` | `waf:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/waf/logs` | `waf:write` | 모듈 실행 로그 비우기 |
| GET | `/api/waf/instances` | `waf:read` | WAF 인스턴스 목록 조회 |
| POST | `/api/waf/instances` | `waf:write` | WAF 인스턴스 추가 |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | WAF 인스턴스 복제 |
| PUT | `/api/waf/instances/{key}` | `waf:write` | WAF 인스턴스 수정 |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | WAF 인스턴스 삭제 |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | WAF 인스턴스 사용 설정/해제 |
| PUT | `/api/waf/instances-order` | `waf:write` | WAF 인스턴스 순서 변경 |
| PUT | `/api/waf/instances-enable` | `waf:write` | WAF 인스턴스 일괄 사용/사용 안 함 |
| POST | `/api/waf/instances-delete` | `waf:write` | WAF 인스턴스 일괄 삭제 |
| PUT | `/api/waf/instances-group` | `waf:write` | WAF 인스턴스 그룹 일괄 설정 |
| POST | `/api/waf/safeline/test` | `waf:write` | SafeLine 탐지 엔진 테스트 |
| GET | `/api/waf/crs` | `waf:read` | OWASP CRS 규칙 파일 목록 조회 |
| GET | `/api/waf/crs/{file}` | `waf:read` | CRS 규칙 파일 하나 읽기 |

## Web 서비스

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | 모듈 실행 로그 보기 |
| GET | `/api/webservice/logs/sources` | `webservice:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/webservice/logs/export` | `webservice:read` | 모듈 로그 내보내기 |
| GET | `/api/webservice/logs/context` | `webservice:read` | 모듈 로그의 전후 보기 |
| GET | `/api/webservice/logs/stats` | `webservice:read` | 모듈 로그 이상 개요 |
| GET | `/api/webservice/logs/debug` | `webservice:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/webservice/logs/debug` | `webservice:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/webservice/logs` | `webservice:write` | 모듈 실행 로그 비우기 |
| GET | `/api/webservice/listeners` | `webservice:read` | Web 서비스 수신 대기 목록 조회 |
| POST | `/api/webservice/listeners` | `webservice:write` | Web 서비스 수신 대기 추가 |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Web 서비스 수신 대기 복제 |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Web 서비스 수신 대기 수정 |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Web 서비스 수신 대기 삭제 |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Web 서비스 수신 대기 사용 설정/해제 |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Web 서비스 수신 대기 순서 변경 |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Web 서비스 수신 대기 일괄 사용/사용 안 함 |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Web 서비스 수신 대기 일괄 삭제 |
| GET | `/api/webservice/iplists` | `webservice:read` | 구독 IP 목록 조회 |
| POST | `/api/webservice/iplists` | `webservice:write` | 구독 IP 목록 추가 |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | 구독 IP 목록 복제 |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | 구독 IP 목록 수정 |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | 구독 IP 목록 삭제 |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | 구독 IP 목록 사용 설정/해제 |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | 구독 IP 목록 순서 변경 |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | 구독 IP 목록 일괄 사용/사용 안 함 |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | 구독 IP 목록 일괄 삭제 |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | 구독 IP 목록 지금 새로고침 |
| GET | `/api/webservice/errorpages` | `webservice:read` | 사용자 지정 오류 페이지 목록(페이지 내용 제외) |
| POST | `/api/webservice/errorpages` | `webservice:write` | 사용자 지정 오류 페이지 추가: 업로드한 페이지는 정리 후 저장하고, 파일 페이지는 파일 사용 가능 여부를 확인합니다 |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | 사용자 지정 오류 페이지 조회(페이지 내용 포함) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | 사용자 지정 오류 페이지 수정 |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | 사용자 지정 오류 페이지 삭제(사이트에서 참조 중이면 거부) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | 페이지의 안전성과 사용 가능성을 검사하고 미리보기를 생성합니다(저장하지 않음) |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | 기본 스타일과 모든 내장 스타일 미리보기. ?code= 로 상태 코드 지정(기본값 502) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | 사용자 지정 오류 페이지 미리보기. ?code= 로 상태 코드 지정(기본값 502) |
| GET | `/api/webservice/panels` | `webservice:read` | 내비게이션 패널 목록 조회 |
| POST | `/api/webservice/panels` | `webservice:write` | 내비게이션 패널 추가 |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | 내비게이션 패널 복제 |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | 내비게이션 패널 수정 |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | 내비게이션 패널 삭제 |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | 내비게이션 패널 사용 설정/해제 |
| PUT | `/api/webservice/panels-order` | `webservice:write` | 내비게이션 패널 순서 변경 |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | 내비게이션 패널 일괄 사용/사용 안 함 |
| POST | `/api/webservice/panels-delete` | `webservice:write` | 내비게이션 패널 일괄 삭제 |
| PUT | `/api/webservice/panels-group` | `webservice:write` | 내비게이션 패널 그룹 일괄 설정 |
| POST | `/api/webservice/panels/preview` | `webservice:write` | 내비게이션 패널 미리보기 |
| GET | `/api/webservice/panels/icons` | `webservice:read` | 내비게이션 패널 내장 아이콘 목록 |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Sun-Panel 설정 변환 |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | 링크 주소에서 사이트 아이콘을 가져옵니다. 각 주소에 차례로 접속해 페이지에 선언된 아이콘과 Web App Manifest를 읽고, 없으면 /favicon.ico를 사용해 data:image 이미지를 반환합니다(저장하지 않음). 주소는 변수가 없는 http/https여야 합니다 |
| GET | `/api/webservice/maintenance` | `webservice:read` | 유지 보수 계획 목록 조회 |
| POST | `/api/webservice/maintenance` | `webservice:write` | 유지 보수 계획 추가 |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | 유지 보수 계획 복제 |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | 유지 보수 계획 수정 |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | 유지 보수 계획 삭제 |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | 유지 보수 계획 사용 설정/해제 |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | 유지 보수 계획 순서 변경 |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | 유지 보수 계획 일괄 사용/사용 안 함 |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | 유지 보수 계획 일괄 삭제 |
| GET | `/api/webservice/users` | `webservice:read` | 공유 사용자와 OIDC ID 공급자 조회 |
| PUT | `/api/webservice/users` | `webservice:write` | 공유 사용자와 OIDC ID 공급자 저장, 사이트 일괄 설정 |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | 공유 사용자의 Passkey를 삭제합니다(id는 공유 사용자 ID, cred는 Passkey 식별자). Passkey는 사용자 본인만 등록할 수 있고 관리자는 삭제만 가능합니다(예: 기기 분실 시) |
| POST | `/api/webservice/sites/batch` | `webservice:write` | 사이트 일괄 작업: 활성화·비활성화, 삭제, 도메인 추가·삭제·교체, 일부 옵션 변경, 다른 리스너로 이동. 모든 사이트가 검증을 통과해야 저장되며 하나라도 실패하면 아무것도 변경하지 않습니다 |
| GET | `/api/webservice/cache` | `webservice:read` | 사이트 응답 캐시의 항목 수와 사용량(?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | 사이트의 응답 캐시를 비웁니다. path를 비우면 전체, 지정하면 경로가 일치하는 항목만 비웁니다(캐시 규칙 경로와 같은 형식, * 지원) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | 리스너의 ECH 키를 교체합니다. 새 키는 즉시 적용되고 이전 키는 계속 복호화에 사용됩니다. HTTPS 레코드에 게시할 새 설정이 ech.configList에 담긴 리스너 정보를 반환합니다 |
| POST | `/api/webservice/import/nginx` | `webservice:write` | nginx 설정 가져오기 |
| GET | `/api/webservice/settings` | `webservice:read` | Web 서비스 전역 설정 읽기 |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | 공유 사용자의 TOTP 비밀 키 평문 보기(사용자 이름으로 색인) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | 서드파티 로그인의 Client Secret 평문 보기(로그인 방식 ID로 색인) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | 인증 표시 키 평문 보기(authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | 공유 사용자의 새 TOTP 키 생성(저장하지 않음, 설정 저장 후 적용) |
| PUT | `/api/webservice/settings` | `webservice:write` | Web 서비스 전역 설정 저장 |
| GET | `/api/webservice/stats` | `webservice:read` | 사이트 분 단위 통계 (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Prometheus 텍스트 형식 지표 |
| GET | `/api/webservice/topology` | `webservice:read` | Web 서비스 토폴로지 스냅숏 |
| GET | `/api/webservice/route-match` | `webservice:read` | 요청 라우팅 시험 매칭: 접속 주소(?url=&method=&listener=&ip=)를 주면 요청이 들어갈 리스너, 사이트, 경로 규칙과 이유를 반환합니다. 결과는 실행 중인 리스너에서 가져오므로 실제 처리와 일치하며, 방문자 주소나 로그인 상태 등에 따라 달라지는 단계는 런타임에 결정됨으로 표시됩니다 |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | 인증서 변경 영향(?cert=인증서key): 현재 해당 인증서로 HTTPS를 제공하는 사이트 도메인과, 삭제 또는 비활성화 후 핸드셰이크에 대신 사용될 인증서를 나열합니다(대체가 없으면 비어 있음) |
| GET | `/api/webservice/site-templates` | `webservice:read` | 기존 사이트를 템플릿으로 사용합니다. 리버스 프록시 사이트에서 그대로 쓸 수 있는 설정(site, 구조는 사이트 설정과 동일)을 나열하며, key, 이름, 도메인, 백엔드, 비고, 계정과 비밀번호, 공유 링크, 경로별 백엔드, 사용자별 분배, 아웃바운드 프록시, 사이트 아이콘, 허용 입구는 제외됩니다. omitted는 사이트에 설정되어 있지만 템플릿에 포함되지 않은 필드입니다 |
| GET | `/api/webservice/visitors` | `webservice:read` | 방문자 감사 목록 |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | 방문자 한 명의 감사 기록 |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | 방문자 감사 기록 삭제 |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | 방문자 감사 설정과 저장소 상태 조회 |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | 방문자 감사 설정 저장 |
| GET | `/api/webservice/topology/replay` | `webservice:read` | 토폴로지 재생 개요 |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | 특정 시점의 토폴로지 재생 스냅숏 |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | 토폴로지 재생 설정 변경 |
| GET | `/api/webservice/loginpage` | `webservice:read` | 웹 인증 페이지(로그인, 비밀번호 변경, Passkey 관리)의 외관 설정과 내장 스타일 목록 조회 |
| PUT | `/api/webservice/loginpage` | `webservice:write` | 웹 인증 페이지의 외관 저장: 스타일, 강조 색상, 배경 이미지, 로고, 제목, 설명, 바닥글 브랜드 표시, 사용자 정의 CSS |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | (저장 전이어도 되는) 외관 설정으로 로그인 페이지 미리보기를 생성합니다. styles가 비어 있으면 기본 스타일과 모든 내장 스타일을 생성합니다 |
| POST | `/api/webservice/diagnose` | `webservice:write` | 사이트 점검 |
| GET | `/api/webservice/connections` | `webservice:read` | 사이트의 진행 중인 요청과 최근 종료된 장시간 요청 (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | 사이트에서 진행 중인 요청을 끊고 출발지 주소를 함께 차단할 수 있음(banSeconds가 -1이면 영구) |
| GET | `/api/webservice/bans` | `webservice:read` | 현재 차단된 IP |
| POST | `/api/webservice/bans` | `webservice:write` | IP 수동 차단(seconds가 0이면 24시간, -1이면 영구) |
| DELETE | `/api/webservice/bans` | `webservice:write` | 차단 해제 (body는 {"key": 주소}) |
| GET | `/api/webservice/geoip` | `webservice:read` | GeoIP 데이터베이스 상태 |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | GeoIP 데이터베이스 업로드 (multipart 필드 file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | 주소에서 GeoIP 데이터베이스(.mmdb) 다운로드 |
| DELETE | `/api/webservice/geoip` | `webservice:write` | GeoIP 데이터베이스 제거 |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | ASN 데이터베이스 상태 |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | 로드된 ASN 데이터베이스의 모든 번호와 조직 검색 (?q=키워드&ids=목록&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | ASN 데이터베이스 업로드 (multipart 필드 file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | URL에서 ASN 데이터베이스(.mmdb) 다운로드 |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | ASN 데이터베이스 제거 |

## 침입 방지

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | 모듈 실행 로그 보기 |
| GET | `/api/guard/logs/sources` | `guard:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/guard/logs/export` | `guard:read` | 모듈 로그 내보내기 |
| GET | `/api/guard/logs/context` | `guard:read` | 모듈 로그의 전후 보기 |
| GET | `/api/guard/logs/stats` | `guard:read` | 모듈 로그 이상 개요 |
| GET | `/api/guard/logs/debug` | `guard:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/guard/logs/debug` | `guard:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/guard/logs/debug` | `guard:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/guard/logs` | `guard:write` | 모듈 실행 로그 비우기 |
| GET | `/api/guard/jails` | `guard:read` | 침입 방지 규칙 목록 조회 |
| POST | `/api/guard/jails` | `guard:write` | 침입 방지 규칙 추가 |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | 침입 방지 규칙 복제 |
| PUT | `/api/guard/jails/{key}` | `guard:write` | 침입 방지 규칙 수정 |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | 침입 방지 규칙 삭제 |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | 침입 방지 규칙 사용 설정/해제 |
| PUT | `/api/guard/jails-order` | `guard:write` | 침입 방지 규칙 순서 변경 |
| PUT | `/api/guard/jails-enable` | `guard:write` | 침입 방지 규칙 일괄 사용/사용 안 함 |
| POST | `/api/guard/jails-delete` | `guard:write` | 침입 방지 규칙 일괄 삭제 |
| PUT | `/api/guard/jails-group` | `guard:write` | 침입 방지 규칙 그룹 일괄 설정 |
| GET | `/api/guard/presets` | `guard:read` | 일반 서비스용 규칙 템플릿 |
| POST | `/api/guard/jails/test` | `guard:write` | 샘플로 로그 규칙 테스트 |
| GET | `/api/guard/status` | `guard:read` | 방화벽 동기화 상태와 실행 환경 |
| GET | `/api/guard/settings` | `guard:read` | 전역 설정 |
| PUT | `/api/guard/settings` | `guard:write` | 전역 설정 변경 |
| GET | `/api/guard/bans` | `guard:read` | 현재 차단된 IP |
| POST | `/api/guard/bans` | `guard:write` | IP 또는 네트워크 수동 차단(seconds가 0이면 기본 시간, -1이면 영구) |
| DELETE | `/api/guard/bans` | `guard:write` | 차단 해제 (body는 {"key": 주소}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Gately가 시스템 방화벽에 기록한 규칙(텍스트) |

## 포트 노킹

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | 모듈 실행 로그 보기 |
| GET | `/api/knock/logs/sources` | `knock:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/knock/logs/export` | `knock:read` | 모듈 로그 내보내기 |
| GET | `/api/knock/logs/context` | `knock:read` | 모듈 로그의 전후 보기 |
| GET | `/api/knock/logs/stats` | `knock:read` | 모듈 로그 이상 개요 |
| GET | `/api/knock/logs/debug` | `knock:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/knock/logs/debug` | `knock:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/knock/logs/debug` | `knock:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/knock/logs` | `knock:write` | 모듈 실행 로그 비우기 |
| GET | `/api/knock/rules` | `knock:read` | 포트 노킹 규칙 목록 조회 |
| POST | `/api/knock/rules` | `knock:write` | 포트 노킹 규칙 추가 |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | 포트 노킹 규칙 복제 |
| PUT | `/api/knock/rules/{key}` | `knock:write` | 포트 노킹 규칙 수정 |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | 포트 노킹 규칙 삭제 |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | 포트 노킹 규칙 사용 설정/해제 |
| PUT | `/api/knock/rules-order` | `knock:write` | 포트 노킹 규칙 순서 변경 |
| PUT | `/api/knock/rules-enable` | `knock:write` | 포트 노킹 규칙 일괄 사용/사용 안 함 |
| POST | `/api/knock/rules-delete` | `knock:write` | 포트 노킹 규칙 일괄 삭제 |
| PUT | `/api/knock/rules-group` | `knock:write` | 포트 노킹 규칙 그룹 일괄 설정 |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | 비밀 값 평문 보기 |
| GET | `/api/knock/settings` | `knock:read` | 전역 설정 |
| PUT | `/api/knock/settings` | `knock:write` | 전역 설정 변경 |
| GET | `/api/knock/status` | `knock:read` | 수신 대기, 방화벽 차단 상태 및 현재 유효한 허가 |
| DELETE | `/api/knock/grants` | `knock:write` | 허용 철회(body 는 {"addr": 주소, "rule": 규칙 key} 이며, rule 을 비우면 해당 주소의 모든 허용을 철회합니다. 네트워크 대역 허용의 주소는 주소/접두사 길이 로 씁니다) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Gately 가 시스템 방화벽에 기록한 차단 규칙(텍스트) |

## Wake-on-LAN

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | 모듈 실행 로그 보기 |
| GET | `/api/wol/logs/sources` | `wol:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/wol/logs/export` | `wol:read` | 모듈 로그 내보내기 |
| GET | `/api/wol/logs/context` | `wol:read` | 모듈 로그의 전후 보기 |
| GET | `/api/wol/logs/stats` | `wol:read` | 모듈 로그 이상 개요 |
| GET | `/api/wol/logs/debug` | `wol:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/wol/logs/debug` | `wol:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/wol/logs/debug` | `wol:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/wol/logs` | `wol:write` | 모듈 실행 로그 비우기 |
| GET | `/api/wol/devices` | `wol:read` | 장치 깨우기 목록 조회 |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | 장치 깨우기 추가 |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | 장치 깨우기 복제 |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | 장치 깨우기 수정 |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | 장치 깨우기 삭제 |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | 장치 깨우기 사용 설정/해제 |
| PUT | `/api/wol/devices-order` | `wol:write` | 장치 깨우기 순서 변경 |
| PUT | `/api/wol/devices-enable` | `wol:write` | 장치 깨우기 일괄 사용/사용 안 함 |
| POST | `/api/wol/devices-delete` | `wol:write` | 장치 깨우기 일괄 삭제 |
| PUT | `/api/wol/devices-group` | `wol:write` | 장치 깨우기 그룹 일괄 설정 |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | 비밀 값 평문 보기 |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | 장치에 깨우기 매직 패킷 전송 |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | 원격 종료(에이전트 방식은 재시작·절전도 가능) |
| GET | `/api/wol/agents` | `wol:read` | 에이전트 연결 정보(장치 key 기준 색인) |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | 에이전트 토큰을 다시 생성합니다. 연결된 에이전트는 즉시 끊어집니다 |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | 에이전트 스크립트 다운로드(gately-agent.sh 또는 gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | 에이전트 스크립트의 SHA-256(파일 이름별). 설치 명령이 내려받은 스크립트를 검증하는 데 사용합니다 |
| GET | `/api/wol/status` | `wol:read` | 장치 온라인 상태 보기 |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | 원격 종료에 쓸 수 있는 SSH 연결 목록 |
| GET | `/api/wol/bemfa` | `wol:read` | Bemfa 연동 설정과 연결 상태 |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Bemfa 개인 키 보기 |
| PUT | `/api/wol/bemfa` | `wol:write` | Bemfa 연동 설정 수정 |
| POST | `/api/wol/public/agent/poll` | 로그인 없음 | Wake-on-LAN 에이전트의 명령 롱 폴링 |
| POST | `/api/wol/public/agent/ack` | 로그인 없음 | Wake-on-LAN 에이전트의 명령 확인 또는 결과 보고 |
| GET | `/api/wol/public/agent/{name}` | 로그인 없음 | Wake-on-LAN 에이전트 스크립트 다운로드 |
| POST | `/api/wol/public/agent/{name}` | 로그인 없음 | Wake-on-LAN 에이전트 스크립트 다운로드 |

## Web 터미널

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | 모듈 실행 로그 보기 |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | 모듈 로그 내보내기 |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | 모듈 로그의 전후 보기 |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | 모듈 로그 이상 개요 |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | 모듈 실행 로그 비우기 |
| GET | `/api/webterminal/connections` | `webterminal:read` | 터미널 연결 목록 조회 |
| POST | `/api/webterminal/connections` | `webterminal:write` | 터미널 연결 추가 |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | 터미널 연결 복제 |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | 터미널 연결 수정 |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | 터미널 연결 삭제 |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | 터미널 연결 사용 설정/해제 |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | 터미널 연결 순서 변경 |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | 터미널 연결 일괄 사용/사용 안 함 |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | 터미널 연결 일괄 삭제 |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | 터미널 연결 그룹 일괄 설정 |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | 비밀 값 평문 보기 |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | 기록된 호스트 키 삭제 |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | 저장된 연결 테스트 |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | 임시 연결 매개변수 테스트 |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | 연결 설정 바로가기 |
| GET | `/api/webterminal/credentials` | `webterminal:read` | 터미널 인증 프리셋 목록 조회 |
| POST | `/api/webterminal/credentials` | `webterminal:write` | 터미널 인증 프리셋 추가 |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | 터미널 인증 프리셋 복제 |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | 터미널 인증 프리셋 수정 |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | 터미널 인증 프리셋 삭제 |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | 터미널 인증 프리셋 사용 설정/해제 |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | 터미널 인증 프리셋 순서 변경 |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | 터미널 인증 프리셋 일괄 사용/사용 안 함 |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | 터미널 인증 프리셋 일괄 삭제 |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | 비밀 값 평문 보기 |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | 터미널 세션 열기 (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | 기존 터미널 세션에 연결 (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | 터미널 세션 목록 조회 |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | 터미널 세션 상세 정보 보기 |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | 터미널 세션 메모 수정 |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | 터미널 세션 통계 보기 |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | 터미널 세션 닫기 |
| GET | `/api/webterminal/security` | 로그인 세션 전용 | 터미널 보안 설정 상태 보기 |
| POST | `/api/webterminal/security/agreement` | 로그인 세션 전용 | 터미널 이용 약관 동의 |
| POST | `/api/webterminal/security/2fa/setup` | 로그인 세션 전용 | 터미널 2단계 인증 키 생성 |
| POST | `/api/webterminal/security/2fa/enable` | 로그인 세션 전용 | 터미널 2단계 인증 켜기 |
| POST | `/api/webterminal/security/2fa/disable` | 로그인 세션 전용 | 터미널 2단계 인증 끄기 |
| POST | `/api/webterminal/security/verify2fa` | 로그인 세션 전용 | 터미널 2단계 인증 코드 확인 |
| GET | `/api/webterminal/security/check2fa` | 로그인 세션 전용 | 터미널 2단계 인증 통과 여부 확인 |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | 원격 디렉터리 목록 조회 |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | 원격 파일 읽기 |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | 원격 파일 쓰기 |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | 원격 호스트에 파일 업로드 |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | 원격 디렉터리 생성 |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | 원격 빈 파일 생성 |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | 원격 파일 이름 변경 또는 이동 |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | 원격 파일 복사 |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | 원격 파일 권한 수정 |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | 원격 파일 삭제 |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | 원격 호스트에서 파일 압축 |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | 원격 호스트에서 파일 압축 해제 |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | 원격 압축 파일 내용 미리보기 |
| GET | `/api/webterminal/settings` | `webterminal:read` | Web 터미널 설정 읽기 |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Web 터미널 설정 저장 |
| GET | `/api/webterminal/shells` | `webterminal:read` | 이 장치에서 사용 가능한 Shell 목록 조회 |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | 전역 단축 명령 읽기 |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | 전역 단축 명령 저장 |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | 분할 화면 레이아웃 읽기 |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | 분할 화면 레이아웃 저장 |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | 분할 화면 레이아웃 초기화 |

## 예약 작업

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | 모듈 실행 로그 보기 |
| GET | `/api/cron/logs/sources` | `cron:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/cron/logs/export` | `cron:read` | 모듈 로그 내보내기 |
| GET | `/api/cron/logs/context` | `cron:read` | 모듈 로그의 전후 보기 |
| GET | `/api/cron/logs/stats` | `cron:read` | 모듈 로그 이상 개요 |
| GET | `/api/cron/logs/debug` | `cron:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/cron/logs/debug` | `cron:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/cron/logs/debug` | `cron:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/cron/logs` | `cron:write` | 모듈 실행 로그 비우기 |
| GET | `/api/cron/tasks` | `cron:read` | 예약 작업 목록 조회 |
| POST | `/api/cron/tasks` | `cron:write` | 예약 작업 추가 |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | 예약 작업 복제 |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | 예약 작업 수정 |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | 예약 작업 삭제 |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | 예약 작업 사용 설정/해제 |
| PUT | `/api/cron/tasks-order` | `cron:write` | 예약 작업 순서 변경 |
| PUT | `/api/cron/tasks-enable` | `cron:write` | 예약 작업 일괄 사용/사용 안 함 |
| POST | `/api/cron/tasks-delete` | `cron:write` | 예약 작업 일괄 삭제 |
| PUT | `/api/cron/tasks-group` | `cron:write` | 예약 작업 그룹 일괄 설정 |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | 예약 작업 즉시 실행 |
| POST | `/api/cron/test` | 로그인 세션 전용 | (저장 전이어도 되는) 작업 설정으로 한 번 테스트 실행(기록 안 함, 재시도 없음)하고 변수 값과 요청·응답 또는 명령 출력을 반환 |
| POST | `/api/cron/parse` | `cron:write` | Cron 표현식 파싱 및 미리보기 |

## Docker 관리

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | 모듈 실행 로그 보기 |
| GET | `/api/docker/logs/sources` | `docker:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/docker/logs/export` | `docker:read` | 모듈 로그 내보내기 |
| GET | `/api/docker/logs/context` | `docker:read` | 모듈 로그의 전후 보기 |
| GET | `/api/docker/logs/stats` | `docker:read` | 모듈 로그 이상 개요 |
| GET | `/api/docker/logs/debug` | `docker:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/docker/logs/debug` | `docker:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/docker/logs/debug` | `docker:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/docker/logs` | `docker:write` | 모듈 실행 로그 비우기 |
| GET | `/api/docker/tasks` | `docker:read` | 백그라운드 작업 목록 조회 |
| GET | `/api/docker/tasks/{id}` | `docker:read` | 백그라운드 작업 진행 상황 및 출력 보기 |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | 진행 중인 백그라운드 작업 취소 |
| DELETE | `/api/docker/tasks` | `docker:write` | 종료된 백그라운드 작업 정리 |
| GET | `/api/docker/images` | `docker:read` | 이미지 목록 조회 |
| POST | `/api/docker/images/pull` | `docker:write` | 이미지 가져오기 |
| POST | `/api/docker/images/push` | `docker:write` | 이미지 푸시 |
| POST | `/api/docker/images/search` | `docker:write` | 이미지 검색 |
| POST | `/api/docker/images/load` | `docker:write` | 이미지 파일 가져오기 |
| POST | `/api/docker/images/build` | `docker:write` | 이미지 빌드 |
| GET | `/api/docker/images/{id}` | `docker:read` | 이미지 상세 정보 보기 |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | 이미지에 태그 지정 |
| DELETE | `/api/docker/images/{id}` | `docker:write` | 이미지 삭제 |
| GET | `/api/docker/images/{id}/export` | `docker:write` | 이미지 내보내기 |
| GET | `/api/docker/networks` | `docker:read` | 네트워크 목록 조회 |
| POST | `/api/docker/networks` | `docker:write` | 네트워크 생성 |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | 네트워크 삭제 |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | 컨테이너를 네트워크에 연결 |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | 컨테이너를 네트워크에서 분리 |
| GET | `/api/docker/volumes` | `docker:read` | 볼륨 목록 조회 |
| POST | `/api/docker/volumes` | `docker:write` | 데이터 볼륨 생성 |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | 데이터 볼륨 삭제 |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | 데이터 볼륨 내보내기 |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | 데이터 볼륨에 데이터 가져오기 |
| GET | `/api/docker/compose/projects` | `docker:read` | Compose 프로젝트 목록 조회 |
| POST | `/api/docker/compose/projects` | `docker:write` | Compose 프로젝트 생성 |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Compose 프로젝트 시작 |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Compose 프로젝트 이미지 가져오기 |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Compose 프로젝트에 작업 수행 |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Compose 설정 파일 읽기 |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Compose 설정 파일 저장 |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | Compose 프로젝트 로그 보기 |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Compose 프로젝트 삭제 |
| GET | `/api/docker/info` | `docker:read` | Docker 엔진 정보 보기 |
| GET | `/api/docker/disk-usage` | `docker:read` | Docker 디스크 사용량 보기 |
| POST | `/api/docker/prune` | `docker:write` | 사용하지 않는 Docker 리소스 정리 |
| GET | `/api/docker/settings` | `docker:read` | Docker 모듈 설정 읽기 |
| PUT | `/api/docker/settings` | `docker:write` | Docker 모듈 설정 저장 |
| GET | `/api/docker/settings/secrets` | `docker:write` | 레지스트리 비밀번호 평문 보기(키는 `registry:<레지스트리 주소>`) |
| GET | `/api/docker/containers` | `docker:read` | 컨테이너 목록 조회 |
| POST | `/api/docker/containers` | `docker:write` | 컨테이너 생성 |
| POST | `/api/docker/containers/check-all` | `docker:write` | 모든 컨테이너 이미지 업데이트 확인 |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | 컨테이너 일괄 업그레이드 |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | 이미지 새 버전 여부 확인 |
| GET | `/api/docker/containers/{id}` | `docker:read` | 컨테이너 상세 정보 보기 |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | 컨테이너 환경 변수와 시작 명령을 평문으로 보기 |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | 컨테이너 삭제 |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | 컨테이너 설정을 수정하고 재생성 |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | 컨테이너 이름 변경 |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | 컨테이너를 이미지로 커밋 |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | 컨테이너 이미지 업데이트 여부 확인 |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | 컨테이너 이미지를 업그레이드하고 재생성 |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | 컨테이너에 작업 수행 |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | 컨테이너 로그 보기 |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | 컨테이너 리소스 사용량 보기 |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | 컨테이너 내부 프로세스 보기 |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | 컨테이너 내부 디렉터리 목록 조회 |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | 컨테이너 내부 파일 읽기 |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | 컨테이너 내부 파일 다운로드 |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | 컨테이너 내부 파일 쓰기 |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | 컨테이너 내부에 디렉터리 생성 |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | 컨테이너 내부 파일 이름 변경 |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | 컨테이너에 파일 업로드 |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | 컨테이너 내부 파일 삭제 |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | 컨테이너 내부 터미널 열기 (WebSocket) |

## WebDAV 서비스

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | 모듈 실행 로그 보기 |
| GET | `/api/webdav/logs/sources` | `webdav:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/webdav/logs/export` | `webdav:read` | 모듈 로그 내보내기 |
| GET | `/api/webdav/logs/context` | `webdav:read` | 모듈 로그의 전후 보기 |
| GET | `/api/webdav/logs/stats` | `webdav:read` | 모듈 로그 이상 개요 |
| GET | `/api/webdav/logs/debug` | `webdav:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/webdav/logs/debug` | `webdav:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/webdav/logs` | `webdav:write` | 모듈 실행 로그 비우기 |
| GET | `/api/webdav/settings` | `webdav:read` | WebDAV 설정 읽기 |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | 로컬 사용자 비밀번호 평문 보기 |
| GET | `/api/webdav/shared-users` | `webdav:read` | 파일 서비스 공유 사용자 조회 (이전 엔드포인트) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | 파일 서비스 공유 사용자 저장 (이전 엔드포인트) |
| PUT | `/api/webdav/settings` | `webdav:write` | WebDAV 설정 저장 |

## FTP 서비스

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | 모듈 실행 로그 보기 |
| GET | `/api/ftp/logs/sources` | `ftp:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/ftp/logs/export` | `ftp:read` | 모듈 로그 내보내기 |
| GET | `/api/ftp/logs/context` | `ftp:read` | 모듈 로그의 전후 보기 |
| GET | `/api/ftp/logs/stats` | `ftp:read` | 모듈 로그 이상 개요 |
| GET | `/api/ftp/logs/debug` | `ftp:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/ftp/logs/debug` | `ftp:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/ftp/logs` | `ftp:write` | 모듈 실행 로그 비우기 |
| GET | `/api/ftp/settings` | `ftp:read` | FTP 설정 읽기 |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | 로컬 사용자 비밀번호 평문 보기 |
| GET | `/api/ftp/shared-users` | `ftp:read` | 파일 서비스 공유 사용자 조회 (이전 엔드포인트) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | 파일 서비스 공유 사용자 저장 (이전 엔드포인트) |
| PUT | `/api/ftp/settings` | `ftp:write` | FTP 설정 저장 |

## SMB 서비스

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | 모듈 실행 로그 보기 |
| GET | `/api/smb/logs/sources` | `smb:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/smb/logs/export` | `smb:read` | 모듈 로그 내보내기 |
| GET | `/api/smb/logs/context` | `smb:read` | 모듈 로그의 전후 보기 |
| GET | `/api/smb/logs/stats` | `smb:read` | 모듈 로그 이상 개요 |
| GET | `/api/smb/logs/debug` | `smb:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/smb/logs/debug` | `smb:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/smb/logs/debug` | `smb:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/smb/logs` | `smb:write` | 모듈 실행 로그 비우기 |
| GET | `/api/smb/settings` | `smb:read` | SMB 설정 조회 |
| GET | `/api/smb/settings/secrets` | `smb:write` | 로컬 사용자 비밀번호 평문 보기 |
| GET | `/api/smb/shared-users` | `smb:read` | 파일 서비스 공유 사용자 조회 (이전 엔드포인트) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | 파일 서비스 공유 사용자 저장 (이전 엔드포인트) |
| PUT | `/api/smb/settings` | `smb:write` | SMB 설정 저장 |

## File Browser

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | 모듈 실행 로그 보기 |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | 모듈 로그 내보내기 |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | 모듈 로그의 전후 보기 |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | 모듈 로그 이상 개요 |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | 모듈 실행 로그 비우기 |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | File Browser 인스턴스 목록 조회 |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | File Browser 인스턴스 추가 |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | File Browser 인스턴스 복제 |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | File Browser 인스턴스 수정 |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | File Browser 인스턴스 삭제 |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | File Browser 인스턴스 사용 설정/해제 |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | File Browser 인스턴스 순서 변경 |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | File Browser 인스턴스 일괄 사용/사용 안 함 |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | File Browser 인스턴스 일괄 삭제 |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | File Browser 인스턴스 그룹 일괄 설정 |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | 비밀 값 평문 보기 |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | File Browser 인스턴스 다시 시작 |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | File Browser 프로그램 설정 조회 |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | File Browser 프로그램 설정 저장 |
| GET | `/api/filebrowser/install` | `filebrowser:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/filebrowser/install` | `filebrowser:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | 관리 프로그램 제거 |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | 저장된 이전 버전 삭제 |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | 모듈 기본 설정 복원 |

## 스토리지 마운트

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | 모듈 실행 로그 보기 |
| GET | `/api/storage/logs/sources` | `storage:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/storage/logs/export` | `storage:read` | 모듈 로그 내보내기 |
| GET | `/api/storage/logs/context` | `storage:read` | 모듈 로그의 전후 보기 |
| GET | `/api/storage/logs/stats` | `storage:read` | 모듈 로그 이상 개요 |
| GET | `/api/storage/logs/debug` | `storage:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/storage/logs/debug` | `storage:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/storage/logs/debug` | `storage:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/storage/logs` | `storage:write` | 모듈 실행 로그 비우기 |
| GET | `/api/storage/mounts` | `storage:read` | 스토리지 마운트 목록 조회 |
| POST | `/api/storage/mounts` | `storage:write` | 스토리지 마운트 추가 |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | 스토리지 마운트 복제 |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | 스토리지 마운트 수정 |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | 스토리지 마운트 삭제 |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | 스토리지 마운트 사용 설정/해제 |
| PUT | `/api/storage/mounts-order` | `storage:write` | 스토리지 마운트 순서 변경 |
| PUT | `/api/storage/mounts-enable` | `storage:write` | 스토리지 마운트 일괄 사용/사용 안 함 |
| POST | `/api/storage/mounts-delete` | `storage:write` | 스토리지 마운트 일괄 삭제 |
| PUT | `/api/storage/mounts-group` | `storage:write` | 스토리지 마운트 그룹 일괄 설정 |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | 비밀 값 평문 보기 |
| GET | `/api/storage/files/{key}/list` | `storage:write` | 스토리지 디렉터리 목록 조회 |
| GET | `/api/storage/files/{key}/download` | `storage:write` | 스토리지 파일 다운로드 |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | 스토리지에 파일 업로드 |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | 스토리지 디렉터리 생성 |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | 스토리지 파일 이름 변경 또는 이동 |
| DELETE | `/api/storage/files/{key}` | `storage:write` | 스토리지 파일 삭제 |

## rclone 마운트

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | 모듈 실행 로그 보기 |
| GET | `/api/rclone/logs/sources` | `rclone:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/rclone/logs/export` | `rclone:read` | 모듈 로그 내보내기 |
| GET | `/api/rclone/logs/context` | `rclone:read` | 모듈 로그의 전후 보기 |
| GET | `/api/rclone/logs/stats` | `rclone:read` | 모듈 로그 이상 개요 |
| GET | `/api/rclone/logs/debug` | `rclone:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/rclone/logs/debug` | `rclone:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/rclone/logs` | `rclone:write` | 모듈 실행 로그 비우기 |
| GET | `/api/rclone/mounts` | `rclone:read` | 항목 목록 조회 |
| POST | `/api/rclone/mounts` | `rclone:write` | 항목 추가 |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | 항목 복제 |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | 항목 수정 |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | 항목 삭제 |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | 항목 사용 설정/해제 |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | 항목 순서 변경 |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | 항목 일괄 사용/사용 안 함 |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | 항목 일괄 삭제 |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | 항목 그룹 일괄 설정 |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | 비밀 값 평문 보기 |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | rclone 마운트 지점 재시작 |
| GET | `/api/rclone/settings` | `rclone:read` | rclone 프로그램 설정 읽기 |
| PUT | `/api/rclone/settings` | `rclone:write` | rclone 프로그램 설정 저장 |
| GET | `/api/rclone/install` | `rclone:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/rclone/install` | `rclone:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/rclone/install/check` | `rclone:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/rclone/install/rollback` | `rclone:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/rclone/install` | `rclone:write` | 관리 프로그램 제거 |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | 저장된 이전 버전 삭제 |
| POST | `/api/rclone/reset` | `rclone:write` | 모듈 기본 설정 복원 |

## 알림 센터

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | 모듈 실행 로그 보기 |
| GET | `/api/notify/logs/sources` | `notify:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/notify/logs/export` | `notify:read` | 모듈 로그 내보내기 |
| GET | `/api/notify/logs/context` | `notify:read` | 모듈 로그의 전후 보기 |
| GET | `/api/notify/logs/stats` | `notify:read` | 모듈 로그 이상 개요 |
| GET | `/api/notify/logs/debug` | `notify:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/notify/logs/debug` | `notify:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/notify/logs/debug` | `notify:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/notify/logs` | `notify:write` | 모듈 실행 로그 비우기 |
| GET | `/api/notify/channels` | `notify:read` | 알림 채널 목록 조회 |
| POST | `/api/notify/channels` | `notify:write` | 알림 채널 추가 |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | 알림 채널 복제 |
| PUT | `/api/notify/channels/{key}` | `notify:write` | 알림 채널 수정 |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | 알림 채널 삭제 |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | 알림 채널 사용 설정/해제 |
| PUT | `/api/notify/channels-order` | `notify:write` | 알림 채널 순서 변경 |
| PUT | `/api/notify/channels-enable` | `notify:write` | 알림 채널 일괄 사용/사용 안 함 |
| POST | `/api/notify/channels-delete` | `notify:write` | 알림 채널 일괄 삭제 |
| PUT | `/api/notify/channels-group` | `notify:write` | 알림 채널 그룹 일괄 설정 |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | 비밀 값 평문 보기 |
| GET | `/api/notify/rules` | `notify:read` | 알림 규칙 목록 조회 |
| POST | `/api/notify/rules` | `notify:write` | 알림 규칙 추가 |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | 알림 규칙 복제 |
| PUT | `/api/notify/rules/{key}` | `notify:write` | 알림 규칙 수정 |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | 알림 규칙 삭제 |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | 알림 규칙 사용 설정/해제 |
| PUT | `/api/notify/rules-order` | `notify:write` | 알림 규칙 순서 변경 |
| PUT | `/api/notify/rules-enable` | `notify:write` | 알림 규칙 일괄 사용/사용 안 함 |
| POST | `/api/notify/rules-delete` | `notify:write` | 알림 규칙 일괄 삭제 |
| PUT | `/api/notify/rules-group` | `notify:write` | 알림 규칙 그룹 일괄 설정 |
| GET | `/api/notify/settings` | `notify:read` | 알림 설정 조회 |
| PUT | `/api/notify/settings` | `notify:write` | 알림 설정 저장 |
| GET | `/api/notify/event-types` | `notify:read` | 구독 가능한 이벤트 유형 |
| GET | `/api/notify/history` | `notify:read` | 최근 전달 기록 |
| POST | `/api/notify/channels/{key}/test` | 로그인 세션 전용 | 채널로 테스트 알림 전송 |
| POST | `/api/notify/channels/test-webhook` | 로그인 세션 전용 | (저장 전이어도 되는) Webhook 채널 설정으로 테스트 알림을 한 번 보내고 변수 값, 렌더링된 요청과 응답을 반환 |
| GET | `/api/notify/pending` | `notify:read` | 재전송 대기 알림 |
| DELETE | `/api/notify/pending` | `notify:write` | 재전송 대기 알림 비우기 |

## ntfy

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | 모듈 실행 로그 보기 |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | 모듈 로그 내보내기 |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | 모듈 로그의 전후 보기 |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | 모듈 로그 이상 개요 |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | 모듈 실행 로그 비우기 |
| GET | `/api/ntfy/server` | `ntfy:read` | ntfy 서버 설정과 실행 상태 조회 |
| PUT | `/api/ntfy/server` | `ntfy:write` | ntfy 서버 설정을 저장하고 필요에 따라 시작·중지 |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | 관리자 비밀번호와 액세스 토큰 평문 보기 |
| POST | `/api/ntfy/restart` | `ntfy:write` | ntfy 서버 재시작 |
| GET | `/api/ntfy/settings` | `ntfy:read` | ntfy 프로그램 설정 조회 |
| PUT | `/api/ntfy/settings` | `ntfy:write` | ntfy 프로그램 설정 저장 |
| GET | `/api/ntfy/install` | `ntfy:read` | 관리 프로그램의 설치 정보와 진행 상태 보기 |
| POST | `/api/ntfy/install` | `ntfy:write` | 관리 프로그램 온라인 설치 또는 업데이트 |
| POST | `/api/ntfy/install/check` | `ntfy:write` | 관리 프로그램 업데이트 확인 |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | 저장된 이전 버전으로 전환 |
| DELETE | `/api/ntfy/install` | `ntfy:write` | 관리 프로그램 제거 |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | 저장된 이전 버전 삭제 |
| POST | `/api/ntfy/reset` | `ntfy:write` | 모듈 기본 설정 복원 |

## 성능 모니터링

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | 모듈 실행 로그 보기 |
| GET | `/api/perf/logs/sources` | `perf:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/perf/logs/export` | `perf:read` | 모듈 로그 내보내기 |
| GET | `/api/perf/logs/context` | `perf:read` | 모듈 로그의 전후 보기 |
| GET | `/api/perf/logs/stats` | `perf:read` | 모듈 로그 이상 개요 |
| GET | `/api/perf/logs/debug` | `perf:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/perf/logs/debug` | `perf:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/perf/logs/debug` | `perf:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/perf/logs` | `perf:write` | 모듈 실행 로그 비우기 |
| GET | `/api/perf/rules` | `perf:read` | 성능 경보 규칙 목록 조회 |
| POST | `/api/perf/rules` | `perf:write` | 성능 경보 규칙 추가 |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | 성능 경보 규칙 복제 |
| PUT | `/api/perf/rules/{key}` | `perf:write` | 성능 경보 규칙 수정 |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | 성능 경보 규칙 삭제 |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | 성능 경보 규칙 사용 설정/해제 |
| PUT | `/api/perf/rules-order` | `perf:write` | 성능 경보 규칙 순서 변경 |
| PUT | `/api/perf/rules-enable` | `perf:write` | 성능 경보 규칙 일괄 사용/사용 안 함 |
| POST | `/api/perf/rules-delete` | `perf:write` | 성능 경보 규칙 일괄 삭제 |
| PUT | `/api/perf/rules-group` | `perf:write` | 성능 경보 규칙 그룹 일괄 설정 |
| GET | `/api/perf/metrics` | `perf:read` | 경보에 쓸 수 있는 지표 |
| GET | `/api/perf/overview` | `perf:read` | 호스트와 프로세스 기록(?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | 사이트별 최근 약 60초 지표 |
| GET | `/api/perf/alerts` | `perf:read` | 진행 중인 경보(대기 중과 경보 중) |
| GET | `/api/perf/processes` | `perf:read` | 관리 프로세스(frpc, tailscaled 등)의 현재 및 최근 약 60초 리소스 사용량 |

## 가용성 모니터링

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | 모듈 실행 로그 보기 |
| GET | `/api/uptime/logs/sources` | `uptime:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/uptime/logs/export` | `uptime:read` | 모듈 로그 내보내기 |
| GET | `/api/uptime/logs/context` | `uptime:read` | 모듈 로그의 전후 보기 |
| GET | `/api/uptime/logs/stats` | `uptime:read` | 모듈 로그 이상 개요 |
| GET | `/api/uptime/logs/debug` | `uptime:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/uptime/logs/debug` | `uptime:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/uptime/logs` | `uptime:write` | 모듈 실행 로그 비우기 |
| GET | `/api/uptime/monitors` | `uptime:read` | 가용성 모니터링 대상 목록 조회 |
| POST | `/api/uptime/monitors` | 로그인 세션 전용 | 가용성 모니터링 대상 추가 |
| POST | `/api/uptime/monitors/{key}/copy` | 로그인 세션 전용 | 가용성 모니터링 대상 복제 |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | 가용성 모니터링 대상 수정 |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | 가용성 모니터링 대상 삭제 |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | 가용성 모니터링 대상 사용 설정/해제 |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | 가용성 모니터링 대상 순서 변경 |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | 가용성 모니터링 대상 일괄 사용/사용 안 함 |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | 가용성 모니터링 대상 일괄 삭제 |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | 가용성 모니터링 대상 그룹 일괄 설정 |
| GET | `/api/uptime/windows` | `uptime:read` | 점검 시간대 목록 조회 |
| POST | `/api/uptime/windows` | `uptime:write` | 점검 시간대 추가 |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | 점검 시간대 복제 |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | 점검 시간대 수정 |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | 점검 시간대 삭제 |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | 점검 시간대 사용 설정/해제 |
| PUT | `/api/uptime/windows-order` | `uptime:write` | 점검 시간대 순서 변경 |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | 점검 시간대 일괄 사용/사용 안 함 |
| POST | `/api/uptime/windows-delete` | `uptime:write` | 점검 시간대 일괄 삭제 |
| GET | `/api/uptime/settings` | `uptime:read` | 가용성 모니터링 설정 읽기 |
| PUT | `/api/uptime/settings` | `uptime:write` | 가용성 모니터링 설정 저장 |
| GET | `/api/uptime/status` | `uptime:read` | 가용성 모니터링 전체 상태 |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | 모니터링의 샘플 기록 |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | 지금 한 번 확인 |
| GET | `/api/uptime/incidents` | `uptime:read` | 최근 장애 및 복구 기록 |
| POST | `/api/uptime/test` | `uptime:write` | 저장하지 않은 설정으로 한 번 테스트 |

## 네트워크 진단

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | 모듈 실행 로그 보기 |
| GET | `/api/nettools/logs/sources` | `nettools:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/nettools/logs/export` | `nettools:read` | 모듈 로그 내보내기 |
| GET | `/api/nettools/logs/context` | `nettools:read` | 모듈 로그의 전후 보기 |
| GET | `/api/nettools/logs/stats` | `nettools:read` | 모듈 로그 이상 개요 |
| GET | `/api/nettools/logs/debug` | `nettools:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/nettools/logs/debug` | `nettools:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/nettools/logs` | `nettools:write` | 모듈 실행 로그 비우기 |
| POST | `/api/nettools/run` | `nettools:write` | 진단 도구를 실행하고 작업을 반환합니다 (tool: ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | 최근 진단 작업 |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | 작업 상세 및 출력 |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | 실행 중인 작업을 취소하거나 종료된 작업을 삭제 |
| GET | `/api/nettools/settings` | `nettools:read` | 진단 설정 |
| PUT | `/api/nettools/settings` | `nettools:write` | 탐지 금지 목록 수정 |
| GET | `/api/nettools/networks` | `nettools:read` | 이 장치에서 LAN 스캔에 사용할 수 있는 네트워크 대역 |

## 설정 백업

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | 모듈 실행 로그 보기 |
| GET | `/api/backup/logs/sources` | `backup:read` | 모듈 로그의 모든 소스 목록 |
| GET | `/api/backup/logs/export` | `backup:read` | 모듈 로그 내보내기 |
| GET | `/api/backup/logs/context` | `backup:read` | 모듈 로그의 전후 보기 |
| GET | `/api/backup/logs/stats` | `backup:read` | 모듈 로그 이상 개요 |
| GET | `/api/backup/logs/debug` | `backup:read` | 모듈 로그의 임시 디버그 상태 조회 |
| POST | `/api/backup/logs/debug` | `backup:write` | 모듈 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/backup/logs/debug` | `backup:write` | 모듈 로그의 임시 디버그 종료 |
| DELETE | `/api/backup/logs` | `backup:write` | 모듈 실행 로그 비우기 |
| GET | `/api/backup/targets` | `backup:read` | 백업 대상 목록 조회 |
| POST | `/api/backup/targets` | `backup:write` | 백업 대상 추가 |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | 백업 대상 복제 |
| PUT | `/api/backup/targets/{key}` | `backup:write` | 백업 대상 수정 |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | 백업 대상 삭제 |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | 백업 대상 사용 설정/해제 |
| PUT | `/api/backup/targets-order` | `backup:write` | 백업 대상 순서 변경 |
| PUT | `/api/backup/targets-enable` | `backup:write` | 백업 대상 일괄 사용/사용 안 함 |
| POST | `/api/backup/targets-delete` | `backup:write` | 백업 대상 일괄 삭제 |
| GET | `/api/backup/settings` | `backup:read` | 백업 설정 |
| PUT | `/api/backup/settings` | `backup:write` | 백업 설정 수정 (암호에 자리 표시자를 전달하면 기존 값 유지) |
| GET | `/api/backup/secrets` | 로그인 세션 전용 | 비밀 값 평문 보기 |
| POST | `/api/backup/run` | `backup:write` | 지금 백업 실행 |
| GET | `/api/backup/status` | `backup:read` | 최근 백업 결과와 다음 실행 시간 |
| GET | `/api/backup/mounts` | `backup:read` | 백업 대상으로 사용할 수 있는 스토리지 마운트 지점 |
| GET | `/api/backup/mail-channels` | `backup:read` | 백업 대상으로 쓸 수 있는 이메일 채널(알림 센터) |
| GET | `/api/backup/local` | 로그인 세션 전용 | 로컬 백업 파일 목록 |
| GET | `/api/backup/local/{name}` | 로그인 세션 전용 | 로컬 백업 파일 다운로드 |

## DNS 공급자 자격 증명

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | DNS 공급자 자격 증명 목록 가져오기 |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | DNS 공급자 자격 증명 추가 |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | DNS 공급자 자격 증명 복제 |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | DNS 공급자 자격 증명 수정 |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | DNS 공급자 자격 증명 삭제 |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | DNS 공급자 자격 증명 사용 설정/해제 |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | DNS 공급자 자격 증명 순서 변경 |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | DNS 공급자 자격 증명 일괄 사용/사용 안 함 |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | DNS 공급자 자격 증명 일괄 삭제 |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | 비밀 값 평문 보기 |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | DNS 공급자 목록 가져오기 |

## 파일 서비스 공유 사용자

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | 파일 서비스 공유 사용자 조회 |
| PUT | `/api/fileusers` | `fileusers:write` | 파일 서비스 공유 사용자 저장 |
| GET | `/api/fileusers/secrets` | `fileusers:write` | 공유 사용자 비밀번호 평문 보기 |

## 시스템

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/health` | 로그인 없음 | 헬스 체크 |
| GET | `/api/session` | 유효한 모든 토큰 | 현재 인증된 ID 보기 |
| GET | `/api/status` | `status:read` | 시스템 및 각 모듈 상태 보기 |
| PUT | `/api/system/server-name` | 로그인 세션 전용 | 서버 이름 설정 |
| GET | `/api/system/security` | `system:read` | 관리 화면 보안 점수 확인 |
| PUT | `/api/system/security/ack` | 로그인 세션 전용 | 보안 강화 알림 무시 또는 복원 |
| GET | `/api/logs` | `logs:read` | 시스템 로그 보기 |
| GET | `/api/logs/sources` | `logs:read` | 시스템 로그의 모든 소스 목록 |
| GET | `/api/logs/export` | `logs:read` | 시스템 로그 내보내기 |
| GET | `/api/logs/context` | `logs:read` | 시스템 로그의 전후 보기 |
| GET | `/api/logs/multi` | `logs:read` | 여러 모듈의 실행 로그 조회 |
| GET | `/api/logs/multi/export` | `logs:read` | 모듈 간 실행 로그 내보내기 |
| GET | `/api/logs/stats` | `logs:read` | 시스템 로그 이상 개요 |
| GET | `/api/logs/storage` | `logs:read` | 실행 로그의 저장 상태 조회 |
| GET | `/api/logs/debug` | `logs:read` | 시스템 로그의 임시 디버그 상태 조회 |
| POST | `/api/logs/debug` | `logs:write` | 시스템 로그의 디버그 수준을 임시로 켜기 |
| DELETE | `/api/logs/debug` | `logs:write` | 시스템 로그의 임시 디버그 종료 |
| POST | `/api/logs/redact` | `logs:read` | 로그 조각 마스킹 |
| GET | `/api/logs/timeline` | `logs:read` | 장애 타임라인 조회 |
| GET | `/api/logs/timeline/objects` | `logs:read` | 장애 타임라인에서 선택할 수 있는 객체 나열 |
| GET | `/api/instances` | `instances:read` | 인스턴스 즐겨찾기 읽기 |
| PUT | `/api/instances` | `instances:write` | 인스턴스 즐겨찾기 저장 |
| GET | `/api/instances/status` | `instances:read` | 연결된 인스턴스의 상태 요약 |
| PUT | `/api/instances/{key}/binding` | 로그인 세션 전용 | 인스턴스에 읽기 전용 토큰 연결 |
| DELETE | `/api/instances/{key}/binding` | 로그인 세션 전용 | 인스턴스 연결 해제 |
| GET | `/api/system/settings` | 로그인 세션 전용 | 전역 설정 읽기 |
| PUT | `/api/system/settings` | 로그인 세션 전용 | 전역 설정 저장 |
| GET | `/api/system/settings/secrets` | 로그인 세션 전용 | 서드파티 로그인 Client Secret 평문 보기 |
| POST | `/api/system/settings/syslog-test` | 로그인 세션 전용 | syslog 테스트 로그 전송 |
| GET | `/api/system/info` | `status:read` | 시스템 정보 보기 |
| GET | `/api/system/storage` | `system:read` | 저장소 사용량 보기 |
| GET | `/api/system/nettraffic` | `status:read` | NIC 트래픽 통계 조회 |
| DELETE | `/api/system/nettraffic` | 로그인 세션 전용 | NIC 트래픽 통계 비우기 |
| GET | `/api/system/update` | `status:read` | 새 버전과 보안 공지 확인 |
| GET | `/api/system/update/state` | `status:read` | 마지막 업데이트 확인 결과 보기 |
| POST | `/api/system/upgrade` | 로그인 세션 전용 | 최신 버전으로 온라인 업그레이드 |
| GET | `/api/system/upgrade/status` | 로그인 세션 전용 | 온라인 업그레이드 진행 상황 보기 |
| POST | `/api/system/upgrade/cancel` | 로그인 세션 전용 | 온라인 업그레이드 취소 |
| POST | `/api/system/upgrade/upload` | 로그인 세션 전용 | 업로드한 패키지로 업그레이드 |
| GET | `/api/system/backup` | 로그인 세션 전용 | 설정 백업 다운로드 |
| GET | `/api/system/diagnostics` | 로그인 세션 전용 | 마스킹된 진단 패키지 내보내기 |
| GET | `/api/audit` | 로그인 세션 전용 | 작업 감사 로그 조회 |
| GET | `/api/metrics` | `metrics:read` | Prometheus 전역 지표 |
| GET | `/api/history` | 로그인 세션 전용 | 설정 기록 버전 목록 조회 |
| GET | `/api/history/{name}/{id}/diff` | 로그인 세션 전용 | 기록 버전과 현재 설정 비교 |
| GET | `/api/history/{name}/{id}/changes` | 로그인 세션 전용 | 과거 버전으로 롤백할 때의 개체 단위 변경 |
| POST | `/api/history/{name}/{id}/restore` | 로그인 세션 전용 | 설정을 기록 버전으로 롤백 |
| POST | `/api/system/restore` | 로그인 세션 전용 | 백업에서 설정 복원 |
| POST | `/api/system/restore/check` | 로그인 세션 전용 | 복원 사전 점검 |
| POST | `/api/system/restart` | 로그인 세션 전용 | Gately 재시작 |
| GET | `/api/system/confirm` | 로그인 세션 전용 | 확인 대기 중인 설정 변경 보기 |
| GET | `/api/system/confirm/connect` | 로그인 세션 전용 | 설정 변경 확인 |
| POST | `/api/system/confirm/rollback` | 로그인 세션 전용 | 확인 대기 중인 설정 변경을 지금 롤백 |
| POST | `/api/system/changeset/begin` | 로그인 세션 전용 | 일괄 변경 시작 |
| POST | `/api/system/changeset/check` | 로그인 세션 전용 | 일괄 변경을 정상적으로 적용할 수 있는지 확인 |
| POST | `/api/system/changeset/apply` | 로그인 세션 전용 | 일괄 변경 모두 적용 |
| POST | `/api/system/changeset/discard` | 로그인 세션 전용 | 일괄 변경 취소 |
| GET | `/api/system/access-path` | 로그인 세션 전용 | 현재 접속 경로 보기 |
| GET | `/api/system/refs/{kind}/{key}` | 로그인 세션 전용 | 개체의 참조 및 변경 영향 보기 |
| POST | `/api/system/access-path/check` | 로그인 세션 전용 | 변경이 현재 접속 경로에 영향을 주는지 확인 |
| POST | `/api/system/selfcheck` | 로그인 세션 전용 | 네트워크 및 설정 자가 점검 |
| PUT | `/api/system/selfcheck/ignore` | 로그인 세션 전용 | 자가 점검 항목 무시 또는 복원 |
| GET | `/api/system/public-ip` | `status:read` | 공인 IP 주소 보기 |
| POST | `/api/system/public-ip` | 로그인 세션 전용 | 공인 IP 주소 조회 |
| GET | `/api/system/onboarding` | 로그인 세션 전용 | 첫 실행 안내 상태 |
| POST | `/api/system/onboarding/dismiss` | 로그인 세션 전용 | 첫 실행 안내 완료 또는 닫기 |
| POST | `/api/system/onboarding/scenes` | 로그인 세션 전용 | 고른 용도 기록 |
| POST | `/api/system/onboarding/done` | 로그인 세션 전용 | 「시작하기」 체크리스트 항목을 완료로 표시 |
| POST | `/api/system/probe` | 로그인 세션 전용 | 백엔드 주소에 연결할 수 있는지 시험 |
| GET | `/api/geoip/lookup` | 유효한 모든 토큰 | IP 주소 위치 일괄 조회 |
| GET | `/api/openapi.json` | 유효한 모든 토큰 | 이 API의 OpenAPI 설명 가져오기 |

## 설정 가져오기

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Lucky 설정 가져오기 |

## API 토큰

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| GET | `/api/tokens` | 로그인 세션 전용 | API 토큰 목록 조회 |
| GET | `/api/tokens/scopes` | 로그인 세션 전용 | 권한을 부여할 수 있는 권한 영역 목록 조회 |
| POST | `/api/tokens` | 로그인 세션 전용 | API 토큰 생성 |
| PUT | `/api/tokens/order` | 로그인 세션 전용 | API 토큰 순서 조정 |
| PUT | `/api/tokens/group` | 로그인 세션 전용 | 여러 API 토큰의 그룹 일괄 설정 |
| PUT | `/api/tokens/{id}` | 로그인 세션 전용 | API 토큰의 이름, 그룹, 권한, 만료 시간, 사용 여부 수정 |
| POST | `/api/tokens/{id}/regenerate` | 로그인 세션 전용 | 토큰 평문 재생성 |
| DELETE | `/api/tokens/{id}` | 로그인 세션 전용 | API 토큰 삭제 |

## 계정

| 메서드 | 경로 | 필요 권한 | 설명 |
| --- | --- | --- | --- |
| PUT | `/api/account` | 로그인 세션 전용 | 관리자 사용자 이름과 비밀번호 수정 |
| POST | `/api/account/sessions/revoke` | 로그인 세션 전용 | 모든 기기에서 로그아웃 |
| PUT | `/api/account/ui-language` | 로그인 세션 전용 | 관리 화면 언어 기록 |
| GET | `/api/account/ui-theme` | 로그인 세션 전용 | 관리 화면 테마 설정 조회 |
| PUT | `/api/account/ui-theme` | 로그인 세션 전용 | 관리 화면 테마 설정 저장 |
| POST | `/api/account/password-check` | 로그인 세션 전용 | 비밀번호 강도 사전 점검 |
| GET | `/api/account/password-login` | 로그인 세션 전용 | 비밀번호 로그인이 꺼져 있는지 확인 |
| PUT | `/api/account/password-login` | 로그인 세션 전용 | 관리자 비밀번호 로그인 끄기 또는 켜기 |
| GET | `/api/account/passkeys` | 로그인 세션 전용 | 등록된 Passkey 목록 조회 |
| POST | `/api/account/passkeys/begin` | 로그인 세션 전용 | Passkey 등록 시작 |
| POST | `/api/account/passkeys` | 로그인 세션 전용 | Passkey 등록 완료 |
| DELETE | `/api/account/passkeys/{id}` | 로그인 세션 전용 | Passkey 삭제 |
| GET | `/api/account/users` | 로그인 세션 전용 | 읽기 전용 계정 목록 조회 |
| POST | `/api/account/users` | 로그인 세션 전용 | 읽기 전용 계정 생성 |
| PUT | `/api/account/users/{name}` | 로그인 세션 전용 | 읽기 전용 계정 비밀번호 재설정 |
| DELETE | `/api/account/users/{name}` | 로그인 세션 전용 | 읽기 전용 계정 삭제 |
| GET | `/api/account/totp` | 로그인 세션 전용 | 2단계 인증 상태 보기 |
| POST | `/api/account/totp/setup` | 로그인 세션 전용 | 2단계 인증 키 생성 |
| POST | `/api/account/totp/enable` | 로그인 세션 전용 | 2단계 인증 켜기 |
| POST | `/api/account/totp/disable` | 로그인 세션 전용 | 2단계 인증 끄기 |

## 데이터 구조

### app.healthResp

| 필드 | 타입 |
| --- | --- |
| `status` | string |

### backup.LocalFile

| 필드 | 타입 |
| --- | --- |
| `modTime` | 시간 (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| 필드 | 타입 |
| --- | --- |
| `lastRun` | 시간 (RFC 3339) |
| `manual` | boolean |
| `nextRun` | 시간 (RFC 3339) |
| `results` | Array of `backup.Result` |
| `running` | boolean |

### backup.Target

| 필드 | 타입 |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| 필드 | 타입 |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| 필드 | 타입 |
| --- | --- |
| `count` | integer |
| `created` | 시간 (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | 시간 (RFC 3339) |

### cloudflared.Tunnel

| 필드 | 타입 |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| 필드 | 타입 |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| 필드 | 타입 |
| --- | --- |
| `keys` | Array of string |

### crud.batchEnableRequest

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `keys` | Array of string |

### crud.enableRequest

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| 필드 | 타입 |
| --- | --- |
| `group` | string |
| `keys` | Array of string |

### crud.orderRequest

| 필드 | 타입 |
| --- | --- |
| `keys` | Array of string |

### ddns.Record

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| 필드 | 타입 |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| 필드 | 타입 |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Array of `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| 필드 | 타입 |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| 필드 | 타입 |
| --- | --- |
| `records` | Array of `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| 필드 | 타입 |
| --- | --- |
| `records` | Array of string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| 필드 | 타입 |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| 필드 | 타입 |
| --- | --- |
| `extra` | Map of string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Array of `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| 필드 | 타입 |
| --- | --- |
| `docUrl` | string |
| `extra` | Array of `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| 필드 | 타입 |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| 필드 | 타입 |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| 필드 | 타입 |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| 필드 | 타입 |
| --- | --- |
| `ip` | string |
| `listeners` | Array of string |
| `name` | string |
| `nat` | string |
| `publicIps` | Array of string |

### easytier.Settings

| 필드 | 타입 |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| 필드 | 타입 |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| 필드 | 타입 |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Array of `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| 필드 | 타입 |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| 필드 | 타입 |
| --- | --- |
| `accessUrls` | Array of string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Array of `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| 필드 | 타입 |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| 필드 | 타입 |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| 필드 | 타입 |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| 필드 | 타입 |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| 필드 | 타입 |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| 필드 | 타입 |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `proxies` | Array of `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| 필드 | 타입 |
| --- | --- |
| `count` | integer |
| `first` | 시간 (RFC 3339) |
| `ip` | string |
| `last` | 시간 (RFC 3339) |

### frp.ImportRequest

| 필드 | 타입 |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| 필드 | 타입 |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Array of `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Array of string |

### frp.Proxy

| 필드 | 타입 |
| --- | --- |
| `client` | string |
| `customDomains` | Array of string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| 필드 | 타입 |
| --- | --- |
| `last` | 시간 (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Array of integer |
| `recent` | integer |
| `sources` | Array of `frp.ConnSource` |
| `total` | integer |

### frp.Server

| 필드 | 타입 |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| 필드 | 타입 |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| 필드 | 타입 |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Array of string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| 필드 | 타입 |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| 필드 | 타입 |
| --- | --- |
| `clientList` | Array of `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Array of `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| 필드 | 타입 |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| 필드 | 타입 |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| 필드 | 타입 |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| 필드 | 타입 |
| --- | --- |
| `clients` | Map of `frp.ClientStatus` |
| `servers` | Map of `frp.ServerSummary` |

### geoip.ASNResult

| 필드 | 타입 |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| 필드 | 타입 |
| --- | --- |
| `buildTime` | 시간 (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| 필드 | 타입 |
| --- | --- |
| `addresses` | Array of string |
| `error` | string |
| `host` | string |
| `updatedAt` | 시간 (RFC 3339) |

### guard.BanView

| 필드 | 타입 |
| --- | --- |
| `count` | integer |
| `created` | 시간 (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | 시간 (RFC 3339) |

### guard.FirewallStatus

| 필드 | 타입 |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | 시간 (RFC 3339) |
| `dropped` | Map of integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Map of integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Array of integer |
| `version` | string |

### guard.Jail

| 필드 | 타입 |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| 필드 | 타입 |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| 필드 | 타입 |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| 필드 | 타입 |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Array of string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| 필드 | 타입 |
| --- | --- |
| `allowHosts` | Array of `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Array of integer |

### guard.TestResult

| 필드 | 타입 |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| 필드 | 타입 |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| 필드 | 타입 |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| 필드 | 타입 |
| --- | --- |
| `missingStunRules` | Array of string |
| `script` | `script.Trial` |
| `vars` | Array of `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| 필드 | 타입 |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| 필드 | 타입 |
| --- | --- |
| `address` | string |
| `addrs` | Array of string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| 필드 | 타입 |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Array of string |

### knock.Counters

| 필드 | 타입 |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| 필드 | 타입 |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | 시간 (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Array of string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| 필드 | 타입 |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Array of string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | 시간 (RFC 3339) |
| `user` | string |

### knock.Identity

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Array of `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Array of string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| 필드 | 타입 |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Array of string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| 필드 | 타입 |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Array of `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | 시간 (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| 필드 | 타입 |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| 필드 | 타입 |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| 필드 | 타입 |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| 필드 | 타입 |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Array of string |
| `lastSeen` | 시간 (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Array of string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| 필드 | 타입 |
| --- | --- |
| `fqdn` | string |
| `ips` | Array of string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| 필드 | 타입 |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| 필드 | 타입 |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| 필드 | 타입 |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Array of `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| 필드 | 타입 |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| 필드 | 타입 |
| --- | --- |
| `deny` | Array of string |

### nettools.Task

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `finished` | 시간 (RFC 3339) |
| `id` | string |
| `lines` | Array of string |
| `result` | 모두 |
| `started` | 시간 (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| 필드 | 타입 |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| 필드 | 타입 |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | 시간 (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| 필드 | 타입 |
| --- | --- |
| `channels` | Array of string |
| `enable` | boolean |
| `events` | Array of string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| 필드 | 타입 |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| 필드 | 타입 |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | 시간 (RFC 3339) |
| `queued` | 시간 (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| 필드 | 타입 |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| 필드 | 타입 |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| 필드 | 타입 |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| 필드 | 타입 |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| 필드 | 타입 |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Array of `perf.Point` |
| `step` | integer |

### perf.Point

| 필드 | 타입 |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| 필드 | 타입 |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| 필드 | 타입 |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Array of `perf.ProcSample` |
| `since` | 시간 (RFC 3339) |
| `threads` | integer |

### perf.Rule

| 필드 | 타입 |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Array of string |
| `threshold` | number |

### perf.SiteView

| 필드 | 타입 |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Array of `perf.UpstreamView` |

### perf.UpstreamView

| 필드 | 타입 |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| 필드 | 타입 |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Array of string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Array of string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | 시간 (RFC 3339) |

### protoroute.HeaderMatch

| 필드 | 타입 |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| 필드 | 타입 |
| --- | --- |
| `alpn` | Array of string |
| `disabled` | boolean |
| `domains` | Array of string |
| `headers` | Array of `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Array of string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| 필드 | 타입 |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Array of string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Array of `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Array of string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| 필드 | 타입 |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| 필드 | 타입 |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| 필드 | 타입 |
| --- | --- |
| `at` | 시간 (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Array of `sitediag.Evidence` |
| `id` | string |
| `links` | Array of `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| 필드 | 타입 |
| --- | --- |
| `code` | string |
| `params` | Map of string |
| `status` | string |

### sitediag.External

| 필드 | 타입 |
| --- | --- |
| `configured` | boolean |
| `evidence` | Array of `sitediag.Evidence` |

### sitediag.Link

| 필드 | 타입 |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| 필드 | 타입 |
| --- | --- |
| `checks` | Array of `sitediag.Check` |
| `domain` | string |
| `domains` | Array of string |
| `external` | `sitediag.External` |
| `finishedAt` | 시간 (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | 시간 (RFC 3339) |
| `status` | string |
| `trust` | Array of string |
| `vantage` | string |

### ssl.ACMEConfig

| 필드 | 타입 |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Array of string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Array of string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| 필드 | 타입 |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Array of `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | 시간 (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| 필드 | 타입 |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Array of string |
| `deployedAt` | 시간 (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| 필드 | 타입 |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| 필드 | 타입 |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| 필드 | 타입 |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| 필드 | 타입 |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| 필드 | 타입 |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `keepAliveServers` | Array of string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Array of string |
| `stunTimeout` | integer |
| `targetAddresses` | Array of string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| 필드 | 타입 |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Array of string |
| `advertiseTags` | Array of string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Array of string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Map of `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Array of string |
| `serves` | Array of `tailscale.ServeRule` |
| `services` | Array of `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| 필드 | 타입 |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Array of string |
| `lastSeen` | 시간 (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Array of string |
| `rxBytes` | integer |
| `tags` | Array of string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| 필드 | 타입 |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| 필드 | 타입 |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| 필드 | 타입 |
| --- | --- |
| `applied` | Array of `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Array of `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Array of `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Array of string |

### tailscale.ServiceEndpoint

| 필드 | 타입 |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| 필드 | 타입 |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| 필드 | 타입 |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Array of `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Array of string |
| `id` | string |
| `ips` | Array of string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Array of string |

### tailscale.ServicesView

| 필드 | 타입 |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Array of string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Array of `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Array of `tailscale.ServiceView` |
| `tagSuggestions` | Array of string |
| `tagged` | boolean |

### tailscale.Settings

| 필드 | 타입 |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| 필드 | 타입 |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| 필드 | 타입 |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Array of string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Array of `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| 필드 | 타입 |
| --- | --- |
| `id` | string |
| `tags` | Array of string |

### thirdauth.Provider

| 필드 | 타입 |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| 필드 | 타입 |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | 시간 (RFC 3339) |

### uptime.Monitor

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| 필드 | 타입 |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| 필드 | 타입 |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | 시간 (RFC 3339) |

### uptime.SamplesResp

| 필드 | 타입 |
| --- | --- |
| `samples` | Array of `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| 필드 | 타입 |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| 필드 | 타입 |
| --- | --- |
| `activeWindows` | Array of string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| 필드 | 타입 |
| --- | --- |
| `days` | Array of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Array of string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| 필드 | 타입 |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Array of `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| 필드 | 타입 |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| 필드 | 타입 |
| --- | --- |
| `createdAt` | 시간 (RFC 3339) |
| `id` | string |
| `lastUsed` | 시간 (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| 필드 | 타입 |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Array of string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Array of string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| 필드 | 타입 |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Array of string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| 필드 | 타입 |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Array of string |
| `removed` | Array of string |
| `size` | integer |
| `warnings` | Array of string |

### webservice.AuthUser

| 필드 | 타입 |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Array of string |
| `id` | string |
| `name` | string |
| `passkeys` | Array of `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| 필드 | 타입 |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | 시간 (RFC 3339) |

### webservice.CacheConfig

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Array of `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| 필드 | 타입 |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| 필드 | 타입 |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| 필드 | 타입 |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Array of `webservice.CertImpactSite` |

### webservice.CertImpactSite

| 필드 | 타입 |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| 필드 | 타입 |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| 필드 | 타입 |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | 시간 (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | 시간 (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| 필드 | 타입 |
| --- | --- |
| `active` | Array of `webservice.ConnView` |
| `closed` | integer |
| `history` | Array of `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| 필드 | 타입 |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| 필드 | 타입 |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Array of `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| 필드 | 타입 |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | 시간 (RFC 3339) |

### webservice.ErrorPageCheckRequest

| 필드 | 타입 |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| 필드 | 타입 |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| 필드 | 타입 |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| 필드 | 타입 |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| 필드 | 타입 |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| 필드 | 타입 |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | 시간 (RFC 3339) |
| `usedBy` | Array of string |

### webservice.ErrorStylePreview

| 필드 | 타입 |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| 필드 | 타입 |
| --- | --- |
| `copyHeaders` | Array of string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| 필드 | 타입 |
| --- | --- |
| `exemptMethods` | Array of string |
| `exemptPaths` | Array of string |
| `methods` | Array of string |
| `path` | string |
| `requiredHeaders` | Array of string |

### webservice.HealthCheck

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| 필드 | 타입 |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | 시간 (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| 필드 | 타입 |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| 필드 | 타입 |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| 필드 | 타입 |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Array of `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| 필드 | 타입 |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Map of Array of `webservice.SiteCert` |
| `sites` | Array of `webservice.Site` |
| `stats` | Map of Map of integer |
| `tls` | boolean |
| `upstreams` | Map of Array of `webservice.UpstreamStatus` |

### webservice.Location

| 필드 | 타입 |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Array of string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Array of string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| 필드 | 타입 |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| 필드 | 타입 |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Map of integer |
| `styles` | Array of string |

### webservice.LoginPreviewRequest

| 필드 | 타입 |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Array of string |

### webservice.LoginStylePreview

| 필드 | 타입 |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| 필드 | 타입 |
| --- | --- |
| `backends` | Array of string |
| `days` | Array of integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Array of string |
| `start` | string |

### webservice.OIDCClient

| 필드 | 타입 |
| --- | --- |
| `allow` | Array of string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Array of string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| 필드 | 타입 |
| --- | --- |
| `clients` | Array of `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| 필드 | 타입 |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Array of string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Array of `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Array of string |
| `links` | Array of `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| 필드 | 타입 |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| 필드 | 타입 |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| 필드 | 타입 |
| --- | --- |
| `urls` | Array of string |

### webservice.PanelFaviconResult

| 필드 | 타입 |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| 필드 | 타입 |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| 필드 | 타입 |
| --- | --- |
| `alts` | Array of `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| 필드 | 타입 |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| 필드 | 타입 |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| 필드 | 타입 |
| --- | --- |
| `auth` | string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `prefix` | string |

### webservice.Point

| 필드 | 타입 |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| 필드 | 타입 |
| --- | --- |
| `action` | string |
| `denyPaths` | Array of string |
| `denySubstrings` | Array of string |
| `denyUserAgents` | Array of string |
| `enable` | boolean |
| `headerRules` | Array of `webservice.HeaderCheckRule` |

### webservice.Rate

| 필드 | 타입 |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| 필드 | 타입 |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Array of `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| 필드 | 타입 |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Array of string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| 필드 | 타입 |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| 필드 | 타입 |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| 필드 | 타입 |
| --- | --- |
| `bucket` | integer |
| `buckets` | Array of `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| 필드 | 타입 |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| 필드 | 타입 |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| 필드 | 타입 |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Array of `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| 필드 | 타입 |
| --- | --- |
| `candidates` | Array of `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| 필드 | 타입 |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| 필드 | 타입 |
| --- | --- |
| `code` | string |
| `params` | Map of string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| 필드 | 타입 |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Array of `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Array of string |
| `logRequestHeaders` | Array of string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Array of `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Array of string |
| `realIPHeaders` | Array of string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Array of string |
| `trustedProxies` | Array of string |

### webservice.ShareLink

| 필드 | 타입 |
| --- | --- |
| `expiresAt` | 시간 (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| 필드 | 타입 |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Array of integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Array of string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Array of `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Array of string |
| `ipDenySets` | Array of string |
| `ipList` | Array of string |
| `ipMode` | string |
| `ipSets` | Array of string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Array of string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Array of `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Array of string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Array of string |
| `responseHeaders` | Array of string |
| `rewrites` | Array of `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Array of `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Array of `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Array of string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Array of `webservice.UserRoute` |
| `users` | Array of string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| 필드 | 타입 |
| --- | --- |
| `countries` | Array of string |
| `mode` | string |

### webservice.SiteBatchOptions

| 필드 | 타입 |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| 필드 | 타입 |
| --- | --- |
| `action` | string |
| `domains` | Array of string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Array of `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| 필드 | 타입 |
| --- | --- |
| `changed` | integer |
| `moved` | Array of `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| 필드 | 타입 |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | 시간 (RFC 3339) |

### webservice.SiteMoveTarget

| 필드 | 타입 |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| 필드 | 타입 |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| 필드 | 타입 |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| 필드 | 타입 |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| 필드 | 타입 |
| --- | --- |
| `blocked` | Map of integer |
| `bytesOut` | integer |
| `series` | Array of `webservice.Point` |
| `status` | Map of integer |
| `topCountries` | Array of `webservice.TopItem` |
| `topIps` | Array of `webservice.TopItem` |
| `upstreams` | Array of `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Array of string |
| `site` | Map of 모두 |

### webservice.SunPanelIconStats

| 필드 | 타입 |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| 필드 | 타입 |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Array of `webservice.PanelLink` |
| `notes` | Array of `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| 필드 | 타입 |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| 필드 | 타입 |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| 필드 | 타입 |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| 필드 | 타입 |
| --- | --- |
| `active` | integer |
| `activeAt` | Map of integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Array of string |

### webservice.TopoListener

| 필드 | 타입 |
| --- | --- |
| `actions` | Array of `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Array of `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| 필드 | 타입 |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| 필드 | 타입 |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Map of integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Array of string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Array of `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Map of integer |
| `target` | string |
| `type` | string |
| `upstreams` | Array of `webservice.TopoUpstream` |

### webservice.TopoUpstream

| 필드 | 타입 |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| 필드 | 타입 |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Array of `webservice.TopoIP` |
| `listeners` | Array of `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Array of `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| 필드 | 타입 |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| 필드 | 타입 |
| --- | --- |
| `targets` | Array of string |
| `users` | Array of string |

### webservice.UserSite

| 필드 | 타입 |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Array of string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| 필드 | 타입 |
| --- | --- |
| `authUsers` | Array of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array of `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Array of string |

### webservice.UsersView

| 필드 | 타입 |
| --- | --- |
| `authUsers` | Array of `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array of `webservice.UserSite` |
| `ssoDomains` | Array of string |

### webservice.asnSearchResult

| 필드 | 타입 |
| --- | --- |
| `items` | Array of `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| 필드 | 타입 |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| 필드 | 타입 |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| 필드 | 타입 |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| 필드 | 타입 |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| 필드 | 타입 |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| 필드 | 타입 |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Array of string |
| `site` | string |

### webservice.geoipDownload

| 필드 | 타입 |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| 필드 | 타입 |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| 필드 | 타입 |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Array of string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| 필드 | 타입 |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| 필드 | 타입 |
| --- | --- |
| `env` | Map of string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| 필드 | 타입 |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| 필드 | 타입 |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| 필드 | 타입 |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| 필드 | 타입 |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Array of `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| 필드 | 타입 |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| 필드 | 타입 |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| 필드 | 타입 |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| 필드 | 타입 |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | 시간 (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Array of string |
| `online` | integer |
| `peers` | Array of `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| 필드 | 타입 |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| 필드 | 타입 |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| 필드 | 타입 |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| 필드 | 타입 |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Array of string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Array of string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| 필드 | 타입 |
| --- | --- |
| `body` | string |
| `headers` | Array of string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| 필드 | 타입 |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| 필드 | 타입 |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| 필드 | 타입 |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| 필드 | 타입 |
| --- | --- |
| `output` | string |

