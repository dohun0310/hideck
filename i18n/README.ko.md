<div align="center">

# HiDeck

**Qualcomm 4G / LTE / 5G 모뎀용 셀프 호스팅 콘솔**

[English](../README.md) · **한국어**

<p>
  <a href="https://github.com/yibaiba/hideck/releases/latest"><img src="https://img.shields.io/github/v/release/yibaiba/hideck" alt="Release"></a>
  <a href="https://hub.docker.com/r/yibaiba/hideck"><img src="https://img.shields.io/badge/docker-yibaiba%2Fhideck-2496ED?logo=docker&logoColor=white" alt="Docker"></a>
  <a href="../go.mod"><img src="https://img.shields.io/badge/Go-1.26.12%2B-00ADD8?logo=go" alt="Go"></a>
  <a href="../web/package.json"><img src="https://img.shields.io/badge/Vue-3-42b883?logo=vue.js" alt="Vue 3"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/static/v1?label=License&message=PolyForm%20NC%201.0.0&color=blue" alt="License: PolyForm Noncommercial 1.0.0"></a>
</p>

</div>

브라우저에서 USB 모뎀, 셀룰러 프록시, SMS, WiFi calling / IMS 음성, eSIM, 예약 작업을 관리합니다.

| | |
| --- | --- |
| Web UI | `http://YOUR_IP:7575` |
| 기본 로그인 | `admin` / 최초 시작 시 생성한 비밀번호 |
| 데이터베이스 | SQLite (`data/hideck.db`) |

## 기능

- **장치** — USB 자동 검색. QMI, MBIM, AT, PC/SC. 무선과 SIM 식별 실시간 표시
- **프록시** — `SO_BINDTODEVICE`로 모뎀에 바인딩한 SOCKS5 / HTTP
- **SMS** — 수신, 발신, 연락처. iOS / Google / Samsung / Xiaomi / Huawei / OPPO / vivo의 vcf / csv
- **전화** — WiFi calling, 셀룰러 소프트웨어 IMS, 네이티브 VoLTE. 보류, 통화 대기, 듣기 전용 응답
- **VoWiFi** — SWu / IMS, 녹음. 국가별 프록시 풀, 노드 고정, 또는 직접 연결
- **네이티브 VoLTE** — 모뎀 IMS (`phone_mode=volte`), ePDG 없음. 중국용 고유 MBN 매핑만
- **eSIM** — 다운로드, 활성화, 비활성화, 이름 변경, 삭제. 활성화 코드 또는 QR / PDF
- **자동화와 알림** — 예약 작업. Telegram, 이메일, Bark, Feishu, WeCom, WeChat, QQ

프로토콜: [VoWiFi](../docs/vowifi-protocol-alignment.md) · [VoLTE](../docs/volte-native.md) · [통신사](../docs/operator-notes.md) · [하드웨어](../docs/modem-hardware.md)

## MCP / AI 도우미

HiDeck은 장치, 네트워크, SMS, 연락처, 전화, eSIM, MBN, 프록시, 명령, 잔액, 작업, 진단을 위한 MCP 도구 125개를 제공합니다. 기본적으로 비활성화되어 있습니다. 설정의 「MCP 接入」에서 활성화하고 전용 토큰을 만드세요. 토큰 원문은 생성할 때 한 번만 표시됩니다.

Codex, Claude Code, Cursor, Gemini CLI, Hermes Agent, DeepSeek dsh, Pi Agent, Grok Build용 설정 템플릿을 제공합니다. 설정을 복사하거나 「复制给 Agent」를 통해 로컬 설정을 수정할 수 있는 Agent에 전달하세요. 실행 중인 HiDeck에 Streamable HTTP로 연결하므로 Agent 컴퓨터에 별도의 HiDeck MCP 서버를 설치할 필요가 없습니다.

