import { locale } from '..'

const en = {
  clientLabel: 'Agent / client',
  selectClient: 'Select an MCP client',
  configFile: 'Configuration file:',
  officialDocs: 'Official documentation',
  replaceToken: (token: string) => `Replace ${token} with your token.`,
  configLabel: (name: string, format: string) => `${name} ${format} connection configuration`,
  copyConfig: 'Copy connection configuration',
  copyTemplate: 'Copy configuration template',
  copyForAgent: 'Copy instructions for the agent',
  copyFailed: 'Could not copy automatically. Select the configuration text and copy it manually.',
  unknownClient: (id: string) => `Unknown MCP client: ${id}`,
  notJson: (id: string) => `Client ${id} does not use JSON configuration`,
  audioDisconnectFailed: (status: number) => `Could not disconnect MCP audio (HTTP ${status})`,
  configure: (name: string) => `Configure a remote MCP connection named hideck for ${name}.`,
  endpoint: (url: string) => `Server URL: ${url}`,
  transport: 'Transport: Streamable HTTP. Authentication: Bearer token via the Authorization field in the configuration below.',
  checkDocs: (url: string) => `Check the client version and follow the official documentation at ${url} to configure it.`,
  defaultPath: (path: string) => `Default configuration path: ${path}. If you use a custom configuration directory, use that directory instead.`,
  merge: 'Merge only the hideck connection and keep all other settings. The HiDeck server is already deployed; do not download or start it.',
  placeholder: (token: string) => `${token} is a placeholder. Ask me for a valid HiDeck MCP token before connecting.`,
  tokenSafety: 'Save configuration containing the token only in local user settings. Do not commit it to a repository or show the token in your reply.',
  access: 'The agent must be able to reach the server URL. If HTTPS uses a local CA, configure the client to trust that CA first.',
  verify: 'After connecting, call hideck_device_list and report the actual result. If it fails, report the original error.',
  phoneAudio: 'For phone tools that need browser audio, first connect MCP on the HiDeck Phone page, then use audio_connection_id.',
  clients: {
    codex: { hint: 'After saving, restart the session or reload the IDE.', verify: 'Run codex mcp list or check /mcp in the session.' },
    'claude-code': { hint: 'Merge into mcpServers and leave other settings unchanged.', verify: 'Run claude mcp list or check /mcp in the session.' },
    cursor: { hint: 'After saving, check the connection in MCP settings.', verify: 'In Cursor’s MCP settings, confirm hideck is connected and its tools were discovered.' },
    'gemini-cli': { hint: 'Use httpUrl for Streamable HTTP. Save and reload the session.', verify: 'Run /mcp in Gemini CLI to check the connection.' },
    hermes: { hint: 'Merge into mcp_servers, then run /reload-mcp.', verify: 'Run hermes mcp test hideck. To reload in the session, run /reload-mcp.' },
    dsh: { hint: 'The default directory is ~/.dsh. Merge the insert patch, then reload.', verify: 'In the dsh session, confirm that tools with the mcp__hideck__ prefix were discovered.' },
    pi: { hint: 'Use a recent version of Pi that supports pi mcp. For older versions, follow the extension documentation.', verify: 'Run pi mcp list. In an open session, run /reload.' },
    'grok-build': { hint: 'GROK_HOME is supported. After saving, press r in /mcps to refresh.', verify: 'Run grok mcp doctor hideck to check the connection and grok mcp list to review the configuration.' }
  }
}

