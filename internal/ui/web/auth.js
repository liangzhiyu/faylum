'use strict';

let codexState = {loggedIn:false,models:[]}, codexBusy = false, codexChecked = false, codexCancelled = false;
function updateAuthSource() {
  const codex = $('authProvider').value === 'openai-codex';
  document.querySelectorAll('[name=modelSource]').forEach(input=>{input.checked=input.value===$('authProvider').value;});
  $('customModel').hidden = codex; $('codexModelPanel').hidden = !codex;
  fit();
}
function renderCodexStatus() {
  const placeholder = $('codexModel').querySelector('option[value=""]');if(placeholder)placeholder.textContent=t('auth.selectModel');
  $('codexStatus').textContent = t(codexBusy ? 'auth.waiting' : codexState.loggedIn ? 'auth.connected' : 'auth.disconnected');
  $('codexModel').disabled=!codexState.loggedIn;
  $('codexModelHint').hidden=codexState.loggedIn;
  $('codexLogin').hidden = codexBusy || codexState.loggedIn;
  $('codexLogout').hidden = codexBusy || !codexState.loggedIn;
  $('codexCancel').hidden = !codexBusy;
}
function setCodexState(state) {
  codexState = state; codexChecked = true;
  const selected = $('codexModel').value || config.codexModel;
  $('codexModel').replaceChildren();
  const placeholder = document.createElement('option'); placeholder.value='';placeholder.textContent=t('auth.selectModel');$('codexModel').append(placeholder);
  for(const model of state.models || []) { const option=document.createElement('option');option.value=model.id;option.textContent=model.name || model.id;$('codexModel').append(option); }
  if(selected && !(state.models || []).some(m=>m.id===selected)) { const option=document.createElement('option');option.value=selected;option.textContent=selected;$('codexModel').append(option); }
  $('codexModel').value=selected || '';
  renderCodexStatus();
}
async function refreshCodex() {
  if($('authProvider').value!=='openai-codex' || codexBusy || codexChecked)return;
  await runCodexAuth('status');
}
async function runCodexAuth(action) {
  if(codexBusy)return;
  codexBusy=true;codexCancelled=false;renderCodexStatus();
  $('codexInteraction').replaceChildren();$('codexInteraction').hidden=true;
  try {
    if(action!=='status')await flushSettings();
    setCodexState(await codexAuth(action));
    if(action!=='status' || codexState.loggedIn)settingsStatus(t('save.auto'));
    if(action!=='status')needsNewConversation=true;
  } catch(e) { codexChecked=false;if(!codexCancelled)settingsStatus(e.message || String(e),true);else settingsStatus(t('save.auto')); }
  finally { codexBusy=false;$('codexInteraction').replaceChildren();$('codexInteraction').hidden=true;renderCodexStatus();fit(); }
}
$('codexLogin').onclick=()=>runCodexAuth('login');
$('codexLogout').onclick=()=>runCodexAuth('logout');
$('codexCancel').onclick=()=>{codexCancelled=true;cancelCodexAuth().catch(e=>settingsStatus(e.message,true));};
window.onCodexAuth = ({event,prompt}) => {
  const area=$('codexInteraction');area.hidden=false;
  if(event?.type==='auth_url') {
    const button=document.createElement('button');button.type='button';button.textContent=t('auth.browser');
    button.onclick=()=>openLink(event.url).catch(e=>settingsStatus(e.message,true));
    area.append(button);button.click();
  } else if(event?.type==='device_code') {
    const text=document.createElement('p');text.textContent=event.userCode;area.append(text);
    const button=document.createElement('button');button.type='button';button.textContent=t('auth.browser');button.onclick=()=>openLink(event.verificationUri);area.append(button);
  } else if(prompt) {
    area.querySelector('.auth-prompt')?.remove();
    const panel=document.createElement('div');panel.className='auth-prompt';
    const label=document.createElement('label');label.textContent=prompt.title;panel.append(label);
    const answer=async value=>{try{await answerCodexAuth(prompt.id,value,false);panel.remove();}catch(e){settingsStatus(e.message,true);}};
    if(prompt.method==='select')for(const option of prompt.options || []) {const button=document.createElement('button');button.type='button';button.textContent=option;button.onclick=()=>answer(option);panel.append(button);}
    else {const input=document.createElement('input');input.autocomplete='off';input.placeholder=prompt.placeholder || '';input.dir='ltr';label.append(input);const button=document.createElement('button');button.type='button';button.textContent=t('auth.continue');button.onclick=()=>answer(input.value);input.onkeydown=e=>{if(e.key==='Enter'){e.preventDefault();e.stopPropagation();answer(input.value);}};panel.append(button);}
    area.append(panel);
  }
  fit();
};
