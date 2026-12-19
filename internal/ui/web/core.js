'use strict';

const $ = id => document.getElementById(id);
let hasSearchKey = false, defaultWorkingDirectory = '';
let resetPanelSize = false;
let config, activeID = null, answerNode = null, output = '', submittedPrompt = '';
let busy = false, pendingClear = false, followOutput = true, lastHeight = 0;
function status(text, error = false) {
  text = displayMessage(text,error);
  $('status').textContent = String(text);
  $('status').classList.toggle('error', error);
  $('status').hidden = !error && !$('ask').hidden;
  fit();
}
function guard(fn) {
  return async (...args) => { try { await fn(...args); } catch (e) { status(e.message || e, true); } };
}
function page(name) {
  if(shortcutRecording)finishShortcut();
  closeExtensionMenu();
  for (const id of ['ask', 'settings']) $(id).hidden = id !== name;
  $('status').hidden = true;
  fit();
}
window.focusPrompt = () => { if (!$('ask').hidden) $('prompt').focus(); };
window.openPrompt = () => {
  if (!$('settings').hidden) {
    if ($('resultArea').hidden) { resetPanelSize = true; lastHeight = 0; }
    page('ask');
  }
  window.focusPrompt();
};