const ko: typeof en = {
  clientLabel: '에이전트 / 클라이언트',
  selectClient: 'MCP 클라이언트 선택',
  configFile: '설정 파일:',
  officialDocs: '공식 문서',
  replaceToken: token => `${token}을 발급받은 토큰으로 바꾸세요.`,
  configLabel: (name, format) => `${name} ${format} 연결 설정`,
  copyConfig: '연결 설정 복사',
  copyTemplate: '설정 템플릿 복사',
  copyForAgent: '에이전트용 지침 복사',
  copyFailed: '자동으로 복사하지 못했습니다. 설정 텍스트를 선택해 직접 복사하세요.',
  unknownClient: id => `알 수 없는 MCP 클라이언트: ${id}`,
  notJson: id => `${id} 클라이언트는 JSON 설정을 사용하지 않습니다.`,
  audioDisconnectFailed: status => `MCP 오디오 연결을 해제하지 못했습니다 (HTTP ${status})`,
  configure: name => `${name}에 hideck라는 이름으로 원격 MCP 연결을 설정하세요.`,
  endpoint: url => `서버 주소: ${url}`,
  transport: '전송 방식은 Streamable HTTP입니다. 인증에는 아래 설정의 Authorization 필드에 있는 Bearer 토큰을 사용하세요.',
  checkDocs: url => `클라이언트 버전을 확인한 뒤 공식 문서(${url})에 따라 설정하세요.`,
  defaultPath: path => `기본 설정 경로: ${path}. 별도의 설정 디렉터리를 지정한 경우에는 해당 디렉터리를 사용하세요.`,
  merge: 'hideck 연결만 병합하고 다른 설정은 그대로 유지하세요. HiDeck 서버는 이미 배포되어 있으므로 다운로드하거나 실행할 필요가 없습니다.',
  placeholder: token => `${token}은 자리표시자입니다. 연결하기 전에 사용자에게 유효한 HiDeck MCP 토큰을 요청하세요.`,
  tokenSafety: '토큰이 포함된 설정은 로컬 사용자 설정에만 저장하세요. 저장소에 커밋하거나 응답에 토큰을 표시하지 마세요.',
  access: '에이전트에서 서버 주소에 접속할 수 있어야 합니다. HTTPS에 로컬 CA를 사용하는 경우 먼저 클라이언트에서 해당 CA를 신뢰하도록 설정하세요.',
  verify: '연결 후 hideck_device_list를 호출해 실제 결과를 알려 주세요. 실패하면 원래 오류를 알려 주세요.',
  phoneAudio: '브라우저 오디오가 필요한 전화 도구는 먼저 HiDeck 전화 페이지에서 MCP를 연결한 뒤 audio_connection_id를 사용하세요.',
  clients: {
    codex: { hint: '저장한 뒤 세션을 다시 시작하거나 IDE를 다시 로드하세요.', verify: 'codex mcp list를 실행하거나 세션에서 /mcp를 확인하세요.' },
    'claude-code': { hint: 'mcpServers에 병합하고 다른 설정은 변경하지 마세요.', verify: 'claude mcp list를 실행하거나 세션에서 /mcp를 확인하세요.' },
    cursor: { hint: '저장한 뒤 MCP 설정에서 연결을 확인하세요.', verify: 'Cursor의 MCP 설정에서 hideck가 연결되었고 도구를 찾았는지 확인하세요.' },
    'gemini-cli': { hint: 'Streamable HTTP에는 httpUrl을 사용하세요. 저장한 뒤 세션을 다시 로드하세요.', verify: 'Gemini CLI에서 /mcp를 실행해 연결을 확인하세요.' },
    hermes: { hint: 'mcp_servers에 병합한 뒤 /reload-mcp를 실행하세요.', verify: 'hermes mcp test hideck를 실행하세요. 세션에서 다시 로드하려면 /reload-mcp를 실행하세요.' },
    dsh: { hint: '기본 디렉터리는 ~/.dsh입니다. insert 패치를 병합한 뒤 다시 로드하세요.', verify: 'dsh 세션에서 mcp__hideck__로 시작하는 도구를 찾았는지 확인하세요.' },
    pi: { hint: 'pi mcp를 지원하는 최신 Pi 버전을 사용하세요. 이전 버전은 확장 문서에 따라 설정하세요.', verify: 'pi mcp list를 실행하세요. 열려 있는 세션에서는 /reload를 실행하세요.' },
    'grok-build': { hint: 'GROK_HOME을 지원합니다. 저장한 뒤 /mcps에서 r을 눌러 새로 고치세요.', verify: 'grok mcp doctor hideck로 연결을 확인하고, grok mcp list로 설정을 확인하세요.' }
  }
}

export function mcpUi(): typeof en {
  return locale.value === 'ko' ? ko : en
}
