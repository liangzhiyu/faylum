window.__checkDone=false;
(async()=>{
 const check=(v,m)=>{if(!v)throw Error(m)};
 await openSettings();selectTab('extensions');
 extensionPaths=['/Users/example/Library/Application Support/Faylum/extensions/ask-user-question','/Users/example/data/software/pi-extension/pi-memory'];
 extensionMetadata={};
 extensionMetadata[extensionPaths[1]]={name:'pi-memory',description:'Pi coding agent extension for memory with qmd-powered semantic search across daily logs, long-term memory, and more.'};
 renderExtensions(false);
 await new Promise(r=>setTimeout(r,100));
 const rows=[...document.querySelectorAll('#agentExtensions .extension-summary')];
 for(const row of rows){
  const title=row.querySelector('.extension-title'),menu=row.querySelector('.extension-more'),path=row.querySelector('.extension-location');
  check(!row.querySelector('.extension-switch'),'switch still shown');
  check(Math.abs(title.getBoundingClientRect().top-menu.getBoundingClientRect().top-5)<2,'menu not aligned');
  if(path)check(path.textContent.startsWith('~/')&&path.title.startsWith('/Users/'),'path abbreviation lost full path');
  check(row.querySelectorAll('.extension-title>small').length===1,'one subtitle per extension');
  check(row.scrollWidth<=row.clientWidth,'row overflows');
 }
 const description=rows[1].querySelector('.extension-description');
 check(description.clientHeight<=18&&description.title.includes('long-term'),'description not compact or lost tooltip');
 rows[1].querySelector('.extension-more').click();check(extensionMenu,'menu unavailable');
 document.body.dispatchEvent(new Event('pointerdown',{bubbles:true}));check(!extensionMenu,'menu does not dismiss');
 rows[1].querySelector('.extension-more').click();document.querySelectorAll('[role=menuitem]')[1].click();
 check(disabledExtensions.has(extensionPaths[1]),'disable menu failed');
 check(document.querySelector('#agentExtensions .extension-state'),'disabled state missing');
 $('configureSearch').click();document.querySelectorAll('[role=menuitem]')[1].click();
 check($('webSearch').checked&&$('searchDisabled').hidden,'Tavily enable menu failed');
 await flushSettings();check(window.__saved.c.webSearch&&!window.__saved.c.agent.extensions.includes(extensionPaths[1]),'menu changes not persisted');
 managedPackages=[{source:'npm:pi-extmgr',installedPath:'/tmp/pi-extmgr'}];extensionMetadata['/tmp/pi-extmgr']={name:'pi-extmgr',description:'Enhanced UX for managing local Pi extensions and community packages.'};renderPackages();
 window.__checkDone=true;
})().catch(e=>window.__checkError=String(e));true
