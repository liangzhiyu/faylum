'use strict';

function setBusy(value) { busy = value; $('prompt').disabled = false; fit(); }
// Reasoning belongs to a turn, independently of tool/question answer nodes.
let thinking = null;
function finishThinking() {
  if (!thinking || (thinking.started === null && !thinking.timer)) return;
  if (thinking.started !== null) {
    thinking.elapsed += performance.now() - thinking.started;
    thinking.started = null;
  }
  clearTimeout(thinking.timer); thinking.timer = null;
  renderThinking();
}
function renderThinking() {
  const state = thinking;
  if (!state) return;
  state.details.hidden = !state.waiting && !state.text.trim();
  state.details.classList.toggle("active", state.waiting);
  state.details.classList.toggle("empty", !state.text.trim());
  if (state.details.hidden) return;
  state.details.hidden = false;
  const lines = state.text.trim().split(/\n/).filter(line => line.trim());
  state.preview.textContent = state.progress || (state.waiting && state.started === null ? t("chat.responding") : state.started !== null
    ? (lines[lines.length - 1]?.trim().slice(-160) || t('chat.thinking'))
    : state.elapsed ? t('chat.thought', {seconds: Math.max(1, Math.round(state.elapsed / 1000))}) : t('chat.activityDone'));
  const selection = window.getSelection();
  if (!selection || selection.isCollapsed || !state.body.contains(selection.anchorNode)) state.body.textContent = state.text;
  fit(); scrollOutput();
}
function receiveThinking(event) {
  if (!thinking || pendingClear) return;
  const state = thinking;
  if (event.kind === 'thinking_end') { finishThinking(); return; }
  state.progress = '';
  state.waiting = true;
  if (state.started === null) {
    state.started = performance.now();
    if (state.text) state.text += '\n';
  }
  if (event.kind === 'thinking_start') renderThinking();
  if (event.kind === 'thinking_delta' && event.text) {
    state.text += event.text;
    if (answerNode.classList.contains('pending')) answerNode.hidden = true;
    if (!state.timer) state.timer = setTimeout(() => {
      state.timer = null;
      if (thinking === state) renderThinking();
    }, 300);
  }
}
function receiveToolProgress(event) {
  if (!thinking || pendingClear) return;
  finishThinking();
  const state = thinking;
  state.waiting = true;
  const label = event.kind === 'search' ? displayMessage(event.text)
    : event.text + ' · ' + t(event.kind === 'tool_error' ? 'chat.toolFailed' : 'chat.toolDone');
  state.text += (state.text ? '\n' : '') + label;
  state.progress = label;
  renderThinking();
}
function settleActivity() {
  if (!thinking) return;
  thinking.waiting = false;
  thinking.progress = "";
  finishThinking();
  renderThinking();
}
function createThinking(turn) {
  finishThinking();
  const details = document.createElement('details'); details.className = 'thinking'; details.hidden = true;
  const summary = document.createElement('summary');
  const preview = document.createElement('span'); preview.className = 'thinking-preview'; preview.dir = 'auto';
  const body = document.createElement('div'); body.className = 'thinking-content'; body.dir = 'auto'; body.tabIndex = 0;
  summary.addEventListener('click', e => { if (!body.textContent.trim()) e.preventDefault(); });
  summary.append(preview); details.append(summary, body); turn.append(details);
  details.addEventListener('toggle', () => { fit(); });
  thinking = {details, preview, body, text:'', elapsed:0, started:null, timer:null, progress:'', waiting:true};
}

// Keep the model's Markdown separately from the rendered HTML, per answer.
const answerCopies = new WeakMap();
function updateAnswerCopy(node, text) {
  let entry = answerCopies.get(node);
  if (!entry) {
    const actions = document.createElement('div'); actions.className = 'answer-actions';
    const button = document.createElement('button'); button.type = 'button'; button.className = 'answer-copy';
    button.dataset.i18nTitle = 'chat.copyMarkdown'; button.dataset.i18nAriaLabel = 'chat.copyMarkdown';
    button.title = t('chat.copyMarkdown'); button.setAttribute('aria-label', button.title);
    button.innerHTML = "<svg aria-hidden=\"true\"\n  xmlns=\"http://www.w3.org/2000/svg\"\n  width=\"14\"\n  height=\"14\"\n  viewBox=\"0 0 24 24\"\n  fill=\"none\"\n  stroke=\"currentColor\"\n  stroke-width=\"2\"\n  stroke-linecap=\"round\"\n  stroke-linejoin=\"round\"\n>\n  <rect width=\"14\" height=\"14\" x=\"8\" y=\"8\" rx=\"2\" ry=\"2\" />\n  <path d=\"M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2\" />\n</svg>";
    const feedback = document.createElement('span'); feedback.className = 'copy-feedback'; feedback.setAttribute('role', 'status');
    actions.append(button, feedback); node.after(actions);
    entry = {text:'', actions, button, feedback, timer:null}; answerCopies.set(node, entry);
    button.onclick = guard(async () => {
      await copyResult(entry.text);
      clearTimeout(entry.timer); feedback.textContent = t('chat.copied');
      entry.timer = setTimeout(() => { feedback.textContent = ''; }, 1600);
    });
  }
  entry.text = text;
  entry.actions.hidden = !text;
}

