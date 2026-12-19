'use strict';

let catalogs = {}, languages = [], preferredLocales = [], locale = 'en';
function t(key, args = {}) {
  let value = catalogs[locale]?.[key] || catalogs.en?.[key] || key;
  for (const [name, text] of Object.entries(args)) value = value.split('{'+name+'}').join(String(text));
  return value;
}
function matchLocale(tag) {
  const code=String(tag).toLowerCase().replaceAll('_','-'), base=code.split('-')[0];
  if(base==='zh')return /hant|-(tw|hk|mo)/.test(code)?'zh-TW':'zh-CN';
  if(base==='pt')return 'pt-BR';if(base==='iw')return 'he';if(base==='in')return 'id';
  return catalogs[base]?base:null;
}
function resolveLocale(selected) {
  if(selected && selected!=='auto')return matchLocale(selected)||'en';
  for(const tag of preferredLocales){const code=matchLocale(tag);if(code)return code;}
  return 'en';
}
const keysByText = new Map();
function displayMessage(value, error=false) {
  const text=String(value ?? '');
  const marker='__FAYLUM_I18N__:', index=text.indexOf(marker);
  if(index>=0) {try {const m=JSON.parse(text.slice(index+marker.length));if(locale==='zh-CN'&&m.args?.original)m.args.detail=m.args.original;return t(m.key,m.args);}catch{}}
  const key=keysByText.get(text);if(key)return t(key);
  return error && text ? t('error.general',{detail:text}) : text;
}
function initializeLocale(data) {
  if (data) {
    catalogs=data.catalogs; languages=data.languages; preferredLocales=data.preferred || navigator.languages;
    keysByText.clear();
    for (const messages of Object.values(catalogs)) {
      for (const [key, text] of Object.entries(messages)) {
        if (!keysByText.has(text)) keysByText.set(text, key);
      }
    }
  }
  locale=resolveLocale(config.language);
  for(const [id,key] of [['language','language.system']]) {
    const select=$(id);select.replaceChildren();
    const automatic=document.createElement('option');automatic.value='auto';automatic.dataset.i18n=key;select.append(automatic);
    for(const language of languages){const option=document.createElement('option');option.value=language.code;option.textContent=language.name;select.append(option);}
    select.value=config[id] || 'auto';
  }
}
function applyLocale() {
  if(settingsLoaded)renderShortcut();
  closeExtensionMenu();
  document.documentElement.lang=locale;
  document.documentElement.dir=languages.find(l=>l.code===locale)?.rtl?'rtl':'ltr';
  document.querySelectorAll('[data-i18n]').forEach(el=>{if(el.dataset.i18n)el.textContent=t(el.dataset.i18n);});
  for(const attr of ['placeholder','aria-label','title'])document.querySelectorAll('[data-i18n-'+attr+']').forEach(el=>{
    el.setAttribute(attr,t(el.getAttribute('data-i18n-'+attr),{name:el.dataset.i18nName || ''}));
  });
  $('prompt').placeholder=t($('resultArea').hidden?'chat.prompt':'chat.followup');
  if(config){
    const p=config.providers[config.selectedProvider];
    $('apiKey').placeholder=p.hasKey?'••••••••':t('model.keyPlaceholder');
    $('searchKey').placeholder=hasSearchKey?'••••••••':t('search.keyPlaceholder');
  }
  if(settingsLoaded){
    renderCodexStatus();
    const selected=[...$('agentTools').querySelectorAll('input:checked')].map(i=>i.value);renderTools(selected);
    renderExtensions();
  }
  fit();
}
