window.__checkDone=false;
(async()=>{
 const check=(v,m)=>{if(!v)throw Error(m)};
 await openSettings();selectTab('extensions');
 const path='/Users/example/extensions/pi-memory/index.ts';extensionPaths=[path];
 extensionMetadata[path]={name:'pi-memory',description:'Search daily notes and long-term memory.',version:'0.4.2',author:'jayzeng'};
 renderExtensions(false);
 document.querySelector('#agentExtensions .extension-more').click();document.querySelector('[role=menuitem]').click();
 check(!$('searchConfig').hidden&&$('searchFields').hidden,'local settings use shared detail page');
 check($('extensionDetailName').textContent==='pi-memory'&&!$('changeExtensionPath').hidden,'local metadata and change path');
 check($('extensionDetailPath').title===path,'full path retained');
 $('backExtensions').click();
 showExtensionSettings({kind:'package',path,name:'pi-memory'});
 check($('changeExtensionPath').hidden,'managed package source protected');
 $('backExtensions').click();
 searchExtensionPath='/Users/example/.pi/agent/faylum/tavily/index.ts';
 showSearchConfig(true);
 check(!$('searchFields').hidden&&$('extensionConfigNote').hidden,'search configuration inside shared detail page');
 check($('extensionDetailName').textContent==='Tavily'&&$('changeExtensionPath').hidden,'Tavily heading and managed path');
 check($('settingsContent').scrollWidth<=$('settingsContent').clientWidth,'detail fits window');
 window.__checkDone=true;
})().catch(e=>window.__checkError=String(e));true