let preparingSend = false;
async function send() {
  if (busy || preparingSend) return;
  preparingSend = true;
  try { await sendPrepared(); } finally { preparingSend = false; }
}
async function sendPrepared() {
  await flushSettings();
  const prompt = $('prompt').value.trim();
  if (!prompt) return;
  if (needsNewConversation) { await resetConversation(); clearOutput(); needsNewConversation = false; }
  followOutput = true;
  activeID = crypto.randomUUID();
  submittedPrompt = prompt;
  output = '';
  const turn = document.createElement('section');
  turn.className = 'turn';
  const question = document.createElement('div');
  question.className = 'question'; question.dir = 'auto';
  question.textContent = prompt;
  answerNode = document.createElement('div');
  answerNode.dir = 'auto'; answerNode.className = 'answer pending';
  answerNode.hidden = true;
  turn.append(question);
  createThinking(turn);
  turn.append(answerNode);
  $('result').append(turn);
  $('resultArea').hidden = false;
  $('prompt').value = '';
  $('prompt').placeholder = t('chat.followup');
  $('composer').classList.add('followup');
  setBusy(true);
  renderThinking();
  status('');
  scrollOutput();
  try { await startRequest(activeID, prompt); }
  catch (e) { finishThinking(); thinking = null; turn.remove(); $('prompt').value = prompt; setBusy(false); activeID = null; throw e; }
}
$('prompt').onkeydown = e => {
  if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && e.keyCode !== 229) {
    e.preventDefault();
    if (busy) { status(t('chat.draftHint')); $('status').hidden = false; fit(); return; }
    guard(send)();
  }
};
window.cancelGeneration = guard(async () => { await stopRequest(); });
function clearOutput() {
  pendingAnswerRender = null; pauseOutputFollow(); followOutput = true; previousScrollTop = 0;
  finishThinking(); thinking = null;
  closeQuestion();
  resetPanelSize = true; lastHeight = 0;
  output = '';
  $('result').textContent = '';
  $('resultArea').hidden = true;
  $('prompt').value = '';
  $('prompt').placeholder = t('chat.prompt');
  $('composer').classList.remove('followup');
  status(''); window.focusPrompt(); fit();
}
window.expireConversation = () => {
  activeID = null; pendingClear = false; answerNode = null; submittedPrompt = '';
  setBusy(false); page('ask'); clearOutput();
};
let questionPanel = null, questionID = '';
let lastDialogReply = null, lastQuestionHistory = null;
function closeQuestion() {
  if (questionPanel?.isConnected) {
    const question = document.createElement('div'); question.className = 'answer tool-question';
    question.textContent = questionPanel.querySelector('.agent-question-title').textContent;
    const message = questionPanel.querySelector('p');
    if (message) question.textContent += '\n' + message.textContent;
    questionPanel.replaceWith(question);
    lastQuestionHistory = question;
  }
  questionPanel = null; questionID = ''; fit();
}
function showQuestion(d) {
  closeQuestion();
  // A select followed immediately by input with the same prompt is one dialog flow.
  if(lastDialogReply?.method==='select' && d.Method==='input' && lastDialogReply.title===d.Title) {
    lastDialogReply.bubble?.remove();
    lastQuestionHistory?.remove();
  }
  lastDialogReply=null; questionID = d.ID;
  const panel = document.createElement('section'); panel.className = 'agent-question'; panel.setAttribute('aria-label', t('question.title')); questionPanel = panel;
  const heading = document.createElement('div'); heading.className = 'agent-question-title'; heading.textContent = d.Title; panel.append(heading);
  if (d.Message) { const message = document.createElement('p'); message.textContent = d.Message; panel.append(message); }
  const error = document.createElement('div'); error.className = 'error'; error.setAttribute('role','status');
  async function reply(answer, label) {
    // Insert the user's answer before RPC can deliver the next question or text.
    let bubble;
    if (!answer.cancelled) {
      bubble = document.createElement('div'); bubble.className = 'question'; bubble.dir = 'auto'; bubble.textContent = label;
      panel.after(bubble); fit(); scrollOutput();
    }
    lastDialogReply={method:d.Method,title:d.Title,bubble};
    panel.querySelectorAll('button,input,textarea').forEach(el=>el.disabled=true);
    try {
      await answerQuestion(d.ID, answer);
      if (questionID === d.ID) closeQuestion();
    } catch(e) { bubble?.remove(); error.textContent = displayMessage(e.message || String(e),true); panel.querySelectorAll('button,input,textarea').forEach(el=>el.disabled=false); }
  }
  function button(label, action) { const b=document.createElement('button'); b.type='button'; b.textContent=label; b.onclick=action; panel.append(b); return b; }
  function customInput() {
    if(panel.querySelector('textarea'))return;
    const input=document.createElement('textarea'); input.rows=2; input.placeholder=d.Placeholder ? displayMessage(d.Placeholder) : t('question.answer'); input.value=d.Prefill || ''; input.setAttribute('aria-label',d.Title); panel.append(input);
    const submit=()=>{ if(input.value.trim()) reply({value:input.value.trim()},input.value.trim()); };
    input.onkeydown=e=>{if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing&&e.keyCode!==229){e.preventDefault();submit();}};
    button(t('common.submit'),submit);
    input.focus();fit();scrollOutput();
  }
  if (d.Method === 'select') {
    for (const option of d.Options || []) button(option,()=>reply({value:option},option));
  }
  else if (d.Method === 'confirm') { button(t('common.confirm'),()=>reply({confirmed:true},t('common.confirm'))); button(t('common.decline'),()=>reply({confirmed:false},t('common.decline'))); }
  else customInput();
  button(t('common.cancel'),()=>reply({cancelled:true},'')).className='quiet'; panel.append(error);
  const turn = answerNode.parentNode;
  if (answerNode.classList.contains('pending')) { answerCopies.get(answerNode)?.actions.remove(); answerNode.remove(); }
  turn.append(panel);
  // Streaming after the tool gets its own message, following the user's reply.
  answerNode = document.createElement('div'); answerNode.dir = 'auto'; answerNode.className = 'answer pending'; answerNode.hidden = true;
  turn.append(answerNode); output = '';
  fit(); scrollOutput();
  panel.querySelector('textarea,button')?.focus();
}
window.receive = e => {
  if (e.id !== activeID) return;
  if (e.kind.startsWith('thinking_')) { receiveThinking(e); return; }
  if (e.kind === 'question') { settleActivity(); showQuestion(JSON.parse(e.text)); return; }
  if (e.kind === 'question_closed') { if(questionID === e.text) { closeQuestion(); if (thinking) { thinking.waiting = true; renderThinking(); } } return; }
  if (e.kind === 'tool_done' || e.kind === 'tool_error') { lastDialogReply=null; receiveToolProgress(e); return; }
  if (e.kind === 'search') {
    receiveToolProgress(e);
    if (pendingClear) return;
    output = '';
    answerNode.hidden = true;
    answerNode.textContent = '';
    updateAnswerCopy(answerNode, '');
    answerNode.classList.add('pending');
    $('status').hidden = true;
    fit(); scrollOutput(); return;
  }
  if (e.kind === 'delta') {
    settleActivity();
    $('status').hidden = true;
    if (!pendingClear) {
      answerNode.hidden = false;
      output += e.text;
      updateAnswerCopy(answerNode, output);
      answerNode.classList.remove('pending');
      pendingAnswerRender = {node:answerNode, html:e.html, text:output};
      renderPendingAnswer();
      fit(); scrollOutput();
    }
    return;
  }
  settleActivity();
  closeQuestion();
  setBusy(false);
  activeID = null;
  if (pendingClear) { pendingClear = false; clearOutput(); return; }
  answerNode.classList.remove('pending');
  if (e.kind === 'error' || e.kind === 'stopped') {
    if (thinking && !thinking.details.hidden) thinking.preview.textContent = e.kind === 'error' ? t('chat.toolFailed') : displayMessage(e.text);
    if (!output) answerNode.textContent = '';
    if (!$('prompt').value.trim()) $('prompt').value = submittedPrompt;
    status(e.text, true);
  } else status('');
  fit();
};
window.copyAnswer = guard(async () => { await copyResult(output); });
window.newQuestion = guard(async () => {
  await resetConversation();
  if (busy) pendingClear = true;
  else activeID = null;
  clearOutput();
});
$('closeChat').onclick = guard(() => hideApp());
document.addEventListener('keydown', e => {
  if (e.key !== 'Escape' || e.isComposing || e.defaultPrevented) return;
  e.preventDefault();
  if (e.repeat) return;
  if (!$('settings').hidden) returnFromSettings();
  else guard(() => hideApp())();
});
