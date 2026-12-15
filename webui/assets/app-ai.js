/* Lazily loaded AI page module. */
(function () {
'use strict';

const WELCOME = '你好，我可以查询订阅、任务、日志和设置，也可以执行运行、添加、修改、删除订阅等操作。所有修改和运行都会二次确认。';
const SUGGESTIONS = [
  '现在有哪些订阅？',
  '最近日志和运行状态',
  '运行全部订阅',
  '代理认证在哪里？',
];

function inlineMarkdown(text) {
  return text
    .replace(/`([^`\n]+)`/g, '<code>$1</code>')
    .replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>')
    .replace(/(^|[^*])\*([^*\n]+)\*/g, '$1<em>$2</em>');
}

function renderMarkdown(raw) {
  const normalized = String(raw || '').replace(/<br\s*\/?>/gi, '\n');
  const lines = esc(normalized).split('\n');
  const out = [];
  let list = '';
  let code = null;
  const closeList = () => { if (list) { out.push('</' + list + '>'); list = ''; } };
  const openList = (tag) => { if (list !== tag) { closeList(); out.push('<' + tag + '>'); list = tag; } };
  const cell = (value) => value.replace(/^\s*\|\s*|\s*\|\s*$/g, '').trim();

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const trimmed = line.trim();

    if (trimmed.startsWith('```')) {
      closeList();
      if (code) { out.push('<pre><code>' + code.join('\n') + '</code></pre>'); code = null; }
      else { code = []; }
      continue;
    }
    if (code) { code.push(line); continue; }
    if (!trimmed) { closeList(); out.push('<div class="md-gap"></div>'); continue; }

    const heading = trimmed.match(/^(#{1,4})\s+(.+)$/);
    if (heading) {
      closeList();
      const level = Math.min(4, heading[1].length + 1);
      out.push('<h' + level + '>' + inlineMarkdown(heading[2]) + '</h' + level + '>');
      continue;
    }

    if (trimmed.includes('|') && i + 1 < lines.length && /^\s*\|?[\s:|-]+\|?\s*$/.test(lines[i + 1])) {
      closeList();
      const header = trimmed.split('|').map(cell).filter((v, idx, arr) => !(idx === 0 && !v) && !(idx === arr.length - 1 && !v));
      const rows = [];
      i += 2;
      while (i < lines.length && lines[i].includes('|') && lines[i].trim()) {
        rows.push(lines[i].split('|').map(cell).filter((v, idx, arr) => !(idx === 0 && !v) && !(idx === arr.length - 1 && !v)));
        i++;
      }
      i--;
      out.push('<div class="md-table"><table><thead><tr>' + header.map(v => '<th>' + inlineMarkdown(v) + '</th>').join('') + '</tr></thead><tbody>' + rows.map(row => '<tr>' + row.map(v => '<td>' + inlineMarkdown(v) + '</td>').join('') + '</tr>').join('') + '</tbody></table></div>');
      continue;
    }

    const bullet = trimmed.match(/^[-*]\s+(.+)$/);
    if (bullet) { openList('ul'); out.push('<li>' + inlineMarkdown(bullet[1]) + '</li>'); continue; }
    const numbered = trimmed.match(/^\d+[.)]\s+(.+)$/);
    if (numbered) { openList('ol'); out.push('<li>' + inlineMarkdown(numbered[1]) + '</li>'); continue; }

    closeList();
    out.push('<p>' + inlineMarkdown(trimmed) + '</p>');
  }
  if (code) out.push('<pre><code>' + code.join('\n') + '</code></pre>');
  closeList();
  return out.join('');
}

