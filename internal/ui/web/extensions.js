'use strict';

const builtinTools = [
  ['read', 'tools.read'], ['grep', 'tools.grep'], ['find', 'tools.find'], ['ls', 'tools.ls'],
  ['write', 'tools.write'], ['edit', 'tools.edit'], ['bash', 'tools.bash']
];
let extensionPaths = [], disabledExtensions = new Set();
let managedPackages = [], packageResources = [], packageBusy = false;
let extensionDetail = null, searchExtensionPath = '';
function showExtensionSettings(detail) {
 closeExtensionMenu();extensionDetail=detail;
 const search=detail.kind==='search';
 const path=search?searchExtensionPath:detail.path;
 const meta=search?{name:'Tavily',description:t('extensions.search')}:extensionMetadata[path] || {};
 $('extensionList').hidden=true;$('searchConfig').hidden=false;
 $('extensionDetailName').textContent=meta.name || detail.name || path.split('/').filter(Boolean).pop();
 $('extensionDetailDescription').textContent=meta.description || '';
 $('extensionDetailDescription').hidden=!meta.description;
 $('extensionDetailMeta').textContent=[meta.version,meta.author,detail.source].filter(Boolean).join(' · ');
 $('extensionDetailMeta').hidden=!$('extensionDetailMeta').textContent;
 $('extensionDetailLocation').hidden=!path;
 $('extensionDetailPath').textContent=extensionDisplayPath(path || '');$('extensionDetailPath').title=path || '';
 $('changeExtensionPath').hidden=detail.kind!=='local';
 $('searchFields').hidden=!search;$('extensionConfigNote').hidden=search;
 $('settingsContent').scrollTop=0;$('backExtensions').focus();fit();
}
function showSearchConfig(open) {
 if(open){showExtensionSettings({kind:'search'});return;}
 closeExtensionMenu();extensionDetail=null;
 $('extensionList').hidden=false;$('searchConfig').hidden=true;
 $('settingsContent').scrollTop=0;$('addPackage').focus();fit();
}
$('changeExtensionPath').onclick=async()=>{
 const detail=extensionDetail;if(detail?.kind!=='local')return;
 await pickExtension(detail.index);
 showExtensionSettings({...detail,path:extensionPaths[detail.index]});
};
$('searchKeyHelp').onclick = guard(() => openLink('https://app.tavily.com/home'));
$('configureSearch').onclick = () => openExtensionMenu($('configureSearch'), [
  {label:t('extensions.details'), action:()=>showSearchConfig(true)},
  {label:t($('webSearch').checked ? 'extensions.turnOff' : 'extensions.turnOn'), action:()=>{ $('webSearch').checked = !$('webSearch').checked; renderExtensions(false); changedSettings(true); }},
  {label:t('extensions.remove'),destructive:true,action:()=>{config.searchRemoved=true;$('webSearch').checked=false;renderExtensions(false);changedSettings(true);}}
]);
$('backExtensions').onclick = () => showSearchConfig(false);
let extensionMenu = null, extensionMenuTrigger = null;
function closeExtensionMenu(restoreFocus = false) {
  const trigger = extensionMenuTrigger;
  extensionMenu?.remove(); extensionMenu = null; extensionMenuTrigger = null;
  trigger?.setAttribute('aria-expanded', 'false');
  if (restoreFocus && trigger?.isConnected) trigger.focus();
}
function openExtensionMenu(trigger, actions) {
  const wasOpen = extensionMenuTrigger === trigger;
  closeExtensionMenu();
  if (wasOpen) return;
  const menu = document.createElement('div'); menu.className = 'extension-menu'; menu.setAttribute('role','menu'); menu.setAttribute('aria-label',t('extensions.actions'));
  extensionMenu = menu; extensionMenuTrigger = trigger; trigger.setAttribute('aria-expanded','true');
  for (const item of actions) {
    const button=document.createElement('button'); button.type='button'; button.textContent=item.label; button.setAttribute('role','menuitem');
    if(item.destructive)button.className='destructive';
    button.onclick=()=>{closeExtensionMenu(true);item.action();}; menu.append(button);
  }
  document.body.append(menu);
  const rect=trigger.getBoundingClientRect();
  menu.style.left=Math.max(8,Math.min(innerWidth-menu.offsetWidth-8,rect.right-menu.offsetWidth))+'px';
  menu.style.top=Math.max(8,rect.bottom+menu.offsetHeight+6<innerHeight?rect.bottom+4:rect.top-menu.offsetHeight-4)+'px';
  menu.onkeydown=e=>{
    const items=[...menu.querySelectorAll('button')], index=items.indexOf(document.activeElement);
    let next;
    if(e.key==='ArrowDown')next=(index+1)%items.length;
    if(e.key==='ArrowUp')next=(index+items.length-1)%items.length;
    if(e.key==='Home')next=0;
    if(e.key==='End')next=items.length-1;
    if(next!==undefined){e.preventDefault();items[next].focus();}
    if(e.key==='Tab')closeExtensionMenu(true);
  };
  menu.querySelector('button').focus();
}
document.addEventListener('pointerdown',e=>{
  if(extensionMenu && !extensionMenu.contains(e.target) && !extensionMenuTrigger.contains(e.target))closeExtensionMenu();
},true);
window.addEventListener('blur',()=>closeExtensionMenu());
document.addEventListener('keydown',e=>{
  if(e.key==='Escape' && extensionMenu){e.preventDefault();e.stopImmediatePropagation();closeExtensionMenu(true);}
},true);
document.addEventListener('scroll',()=>{if(extensionMenu)closeExtensionMenu();},true);
window.addEventListener('resize',()=>closeExtensionMenu());
function renderTools(selected) {
  const enabled = new Set(selected.map(name=>name.toLowerCase()));
  $('agentTools').replaceChildren();
  for(const [groupKey,names] of [['tools.readGroup',['read','grep','find','ls']],['tools.writeGroup',['write','edit']],['tools.commandGroup',['bash']]]) {
    const group=document.createElement('fieldset');group.className='tool-group';
    const legend=document.createElement('legend');legend.textContent=t(groupKey);group.append(legend);
    const options=document.createElement('div');options.className='tool-group-options';group.append(options);
    for (const name of names) {
      const label = document.createElement('label'), input = document.createElement('input');
      input.type = 'checkbox'; input.value = name; input.checked = enabled.has(name);
      const text = document.createElement('span'); text.textContent = t(builtinTools.find(tool=>tool[0]===name)[1]);
      label.append(input, text); options.append(label);
    }
    $('agentTools').append(group);
  }
}
let extensionMetadata = {};
let metadataRequest = 0;
async function refreshExtensionMetadata() {
 if (typeof getExtensionMetadata !== "function") return;
 const request = ++metadataRequest;
 try {
  const data = await getExtensionMetadata([...extensionPaths, ...managedPackages.map(p=>p.installedPath).filter(Boolean)]);
  if (request !== metadataRequest) return;
  const next = data || {};
  if (JSON.stringify(next) === JSON.stringify(extensionMetadata)) return;
  extensionMetadata = next;
  if (!extensionMenu) renderExtensions();
 } catch {}
}
function extensionDisplayPath(path) {
  return path.replace(/^\/Users\/[^/]+(?=\/|$)/, '~').replace(/^\/home\/[^/]+(?=\/|$)/, '~');
}

