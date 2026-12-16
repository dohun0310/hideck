# HiDeck Console Redesign Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**목표:** 기존 운영 기능을 유지하고, 화면 구조와 공통 컴포넌트를 d3h1 디자인 시스템에 맞게 다시 구성합니다.

**구조:** Vue 라우트와 서비스, 스토어, API 계약은 유지합니다. 외형뿐 아니라 각 화면에서 정보와 동작을 배치하는 방식을 바꿉니다. 공통 토큰은 `web/src/style.css`에 두고, 정적인 페이지 장식은 제거합니다.

**기술:** Vue 3, Element Plus, Tailwind, 기존 ko/en 카탈로그. 새 UI 의존성은 추가하지 않습니다.

## 디자인 기준

- `d3h1-Resume/app/globals.css`의 Pretendard, 흰색과 먹색, 회색 단계에 맞춥니다. 보라색은 선택과 포커스에만 사용합니다. 운영 상태는 색뿐 아니라 텍스트로 나타냅니다.
- 그라데이션, 유리 효과, 장식용 배지, 카드 안의 카드를 제거합니다. 제목, 구분선, 정렬을 사용해 계층을 드러냅니다.
- 데스크톱에서는 좁은 탐색영역과 넓은 작업영역을 사용합니다. 모바일에서는 기존 탐색과 각 페이지의 핵심 동작을 키보드와 터치로 사용할 수 있어야 합니다.
- 인증, 사용자 설정, 연결 상태, 문자 및 인라인 MMS, 전화와 연락처, 작업·명령·프록시·로그 제어는 그대로 유지합니다. 시각 개발 서버는 실제 모뎀 및 운영 API와 분리합니다.

## 작업 단위

1. 공통 레이아웃과 토큰: `web/src/style.css`, `web/src/layouts/`, `PageHeader.vue`, `WorkspaceStage.vue`, `Login.vue`, `LoadingScreen.vue`. 활성 탐색과 포커스, 라이트·다크 대비를 검사한 뒤 공통 레이아웃을 교체합니다.
2. 운영 개요와 장치: `Dashboard.vue`, `Devices.vue`, 장치 목록·상세 및 연결 관련 컴포넌트. 장치 상태와 핵심 동작을 먼저 표시하도록 화면을 재배치합니다. 빈 장치 목록과 오류 때 복구 동작을 유지합니다.
3. 통신: `Sms.vue`, `Phone.vue`, 문자·전화 컴포넌트 및 `styles/phone.css`. 문자 목록·대화와 전화 키패드·기록 배치를 다시 구분합니다. 기존 인라인 MMS, 오디오, 이력, 연락처, 전화 상태를 검사합니다.
4. 운영 도구: `Settings.vue`, `Commands.vue`, `AutomaticTasks.vue`, `Proxy.vue`, `Logs.vue`, `UtServices.vue`와 전용 컴포넌트. 설정은 폼 섹션, 데이터는 목록으로 구성합니다. 활성 탭과 비활성·로딩·오류 상태를 검사합니다.
5. 통합 검증: 각 영역은 기존 소스 검사에서 고정된 외관 대신 의미 있는 동작과 접근성 계약을 확인합니다. `npm run typecheck && npm test && npm run build`를 Docker에서 실행합니다. 운영 API에 연결하지 않은 브라우저에서 대표 화면을 데스크톱·모바일과 라이트·다크로 확인합니다. API나 실행 중인 컨테이너는 변경하지 않습니다. 푸시와 배포는 별도 승인 사항입니다.
