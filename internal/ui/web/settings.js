'use strict';

let settingsLoaded = false;
window.openSettings = async () => {
  page("settings");
  if(typeof getConfig==='function') {
    try {
      if(settingsLoaded && revision!==savedRevision) await flushSettings();
      const state=await getConfig();
      searchExtensionPath=state.searchExtensionPath || '';
      if(state.shared){config=state.config;hasSearchKey=state.hasSearchKey;managedPackages=state.packages || [];packageResources=state.resources || [];settingsLoaded=false;}
    } catch(e){settingsStatus(e.message || String(e),true);page('settings');return;}
  }
  if (settingsLoaded) { refreshExtensionMetadata(); page("settings"); if(!codexBusy)codexChecked=false; refreshCodex(); return; }
  settingsLoaded = true;
  const p = config.providers[config.selectedProvider];
  renderProviderChoice();
  $('authProvider').value = config.authProvider || 'custom';
  updateAuthSource();
  $('language').value = config.language || 'auto';
  $('baseURL').value = p.baseUrl;
  $('apiKey').value = '';
  $('apiKey').placeholder = p.hasKey ? '••••••••' : t('model.keyPlaceholder');
  $('modelName').value = config.selectedModel || '';
  $('system').value = p.system || '';
  $('hotkey').value = config.hotkey; renderShortcut();
  $('webSearch').checked = !!config.webSearch;
  $('searchKey').value = '';
  $('searchKey').placeholder = hasSearchKey ? '••••••••' : t('search.keyPlaceholder');
  $('searchMaxCalls').value = config.search?.maxCalls ?? 3;
  $('searchMaxResults').value = config.search?.maxResults || 5;
  $('searchDepth').value = config.search?.depth || 'basic';
  $('sessionTimeout').value = String(config.sessionTimeoutMinutes ?? 10);
  $('workingDirectory').value = config.agent?.workingDirectory || '';
  renderTools(config.agent?.tools ?? builtinTools.map(([name]) => name));
  disabledExtensions = new Set(config.agent?.disabledExtensions || []);
  extensionPaths = [...new Set([...(config.agent?.extensions || []), ...disabledExtensions])]; renderExtensions();
  let lastTab;try {lastTab=localStorage.getItem('settingsTab');}catch{}
  selectTab(lastTab || ((config.authProvider==='openai-codex'?config.codexModel:config.selectedModel)?'general':'model'));
  page('settings');
  refreshCodex();
};
let selectedTab='general';const tabScroll={};
function selectTab(name, focus = false) {
  closeExtensionMenu();
  $('extensionList').hidden = false;
  $('searchConfig').hidden = true;
  if(shortcutRecording)finishShortcut();
  if(!['general','model','agent','extensions'].includes(name))name='general';
  tabScroll[selectedTab]=$('settingsContent').scrollTop;selectedTab=name;
  try{localStorage.setItem('settingsTab',name);}catch{}
  document.querySelectorAll('[data-tab]').forEach(tab => {
    const selected = tab.dataset.tab === name;
    tab.setAttribute('aria-selected', String(selected)); tab.tabIndex = selected ? 0 : -1;
    $(tab.getAttribute('aria-controls')).hidden = !selected;
    if (selected && focus) tab.focus();
  });
  $('settingsContent').scrollTop = tabScroll[name] || 0; fit();
}
const tabs = [...document.querySelectorAll('[data-tab]')];
tabs.forEach((tab, index) => {
  tab.onclick = () => selectTab(tab.dataset.tab);
  tab.onkeydown = e => {
    let next;
    const rtl = document.documentElement.dir === 'rtl';
    if (e.key === 'ArrowRight') next = (index + (rtl ? tabs.length - 1 : 1)) % tabs.length;
    if (e.key === 'ArrowLeft') next = (index + (rtl ? 1 : tabs.length - 1)) % tabs.length;
    if (e.key === 'Home') next = 0;
    if (e.key === 'End') next = tabs.length - 1;
    if (next !== undefined) { e.preventDefault(); selectTab(tabs[next].dataset.tab, true); }
  };
});
let shortcutRecording = false, shortcutReady = null;
function renderShortcut() {
  $('hotkey').textContent = shortcutRecording ? t('shortcut.press') : $('hotkey').value.split('+').map(key => ({cmd:'⌘',ctrl:'⌃',alt:'⌥',option:'⌥',shift:'⇧',space:'Space'}[key] || key.toUpperCase())).join(' ');
  $('hotkey').setAttribute('aria-pressed',String(shortcutRecording));
}
async function finishShortcut(value) {
  if(!shortcutRecording)return;
  shortcutRecording=false; $('hotkey').disabled=true; renderShortcut();
  try {
    await shortcutReady;
    await recordShortcut(false);
    if(value) {
      $('hotkey').value=value; renderShortcut();
      revision++; await flushSettings();
    }
    settingsStatus(t('save.auto'));
  } catch(e) {
    $('hotkey').value=config.hotkey;renderShortcut();
    settingsStatus(e.message || String(e),true);
  } finally { $('hotkey').disabled=false; }
}
$('hotkey').onclick = async () => {
  if(shortcutRecording){await finishShortcut();return;}
  shortcutRecording=true;renderShortcut();
  shortcutReady=recordShortcut(true);
  try {await shortcutReady;} catch(e) {shortcutRecording=false;renderShortcut();settingsStatus(e.message || String(e),true);}
};
$('hotkey').addEventListener('blur',()=>finishShortcut());
window.addEventListener('blur',()=>finishShortcut());
document.addEventListener('keydown',e=>{
  if(!shortcutRecording)return;
  if(e.key==='Tab'){finishShortcut();return;}
  e.preventDefault();e.stopImmediatePropagation();
  if(e.key==='Escape'){finishShortcut();return;}
  if(e.repeat || e.isComposing || ['Meta','Control','Alt','Shift'].includes(e.key))return;
  const key=e.code==='Space'?'space':/^Key[A-Z]$/.test(e.code)?e.code.slice(3).toLowerCase():/^Digit[0-9]$/.test(e.code)?e.code.slice(5):null;
  if(!key || !(e.metaKey || e.ctrlKey || e.altKey)){settingsStatus(t('shortcut.invalid'),true);return;}
  const parts=[];
  if(e.ctrlKey)parts.push('ctrl');if(e.altKey)parts.push('alt');if(e.shiftKey)parts.push('shift');if(e.metaKey)parts.push('cmd');
  finishShortcut([...parts,key].join('+'));
},true);
function returnFromSettings() {
  flushSettings().catch(() => {});
  // The ask page retains its launcher/conversation state while settings is open.
  window.openPrompt();
}
$('back').onclick = returnFromSettings;
$('closeSettings').onclick = async () => {
  try {
    closeExtensionMenu();
    if(shortcutRecording) await finishShortcut();
    await flushSettings();
    await hideApp();
  } catch(e) { settingsStatus(e.message || String(e),true); }
};
const pendingKeys = {apiKey:"", searchKey:""};
let revision = 0, savedRevision = 0, saveTimer, saveTask = null, needsNewConversation = false;
function settingsStatus(text, error = false) {
  text = displayMessage(text,error);
  $('settingsStatus').dataset.i18n = error ? '' : (keysByText.get(text) || '');
  $('settingsStatus').textContent = text;
  $('settingsStatus').classList.toggle('error', error);
}
function conversationConfig(c) {
  const p = c.providers[c.selectedProvider];
  return JSON.stringify([c.authProvider, c.codexModel, c.piProvider, c.piModel, c.selectedProvider, c.selectedModel, p.baseUrl, p.system || '', [c.agent?.workingDirectory || '', [...(c.agent?.tools || [])].sort(), [...(c.agent?.extensions || [])].sort()], !!c.webSearch, !!c.searchRemoved, [c.search?.maxCalls ?? 3,c.search?.maxResults || 5,c.search?.depth || 'basic']]);
}
function draftSettings() {
  const next = structuredClone(config); next.selectedProvider=$('providerChoice')?.value || next.selectedProvider; const p = next.providers[next.selectedProvider];
  p.models ??= [];
  p.baseUrl = $('baseURL').value.trim(); p.system = $('system').value.trim();
  next.authProvider = $('authProvider').value;
  next.codexModel = $('codexModel').value || next.codexModel || '';
  next.language = $('language').value;
  next.hotkey = $('hotkey').value.trim(); next.selectedModel = $('modelName').value.trim();
  if (next.authProvider === 'custom' && (!p.baseUrl || !$('baseURL').validity.valid)) throw Error(t('error.url'));
  if (next.authProvider === 'custom' && !next.selectedModel && p.models.length) throw Error(t('error.model'));
  for (const id of ['searchMaxCalls', 'searchMaxResults']) {
    if (!$(id).validity.valid) throw Error(t('error.search'));
  }
  next.agent = {workingDirectory:$('workingDirectory').value.trim(),tools:[...new Set([...$('agentTools').querySelectorAll('input:checked')].map(input=>input.value))],extensions:extensionPaths.filter(path=>!disabledExtensions.has(path)),disabledExtensions:extensionPaths.filter(path=>disabledExtensions.has(path))};
  next.webSearch = $('webSearch').checked;
  next.search = {maxCalls:Number($('searchMaxCalls').value),maxResults:Number($('searchMaxResults').value),depth:$('searchDepth').value};
  next.sessionTimeoutMinutes = Number($('sessionTimeout').value);
  if (next.selectedModel && !p.models.some(m => m.id === next.selectedModel)) p.models.push({id:next.selectedModel});
  const key = pendingKeys.apiKey, searchKey = pendingKeys.searchKey;
  if (key) p.apiKey = '';
  return {next, key, searchKey};
}
async function flushSettings() {
  clearTimeout(saveTimer);
  if (saveTask) { await saveTask; if (revision !== savedRevision) return flushSettings(); return; }
  if (revision === savedRevision) return;
  saveTask = (async () => {
    try {
      while (revision !== savedRevision) {
        const version = revision, {next, key, searchKey} = draftSettings();
        settingsStatus(t('save.saving'));
        await saveSettings(next, key, key ? 'replace' : 'keep', searchKey);
        const saved = await getConfig();
        needsNewConversation ||= conversationConfig(config) !== conversationConfig(saved.config) || !!key || !!searchKey;
        config = saved.config; hasSearchKey = saved.hasSearchKey; savedRevision = version;
        for (const [id, value, hasKey, placeholder] of [
          ['apiKey', key, config.providers[config.selectedProvider].hasKey, t('model.keyPlaceholder')],
          ['searchKey', searchKey, hasSearchKey, t('search.keyPlaceholder')]
        ]) {
          if (pendingKeys[id] === value) pendingKeys[id] = '';
          if (value && $(id).value.trim() === value) $(id).value = '';
          $(id).placeholder = hasKey ? '••••••••' : placeholder;
        }
      }
      settingsStatus(t('save.saved'));
    } catch (e) { settingsStatus(e.message || String(e), true); throw e; }
  })();
  try { await saveTask; } finally { saveTask = null; }
}
function changedSettings(immediate = false) {
  revision++; clearTimeout(saveTimer); settingsStatus(t('save.pending'));
  saveTimer = setTimeout(() => flushSettings().catch(() => {}), immediate ? 0 : 700);
}
$('settingsForm').onsubmit = e => { e.preventDefault(); flushSettings().catch(() => {}); };
$('settingsForm').addEventListener('input', e => {
  if (e.target.closest('#packageInstaller') || e.target.closest('#codexInteraction') || e.target.name==='modelSource') return;
  if (e.target.type !== 'password') changedSettings();
});
$('settingsForm').addEventListener('change', e => {
  if (e.target.closest('#packageInstaller') || e.target.closest('#codexInteraction')) return;
  if(e.target.name==='modelSource') { $('authProvider').value=e.target.value;updateAuthSource();refreshCodex(); }
  if (e.target.id === 'authProvider') { updateAuthSource(); refreshCodex(); }
  if (e.target.id === 'language') { locale = resolveLocale(e.target.value); applyLocale(); }
  if (e.target.type === 'password') pendingKeys[e.target.id] = e.target.value.trim();
  changedSettings(true);
});
$('chooseFolder').onclick = async () => {
  try {
    const folder = await chooseWorkingDirectory($('workingDirectory').value.trim() || defaultWorkingDirectory);
    if (folder) { $('workingDirectory').value = folder; changedSettings(true); }
  } catch (e) { settingsStatus(e.message || String(e), true); }
};

function renderProviderChoice() {
 const select=$('providerChoice'); if(!select)return;
 select.replaceChildren();for(const [id,p] of Object.entries(config.providers)){const o=document.createElement('option');o.value=id;o.textContent=p.name || id;select.append(o)}
 select.value=config.selectedProvider;$('providerChoiceRow').hidden=select.options.length<2;
}
$('providerChoice').onchange=()=>{
 const id=$('providerChoice').value,p=config.providers[id];
 // Keep the last saved config intact so changed selection reaches shared pi settings.
 $('baseURL').value=p.baseUrl;$('apiKey').value='';pendingKeys.apiKey='';$('apiKey').placeholder=p.hasKey?'••••••••':t('model.keyPlaceholder');
 $('modelName').value=p.models?.[0]?.id || '';changedSettings(true);
};