function appendExtensionSubtitle(title,description,path) {
 const subtitle=document.createElement('small');
 subtitle.className=description?'extension-description':'extension-location';
 subtitle.textContent=description || compactExtensionPath(path);
 subtitle.title=description || path;
 if(!description)subtitle.dir='ltr';
 title.append(subtitle);
}
function compactExtensionPath(path) {
 const compact=extensionDisplayPath(path),parts=compact.split('/');
 return compact.length>48 && parts.length>3 ? parts[0]+'/…/'+parts.slice(-2).join('/') : compact;
}

function renderExtensions(refresh = true) {
  closeExtensionMenu();
  $('tavilyCard').hidden=!!config.searchRemoved;
  $('searchDisabled').hidden = $('webSearch').checked;
  $('searchDisabled').textContent = t('extensions.disabled');
  renderPackages();
  $('agentExtensions').replaceChildren();
  extensionPaths.forEach((path, index) => {
    if(packageResources.some(r=>r.path===path && r.metadata.origin==='package' && r.metadata.scope==='user' && managedPackages.some(p=>p.source===r.metadata.source)))return;
    const card = document.createElement('div'); card.className = 'extension-card';
    const row = document.createElement('div'); row.className = 'extension-summary';
    const title = document.createElement('div');title.className = 'extension-title';title.title = path;
    const meta = extensionMetadata[path];
    const name = document.createElement('span'); name.className = 'extension-name';
    name.textContent = meta?.name || path.split('/').filter(Boolean).pop() || path;
    name.title = name.textContent;
    const heading=document.createElement('div');heading.className='extension-heading';heading.append(name);title.append(heading);
    appendExtensionSubtitle(title,meta?.description,path);
    title.title = [meta?.description,meta?.version,meta?.author,path].filter(Boolean).join(' · ');
    if (disabledExtensions.has(path)) { const state=document.createElement('span');state.className='extension-state';state.textContent=t('extensions.disabled');heading.append(state); }
    const more = document.createElement('button'); more.type = 'button'; more.className = 'quiet extension-more'; more.textContent = '⋯';
    more.setAttribute('aria-label', t('extensions.actions') + ': ' + path); more.setAttribute('aria-haspopup', 'menu'); more.setAttribute('aria-expanded', 'false');
    more.onclick = () => openExtensionMenu(more, [
      {label:t('extensions.details'), action:()=>showExtensionSettings({kind:'local',index,path})},
      {label:t(disabledExtensions.has(path) ? 'extensions.turnOn' : 'extensions.turnOff'), action:()=>{ if(disabledExtensions.has(path))disabledExtensions.delete(path);else disabledExtensions.add(path);renderExtensions(false);changedSettings(true); }},
      {label:t('extensions.remove'), destructive:true, action:()=>{disabledExtensions.delete(path); extensionPaths.splice(index,1); renderExtensions(); changedSettings(true);}}
    ]);
    row.append(title, more); card.append(row); $('agentExtensions').append(card);
  });
  updateExtensionListVisibility();
  fit();
  if (refresh) refreshExtensionMetadata();
}
async function pickExtension(index) {
  try {
    const folder = await chooseWorkingDirectory(extensionPaths[index] || '');
    if (!folder) return;
    if (extensionPaths.includes(folder) && extensionPaths[index] !== folder) return;
    if (index === undefined) extensionPaths.push(folder); else {
      if (disabledExtensions.delete(extensionPaths[index])) disabledExtensions.add(folder);
      extensionPaths[index] = folder;
    }
    renderExtensions(); changedSettings(true);
    if(index === undefined)showPackageInstaller(false);
  } catch (e) { settingsStatus(e.message || String(e), true); }
}

