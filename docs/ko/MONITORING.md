# 모니터링 지표(Prometheus / Grafana)

Gately는 `/api/metrics`에서 Prometheus 텍스트 형식(0.0.4)으로 전역 지표를 내보냅니다. 프로세스, 포트 포워딩, STUN, DDNS, 인증서, 웹 서비스를 다룹니다.

## 수집 설정

1. 「API 토큰」 페이지에서 「모니터링 지표」의 읽기 권한(`metrics:read`)만 가진 토큰을 만듭니다. 이 토큰은 다른 엔드포인트에 접근할 수 없습니다.
2. Prometheus의 `scrape_configs`에 다음을 추가합니다.

```yaml
scrape_configs:
  - job_name: gately
    metrics_path: /api/metrics
    scheme: http
    authorization:
      credentials: gtl_xxxx
    static_configs:
      - targets: ["gately.example.lan:16680"]
```

## 지표 목록

| 지표 | 유형 | 설명 |
| --- | --- | --- |
| `gately_build_info{version,commit,goversion}` | gauge | 빌드 정보, 값은 항상 1 |
| `gately_uptime_seconds` | gauge | 프로세스 가동 시간 |
| `gately_goroutines` / `gately_memory_alloc_bytes` | gauge | 고루틴 수와 힙 메모리 |
| `gately_cert_days_remaining{cert}` | gauge | 인증서 만료까지 남은 일수 |
| `gately_cert_expiry_timestamp_seconds{cert}` | gauge | 인증서 만료 시각 |
| `gately_ddns_record_up{task,record,type}` | gauge | 마지막 동기화 성공 여부(1 = 성공) |
| `gately_ddns_last_update_timestamp_seconds{...}` | gauge | 레코드가 마지막으로 변경된 시각 |
| `gately_stun_up{rule}` | gauge | STUN 규칙이 유효한 매핑을 얻었는지 여부 |
| `gately_stun_connections_total{rule}` | counter | STUN 내장 포워딩이 처리한 연결 수 |
| `gately_portforward_active_connections{rule}` | gauge | 포워딩 규칙의 현재 연결 수 |
| `gately_portforward_connections_total{rule}` | counter | 포워딩 규칙이 받은 누적 연결 수 |
| `gately_portforward_bytes_total{rule,direction}` | counter | 중계한 누적 바이트(`in` = 클라이언트에서 대상 방향) |
| `gately_protoroute_active_connections{rule}` | gauge | 프로토콜 라우팅 규칙의 현재 연결 수 |
| `gately_protoroute_connections_total{rule}` | counter | 프로토콜 라우팅 규칙이 받은 누적 연결 수 |
| `gately_protoroute_bytes_total{rule,direction}` | counter | 프로토콜 라우팅 규칙이 중계한 누적 바이트(`in` = 클라이언트에서 대상 방향) |
| `gately_protoroute_route_connections_total{rule,route}` | counter | 라우트별 누적 연결 수. `route`는 라우트 이름(이름이 없으면 번호), 기본 대상은 `default` |
| `gately_site_requests_total{listener,site}` | counter | 사이트별 요청 수 |
| `gately_site_responses_total{listener,site,class}` | counter | 상태 분류(2xx/3xx/4xx/5xx)별 응답 수 |
| `gately_site_response_bytes_total` / `gately_site_errors_total` / `gately_site_active_requests` | counter / counter / gauge | 응답 바이트, 백엔드 오류, 처리 중인 요청 |
| `gately_site_blocked_total{listener,site,reason}` | counter | 원인(`ban`, `ip`, `country`, `asn`, `preFilter`, `rateLimit`, `waf`)별 차단된 요청 수 |
| `gately_site_request_duration_seconds{listener,site,le}` | histogram | 사이트 첫 바이트 지연 히스토그램(초), `le`는 0.005~60의 13단계. WebSocket 등 프로토콜 업그레이드와 끊긴 요청은 제외 |
| `gately_upstream_up{listener,site,upstream[,route]}` | gauge | 백엔드 정상 여부. 경로별·사용자별 백엔드에는 `route` 레이블(경로 접두사 또는 `@`와 사용자 목록)도 붙음 |
| `gately_upstream_requests_total{listener,site,upstream[,route]}` | counter | 백엔드로 전달한 요청 수 |
| `gately_upstream_response_bytes_total{listener,site,upstream[,route]}` | counter | 백엔드가 반환한 응답 본문 바이트(WebSocket 업그레이드 이후 데이터 제외) |
| `gately_listener_requests_total{listener,action}` | counter | 리스너가 직접 처리한 요청: `https_redirect`는 평문 HTTP를 HTTPS로 리다이렉트, `not_found`는 일치하는 사이트가 없을 때의 404, `country_blocked`는 리스너 국가 필터가 거부한 연결과 요청 |
| `gately_host_cpu_usage_percent` / `gately_host_memory_used_percent` / `gately_host_disk_used_percent` / `gately_host_load1` | gauge | 최근 수집한 호스트 CPU, 메모리, 설정 디렉터리 파티션 사용률과 1분 부하(성능 모니터링 모듈이 켜져 있을 때 내보내며, 읽을 수 없는 항목은 생략) |
| `gately_process_cpu_usage_percent` / `gately_process_resident_memory_bytes` / `gately_process_open_fds` | gauge | 최근 수집한 Gately 프로세스 CPU(머신 전체 대비 비율), 상주 메모리, 열린 파일 디스크립터 수(성능 모니터링 모듈이 켜져 있을 때 내보냄) |
| `gately_perf_alerts_firing{rule}` | gauge | 활성화된 각 성능 경보 규칙에서 현재 경보 중인 대상 수 |
| `gately_guard_banned` | gauge | 현재 차단 중인 IP 주소 또는 네트워크 |
| `gately_guard_firewall_active` | gauge | 침입 방지 방화벽 규칙(nftables 또는 iptables)이 적용되어 있는지 여부(1이면 적용됨) |
| `gately_guard_dropped_packets_total{rule}` | counter | 방화벽 규칙이 버린 패킷 수(규칙별) |
| `gately_guard_jail_matches_total{jail}` | counter | 각 로그 규칙에 일치한 로그 줄 수 |
| `gately_guard_jail_bans_total{jail}` | counter | 각 로그 규칙이 발동한 차단 수 |
| `gately_knock_packets_total{result}` | counter | 결과별 노크 패킷 수(`accepted`, `rejected`, `ignored`) |
| `gately_knock_grants` | gauge | 현재 노크 허가를 가진 소스 주소 수 |
| `gately_knock_firewall_active` | gauge | 포트 노킹의 방화벽 차단 규칙이 적용되어 있는지 여부(1이면 적용됨) |
| `gately_knock_firewall_dropped_total` | counter | 방화벽이 버린, 보호 대상 포트로의 새 연결 수 |

