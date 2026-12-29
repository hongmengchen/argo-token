import { invoke, type Result } from '../api'

const root = document.querySelector<HTMLElement>('#app')!
const state = {
  status: null as Result<'status'> | null,
  check: null as Result<'check'> | null,
  busy: '',
  notice: null as NoticeValue | null,
  server: '',
  token: '',
  grpcWeb: true,
  noVerify: false,
}

const { el, badge, notice } = window.credentialUI

function badgeInfo() {
  if (state.check) {
    if (state.check.ok) return ['ok', '已验证通过']
    if (state.check.status === 'invalid') return ['err', 'Token 无效']
    if (state.check.status === 'missing') return ['warn', '未配置']
    return ['warn', '暂时无法确认']
  }
  if (!state.status) return ['', '读取中']
  if (!state.status.server) return ['warn', '未配置服务器']
  if (!state.status.tokenPresent) return ['warn', '未写入 Token']
  return ['', '已配置']
}

function render() {
  const [cls, label] = badgeInfo()
  const s = state.status
  const busy = !!state.busy

  const view = el(
    'div',
    null,
    el(
      'header',
      { class: 'head' },
      el(
        'div',
        { class: 'head-title' },
        el('h1', null, 'Argo Token'),
        s?.version ? el('span', { class: 'version' }, 'v' + s.version) : null,
        badge(cls, label, true),
      ),
      el(
        'div',
        { class: 'actions' },
        el(
          'button',
          { disabled: busy, onClick: () => runCheck() },
          state.busy === 'check' ? '验证中…' : '验证连接',
        ),
        el('button', { disabled: busy, onClick: () => load() }, state.busy === 'load' ? '刷新中…' : '刷新'),
      ),
    ),
    notice(state.notice),
    el(
      'section',
      { class: 'grid' },
      el(
        'div',
        { class: 'metric' },
        el('div', { class: 'metric-label' }, 'Argo CD 服务器'),
        el('div', { class: 'metric-value mono' }, s?.server || '未设置'),
      ),
      el(
        'div',
        { class: 'metric' },
        el('div', { class: 'metric-label' }, '当前 Token（脱敏）'),
        el('div', { class: 'metric-value mono' }, s?.tokenPresent ? s.tokenMasked : '未写入'),
      ),
      el(
        'div',
        { class: 'metric' },
        el('div', { class: 'metric-label' }, 'gRPC-Web'),
        el('div', { class: 'metric-value' }, s ? (s.grpcWeb ? '已开启' : '已关闭') : '—'),
      ),
    ),
    state.check?.ok
      ? el(
          'section',
          { class: 'card' },
          el('h2', null, '连接信息'),
          el(
            'dl',
            { class: 'kv' },
            el('dt', null, '登录身份'),
            el('dd', { class: 'mono' }, state.check.user || '—'),
            el('dt', null, '签发方'),
            el('dd', { class: 'mono' }, state.check.issuer || '—'),
            el('dt', null, '服务端版本'),
            el('dd', { class: 'mono' }, state.check.serverVersion || '—'),
          ),
        )
      : null,
    el(
      'section',
      { class: 'card' },
      el('h2', null, '更新凭据'),
      el(
        'div',
        null,
        el(
          'div',
          { class: 'field' },
          el('label', { for: 'server' }, 'Argo CD 服务器地址'),
          el('input', {
            id: 'server',
            class: 'input mono',
            type: 'url',
            placeholder: 'https://argocd.example.com',
            value: state.server,
            disabled: busy,
            onInput: (e) => {
              state.server = e.target.value
            },
          }),
        ),
        el(
          'div',
          { class: 'field' },
          el('label', { for: 'token' }, '只读 Token（不会回显，验证通过后以 0600 写入）'),
          el('input', {
            id: 'token',
            class: 'input mono',
            type: 'password',
            autocomplete: 'off',
            placeholder: '粘贴新的 Argo CD token',
            value: state.token,
            disabled: busy,
            onInput: (e) => {
              state.token = e.target.value
            },
            onKeydown: (e) => {
              if (e.key === 'Enter') onSubmit(e)
            },
          }),
        ),
        el(
          'div',
          { class: 'row' },
          el(
            'label',
            { class: 'check' },
            el('input', {
              type: 'checkbox',
              checked: state.grpcWeb,
              disabled: busy,
              onChange: (e) => {
                state.grpcWeb = e.target.checked
              },
            }),
            '开启 --grpc-web',
          ),
          el(
            'label',
            { class: 'check' },
            el('input', {
              type: 'checkbox',
              checked: state.noVerify,
              disabled: busy,
              onChange: (e) => {
                state.noVerify = e.target.checked
              },
            }),
            '离线写入（不联网验证）',
          ),
        ),
        el(
          'div',
          { class: 'actions' },
          el(
            'button',
            { type: 'button', class: 'primary', disabled: busy, onClick: onSubmit },
            state.busy === 'set' ? '保存中…' : '保存并验证',
          ),
          s?.tokenPresent
            ? el(
                'button',
                { type: 'button', class: 'danger', disabled: busy, onClick: onClear },
                state.busy === 'clear' ? '清除中…' : '清除 Token',
              )
            : null,
        ),
      ),
    ),
    s
      ? el(
          'section',
          { class: 'card' },
          el('h2', null, '本地文件'),
          el(
            'dl',
            { class: 'kv' },
            el('dt', null, '配置文件'),
            el('dd', { class: 'mono' }, s.configPath || '—'),
            el('dt', null, 'Token 文件'),
            el('dd', { class: 'mono' }, (s.tokenFile || '—') + (s.tokenInfo ? '  ' + s.tokenInfo : '')),
            el('dt', null, 'Env 文件'),
            el('dd', { class: 'mono' }, s.envFile || '—'),
          ),
        )
      : null,
  )
  root.replaceChildren(view)
}