function renderPackages() {
 $('managedPackages').replaceChildren();
 for(const pkg of managedPackages) {
  const resources=packageResources.filter(r=>r.metadata.origin==='package' && r.metadata.scope==='user' && r.metadata.source===pkg.source);
  const paths=resources.map(r=>r.path);
  const disabled=paths.length>0 && paths.every(path=>!extensionPaths.includes(path)||disabledExtensions.has(path));
  const card=document.createElement('div');card.className='extension-card';
  const row=document.createElement('div');row.className='extension-summary';
  const title=document.createElement('div');title.className='extension-title';
  const heading=document.createElement('div');heading.className='extension-heading';
  const name=document.createElement('span');name.className='extension-name';
  const meta=extensionMetadata[pkg.installedPath];
  name.textContent=meta?.name || pkg.source.replace(/^npm:/,'');name.title=name.textContent;heading.append(name);
  if(disabled){const badge=document.createElement('span');badge.className='extension-state';badge.textContent=t('packages.extensionsDisabled');heading.append(badge);}
  title.append(heading);
  appendExtensionSubtitle(title,meta?.description,pkg.source);
  title.title=[meta?.description,pkg.source,pkg.installedPath].filter(Boolean).join(' · ');
  const more=document.createElement('button');more.type='button';more.className='quiet extension-more';more.textContent='⋯';more.disabled=packageBusy;
  more.setAttribute('aria-label',t('extensions.actions')+': '+name.textContent);more.setAttribute('aria-haspopup','menu');more.setAttribute('aria-expanded','false');
  more.onclick=()=>{
   const actions=[{label:t('extensions.details'),action:()=>showExtensionSettings({kind:'package',path:pkg.installedPath || '',source:pkg.source,name:meta?.name || pkg.source})},{label:t('packages.update'),action:()=>runPackageOperation('update',pkg.source)}];
   if(paths.length)actions.push({label:t(disabled?'extensions.turnOn':'extensions.turnOff'),action:()=>{for(const path of paths){if(!extensionPaths.includes(path))extensionPaths.push(path);if(disabled)disabledExtensions.delete(path);else disabledExtensions.add(path);}renderExtensions(false);changedSettings(true);}});
   actions.push({label:t('extensions.remove'),destructive:true,action:()=>runPackageOperation('remove',pkg.source)});
   openExtensionMenu(more,actions);
  };
  row.append(title,more);card.append(row);$('managedPackages').append(card);
 }
 updateExtensionListVisibility();
}
function updateExtensionListVisibility() {
 $('allExtensions').hidden=!!config.searchRemoved&&!$('managedPackages').children.length&&!$('agentExtensions').children.length;
}
function showPackageInstaller(open) {
 $('packageInstaller').hidden=!open;
 (open ? $('packageSource') : $('addPackage')).focus();
 fit();
}
$('addPackage').onclick=()=>openExtensionMenu($('addPackage'),[
 {label:t('packages.link'),action:()=>showPackageInstaller(true)},
 {label:t('packages.local'),action:()=>{showPackageInstaller(false);pickExtension();}}
]);
$('closePackageInstaller').onclick=()=>showPackageInstaller(false);
$('installPackage').onclick=()=>runPackageOperation('install',$('packageSource').value);
$('packageSource').onkeydown=e=>{if(e.key==='Enter'&&!e.isComposing){e.preventDefault();e.stopPropagation();$('installPackage').click();}};
$('cancelPackage').onclick=async()=>{try{await cancelPackageOperation();}catch(e){settingsStatus(e.message || String(e),true);}};
async function runPackageOperation(action,source) {
 if(packageBusy)return;
 source=source.trim();if(!source){$('packageSource').focus();return;}
 packageBusy=true;
 try {
  await flushSettings();
  $('packageProgress').hidden=false;$('packageProgressText').textContent=t('packages.running');
  $('settingsContent').inert=true;
  // Keep cancellation available outside the inert settings content.
  $('settingsForm').insertBefore($('packageProgress'),document.querySelector('.settings-footer'));
  fit();
  await managePackage(action,source);
  needsNewConversation=true;
  if(action==='install'){$('packageSource').value='';showPackageInstaller(false);}
  settingsStatus(t('save.saved'));
 }catch(e){settingsStatus(e.message || String(e),true);}
 finally {
  // Refresh even on cancellation: native package operations can partially complete.
  try {
   const state=await getConfig();config=state.config;
   managedPackages=state.packages || [];packageResources=state.resources || [];
   disabledExtensions=new Set(config.agent?.disabledExtensions || []);
   extensionPaths=[...new Set([...(config.agent?.extensions || []),...disabledExtensions])];
  }catch(e){settingsStatus(e.message || String(e),true);}
  packageBusy=false;$('settingsContent').inert=false;$('packageProgress').hidden=true;
  $('extensionList').prepend($('packageProgress'));renderExtensions();
 }
}