function loadAIPage() {
  const view = $('#view');
  if (!state.aiMessages) state.aiMessages = [{ role: 'assistant', content: WELCOME }];
  if (!state.aiMode) state.aiMode = '';

  const bubble = m => {
    const isUser = m.role === 'user';
    return `<div class="chat-row ${isUser ? 'is-user' : 'is-ai'}">
      ${isUser ? '' : '<span class="chat-avatar">AI</span>'}
      <div class="chat-bubble">${isUser ? esc(m.content).replace(/\n/g, '<br>') : renderMarkdown(m.content)}</div>
    </div>`;
  };

  const paintDisabled = () => {
    view.innerHTML = `<div class="chat-shell chat-disabled">
      <div class="chat-empty">
        <span class="chat-brand-mark"><img src="/logo.webp" alt=""><span>AI</span></span>
        <strong>AI 助手未启用</strong>
        <p>在「设置 → 账号与连接 → AI 设置」里填写 API 地址、模型与 Key 后开启。</p>
        <a class="btn btn-primary" href="#/settings">去启用</a>
      </div>
    </div>`;
  };

  const paint = () => {
    const empty = state.aiMessages.length <= 1;
    view.innerHTML = `<div class="chat-shell">
      <div class="chat-head">
        <span class="chat-avatar">AI</span>
        <div class="chat-id"><h3>AniFeed AI</h3><div class="sub">应用操作助手 · 修改需确认</div></div>
        <div class="chat-actions">
          <span class="chat-mode" id="ai-mode">${esc(state.aiMode || '')}</span>
          <button class="chat-ghost" id="ai-clear" type="button">清空</button>
          <a class="chat-ghost" href="#/settings">设置</a>
        </div>
      </div>
      <div class="chat-body" id="ai-messages">
        ${empty ? `<div class="chat-empty">
          <span class="chat-brand-mark"><img src="/logo.webp" alt=""><span>AI</span></span>
          <strong>今天想处理什么？</strong>
          <p>${esc(WELCOME)}</p>
          <div class="chat-chips">${SUGGESTIONS.map(q => `<button type="button" class="chat-chip" data-ai-suggest="${esc(q)}">${esc(q)}</button>`).join('')}</div>
          <span class="chat-empty-note">AI 只执行应用内受控操作，不执行系统 Shell；不会读取 Cookie、API Key 或密码。</span>
        </div>` : state.aiMessages.map(bubble).join('') + (state.aiBusy ? `<div class="chat-row is-ai"><span class="chat-avatar">AI</span><div class="chat-bubble thinking"><i></i><i></i><i></i></div></div>` : '')}
      </div>
      <div class="chat-compose">
        <textarea class="chat-input" id="ai-input" rows="1" placeholder="问点什么…" ${state.aiBusy ? 'disabled' : ''}></textarea>
        <button class="chat-send" id="ai-send" type="button" ${state.aiBusy ? 'disabled' : ''} aria-label="发送" title="发送（Enter）">${icon('arrow')}</button>
      </div>
      <div class="chat-foot"><span>AI 可能出错，重要设置请核对后保存</span><span class="chat-foot-mode">${esc(state.aiMode || '')}</span></div>
    </div>`;

    const input = $('#ai-input');
    const grow = () => { input.style.height = 'auto'; input.style.height = Math.min(140, input.scrollHeight) + 'px'; };
    const scrollDown = () => { const box = $('#ai-messages'); if (box) box.scrollTop = box.scrollHeight; };

    const send = async () => {
      const text = input.value.trim();
      if (!text || state.aiBusy) return;
      state.aiMessages.push({ role: 'user', content: text });
      input.value = '';
      state.aiBusy = true;
      paint();
      const msgs = state.aiMessages.filter(m => m.role === 'user' || m.role === 'assistant').slice(-20);
      try {
        const res = await api('/api/ai/chat', { method: 'POST', body: { messages: msgs } });
        state.aiMessages.push({ role: 'assistant', content: res.reply || '（AI 没有返回内容）' });
        state.aiBusy = false;
        paint();
        if (res.pending) openAIApproval(res.pending);
      } catch (e) {
        state.aiMessages.push({ role: 'assistant', content: '请求失败：' + e.message });
        state.aiBusy = false;
        paint();
      }
    };

    $('#ai-send').addEventListener('click', send);
    input.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(); } });
    input.addEventListener('input', grow);
    $$('[data-ai-suggest]').forEach(btn => btn.addEventListener('click', () => { input.value = btn.dataset.aiSuggest; input.focus(); grow(); }));
    $('#ai-clear').addEventListener('click', () => { state.aiMessages = [{ role: 'assistant', content: WELCOME }]; state.aiBusy = false; paint(); });
    grow();
    scrollDown();
  };

  paint();
  api('/api/config').then(r => {
    const ai = (r.config || {}).ai || {};
    state.aiEnabled = !!ai.enabled;
    if (!ai.enabled) { paintDisabled(); return; }
    state.aiMode = ai.permission === 'full' ? '完整权限' : '只读模式';
    const el = $('#ai-mode');
    if (el) el.textContent = state.aiMode;
  }).catch(err => console.debug('[AniFeed]', err));
}

function openAIApproval(pending) {
  const modal = openModal({
    title: '确认 AI 操作', subtitle: '该操作会修改配置或触发运行，请确认',
    body: `<p>${esc(pending.summary)}</p><div class="notice">${icon('alert')}<span>确认后立即执行，无法自动撤销。</span></div>`,
    footer: `<button class="btn" data-action="modal-close">取消</button><span class="spacer"></span><button class="btn btn-danger" id="ai-confirm">确认执行</button>`,
  });
  modal.el.querySelector('#ai-confirm').addEventListener('click', async () => {
    modal.close();
    try { const r = await api('/api/ai/action', { method: 'POST', body: { token: pending.token } }); toast(r.message || '操作已执行', 'success'); await loadSettingsPage(); }
    catch (e) { toast(e.message, 'error', 5000); }
  });
}

window.AniFeedAI = { loadPage: loadAIPage };
})();