## 알림 예시

```yaml
groups:
  - name: gately
    rules:
      - alert: GatelyCertExpiring
        expr: gately_cert_days_remaining < 14
        for: 1h
      - alert: GatelyDDNSFailing
        expr: gately_ddns_record_up == 0
        for: 15m
      - alert: GatelyUpstreamDown
        expr: gately_upstream_up == 0
        for: 2m
      - alert: GatelySiteSlow
        expr: histogram_quantile(0.95, sum by (le, listener, site) (rate(gately_site_request_duration_seconds_bucket[5m]))) > 2
        for: 5m
```

## Grafana 대시보드

Grafana에서 Import를 선택하고 [deploy/grafana/gately-dashboard.json](../../deploy/grafana/gately-dashboard.json)을 업로드한 뒤 사용하는 Prometheus 데이터 소스를 선택합니다.

## 헬스 체크

`GET /api/health`는 로그인이 필요 없으며 keepalived, 로드 밸런서, 컨테이너 헬스 체크가 이 장비의 서비스 가능 여부를 판단하는 데 쓰입니다. 정상이면 200과 `{"status":"ok"}`를, 그렇지 않으면 503과 `{"status":"unavailable"}`를 반환하며 응답에 다른 정보는 없습니다.

- 기본으로 웹 서비스, 포트 포워딩, 프로토콜 분기를 검사하고(켜지 않은 모듈은 건너뜀), 어느 모듈이든 리스너 시작에 실패하면 사용 불가로 판단합니다.
- `?modules=webservice,portforward`는 나열한 모듈만 검사하며, 나열한 모듈이 꺼져 있거나 존재하지 않으면 사용 불가입니다. `?modules=`처럼 비워 두면 프로세스와 관리 UI가 응답하는지만 확인합니다. 로그인하지 않은 요청은 `webservice`, `portforward`, `protoroute`만 나열할 수 있고 그 밖의 모듈은 400을 반환합니다. 유효한 API 토큰이나 로그인 세션이 있으면 모든 모듈을 나열할 수 있습니다(예: `?modules=webservice,frp`).
- 차단, 내부망 전용 접근, 관리 포트 숨김이 그대로 적용됩니다. 보안 진입 경로를 설정한 경우 요청에 유효한 API 토큰(`Authorization: Bearer gtl_xxxx`)이 필요합니다.

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

Gately 두 대와 keepalived로 액티브/스탠바이를 구성하는 전체 절차는 [이중화 구성(액티브/스탠바이)](https://gately.cn/ko/docs/guide/high-availability)를 참고하세요.