function setNotice(kind: string, text: string) {
  state.notice = { kind, text }
  render()
}

async function load() {
  state.busy = 'load'
  render()
  try {
    const s = await invoke('status')
    state.status = s
    if (!state.server) state.server = s.server || ''
    state.grpcWeb = !!s.grpcWeb
  } catch (e) {
    setNotice('err', '读取配置失败：' + (e instanceof Error ? e.message : e))
    return
  } finally {
    state.busy = ''
    render()
  }
}

async function runCheck() {
  state.busy = 'check'
  state.notice = null
  render()
  try {
    const r = await invoke('check')
    state.check = r
    if (r.ok) setNotice('ok', '验证通过：' + (r.user || state.status?.server || '已连接'))
    else setNotice(r.status === 'invalid' ? 'err' : 'warn', r.error || '验证失败')
  } catch (e) {
    setNotice('err', '验证失败：' + (e instanceof Error ? e.message : e))
  } finally {
    state.busy = ''
    render()
  }
}

async function onSubmit(e: Event) {
  e?.preventDefault?.()
  if (!state.server.trim()) return setNotice('warn', '请填写 Argo CD 服务器地址')
  if (!state.token.trim()) return setNotice('warn', '请粘贴新的 token')
  state.busy = 'set'
  state.notice = null
  render()
  try {
    const r = await invoke('set', {
      server: state.server.trim(),
      token: state.token,
      grpcWeb: state.grpcWeb,
      noVerify: state.noVerify,
    })
    state.token = ''
    state.check = r.verified ? { ok: true, status: 'ok', ...r.verified } : null
    await load()
    setNotice('ok', '已写入 Token：' + r.tokenMasked + (r.verified ? '（已通过服务器验证）' : '（未联网验证）'))
  } catch (err) {
    setNotice('err', '保存失败：' + (err instanceof Error ? err.message : err))
  } finally {
    state.busy = ''
    render()
  }
}

async function onClear() {
  if (!window.confirm('确定删除本机保存的 Argo CD token 文件？配置与 env 文件会保留。')) return
  state.busy = 'clear'
  render()
  try {
    await invoke('clear')
    state.check = null
    await load()
    setNotice('ok', '已清除本机 Token 文件')
  } catch (err) {
    setNotice('err', '清除失败：' + (err instanceof Error ? err.message : err))
  } finally {
    state.busy = ''
    render()
  }
}

load()