주소는 `http://YOUR_IP:7575/mcp` 또는 HTTPS의 같은 경로입니다. 토큰은 공개된 모든 업무 기능의 권한을 가지며 설정에서 폐기하거나 삭제할 수 있습니다. 브라우저 오디오를 사용하는 통화 제어는 전화 페이지의 「连接 MCP」에서 토큰을 승인하고 페이지를 열어 두어야 합니다.

설정, 오디오 요구 사항, 진단 및 지원 범위는 [MCP 안내](../docs/mcp.md)(중국어)를 참조하세요.

## 빠른 시작

```bash
git clone https://github.com/dohun0310/hideck.git
cd hideck
docker compose up -d --build
```

Compose는 이 fork를 빌드합니다. 앱 데이터는 `./app:/app` 하나로 유지합니다. 모뎀을 연결하는 기본 구성에는 별도로 `/dev:/dev` 장치 마운트가 포함됩니다.

기본 웹 포트는 `7575`입니다. 처음 시작하면 `app/config/config.yaml`이 생성됩니다. 사용자 이름은 `admin`이고 초기 비밀번호는 설정 파일에서 확인할 수 있습니다. 기존 설정 파일은 덮어쓰지 않습니다.

로그인할 때 인증 앱 코드를 함께 요구하려면 **시스템 설정 → 보안 → 2단계 인증**에서 QR 코드를 TOTP 앱으로 스캔하세요. 인증 앱을 잃어버렸다면 먼저 HiDeck을 중지하세요. 설정 파일에서 `web.totp_secret`을 지우고 `web.session_generation`에 새 무작위 값(예: `openssl rand -hex 32`의 출력)을 넣은 뒤 HiDeck을 다시 시작하세요. 이전 웹 로그인 세션은 모두 무효화됩니다.

### 카드 리더기와 통화 오디오

Linux에서 새로 연결하는 PC/SC 리더기는 가능하면 USB 컨트롤러와 실제 포트를 기준으로 기억합니다. 기존 연결을 옮기거나 리더기를 다른 포트에 꽂았다면 장치 설정에서 리더기를 선택하고 저장하세요. 저장하기 전에 통신사와 번호 끝 네 자리를 확인하세요. 기존 연결은 직접 바꾸기 전까지 그대로 유지됩니다. 옮기는 방법과 되돌리는 방법은 [PC/SC 리더기 연결](../docs/pcsc-reader-binding.md)(중국어)을 참고하세요.

macOS에서 카드 리더기가 프로토콜 불일치나 카드 무응답을 보고하면 HiDeck이 T=0으로 한 번 더 연결합니다. 리더기는 보이는데 카드가 나오지 않으면 카드 접촉 상태와 리더기 호환성을 확인하세요. 따로 설정할 항목은 없습니다.

장치를 추가한 뒤에는 **전화** 화면을 다시 여세요. 장치 목록과 진행 중인 통화를 함께 새로 고칩니다. **통화 시 연결**은 브라우저 오디오가 대기 중이라는 뜻입니다. 양방향 음성에는 신뢰할 수 있는 HTTPS 연결과 마이크 권한이 필요합니다.

## 스크린샷

![로그인](../docs/images/login.jpg)

![대시보드](../docs/images/dashboard.jpg)

| 장치 | 전화 |
| --- | --- |
| ![장치](../docs/images/devices.jpg) | ![전화](../docs/images/phone.jpg) |

| 문자 | 명령 |
| --- | --- |
| ![문자](../docs/images/sms.jpg) | ![명령](../docs/images/commands.jpg) |

| 프록시 | 설정 |
| --- | --- |
| ![프록시](../docs/images/console-proxy.jpg) | ![설정](../docs/images/settings.jpg) |

스크린샷은 데모 데이터로 촬영했습니다.

## 바이너리 설치

```bash
curl -fsSL https://raw.githubusercontent.com/yibaiba/hideck/main/deploy-binary.sh | sh
```

```bash
curl -fsSL https://raw.githubusercontent.com/yibaiba/hideck/main/deploy-binary.sh | \
  HIDECK_DIR=/opt/hideck \
  HIDECK_VERSION=v2.1.50 \
  HIDECK_ARCH=linux_amd64 sh
```

| 파일 | 플랫폼 |
| --- | --- |
| `hideck_v2.1.50_linux_amd64` | x86_64, glibc + UPX |
| `hideck_v2.1.50_linux_arm64` | ARM64 / Raspberry Pi OS 64-bit, glibc + UPX |
| `hideck_v2.1.50_linux_armv7` | 32-bit ARM, glibc + UPX |
| `hideck_v2.1.50_openwrt_amd64` | OpenWrt x86_64, musl 정적, UPX 없음 |
| `hideck_v2.1.50_openwrt_arm64` | OpenWrt aarch64 |
| `hideck_v2.1.50_openwrt_armv7` | OpenWrt 32-bit ARM |

OpenWrt에서는 `openwrt_*`만 사용하세요. [packaging/openwrt/README.md](../packaging/openwrt/README.md)를 참고하세요.

## 설정

처음 시작할 때 HiDeck이 최소 설정의 `config/config.yaml`을 만듭니다. 전체 옵션은 [config/config.example.yaml](../config/config.example.yaml)을 참고하세요.

| 키 | 기본값 | 설명 |
| --- | --- | --- |
| `server.port` | `7575` | HTTP |
| `server.https_enabled` | `false` | 내장 HTTPS. 리버스 프록시 뒤에서는 끄기 |
| `server.https_port` | `7576` | 내장 HTTPS 포트 |
| `server.webrtc_udp_address` | `:7580` | WebRTC 오디오 UDP |
| `server.webrtc_public_host` | 비움 | NAT 뒤 공인 ICE 호스트 |
| `web.username` / `web.password` | `admin` | 즉시 변경 |
| `web.totp_secret` | 비어 있음 | 설정 화면에서 지정하며, 지우면 2단계 인증이 꺼짐 |
| `vowifi.enabled` | `false` | 전역 VoWiFi |
| `system.openwrt_dynamic_interfaces` | `false` | OpenWrt netifd 매핑 |

비밀을 커밋하지 마세요. SIM PIN 필드는 환경 변수 이름만 저장합니다 (`HIDECK_SIM_PIN_READER1`). `PROXY_WEB_PASSWORD`가 파일보다 우선합니다.

## 빌드

Go `1.26.12+`, Node.js / npm. `make build-*`에는 UPX가 필요합니다.

```bash
make build-amd64    # 그 외: build-arm64, build-armv7, build-all
```

```bash
npm ci --prefix web && npm run build --prefix web
cp -R web/dist internal/web/dist
GOWORK=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -tags "with_utls nomsgpack" -o dist/hideck_linux_amd64 ./cmd/hideck
```

```bash
npm test --prefix web && npm run typecheck --prefix web
go test -timeout=60s ./cmd/... ./internal/... ./pkg/...
```

개발 프록시: `web/.env.local`에 `VITE_API_PROXY_TARGET=http://127.0.0.1:7575`. API 문서: `/api/docs`.

## 라이선스

개인 학습, 연구, 테스트용입니다. 상용 전화 스택이 아닙니다. Quectel, Qualcomm, 통신사와 무관합니다. 현지 법률과 통신사 약관을 지키세요.

[PolyForm Noncommercial 1.0.0](../LICENSE). `third_party/vowifi-go`는 AGPL-3.0입니다. 바이너리나 이미지를 배포하기 전에 [THIRD_PARTY_NOTICES.md](../THIRD_PARTY_NOTICES.md)를 읽으세요.

Thanks: [LINUX DO](https://linux.do/) · [iniwex5/vohive-release](https://github.com/iniwex5/vohive-release) · [boa-z/vowifi-go](https://github.com/boa-z/vowifi-go)
