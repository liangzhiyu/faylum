window.__checkDone=false;
(async()=>{
 const check=(v,m)=>{if(!v)throw Error(m)};
 await openSettings();selectTab('extensions');
 const source='npm:example-pi-package',path='/tmp/example/index.ts';
 window.managePackage=async(action,s)=>{
  check(s===source,'source was altered');
  await new Promise(r=>setTimeout(r,30));
  if(action==='install'){
   window.__state.packages=[{source,scope:'user',installedPath:'/tmp/example'}];
   window.__state.resources=[{path,enabled:true,metadata:{source,scope:'user',origin:'package'}}];
   window.__state.config.agent.extensions=[path];
  }
  if(action==='remove'){window.__state.packages=[];window.__state.resources=[];window.__state.config.agent.extensions=[];}
 };
 $('addPackage').click();
 check(extensionMenu?.querySelectorAll('button').length===2,'add menu needs two options');
 check($('packageInstaller').hidden,'menu opened installer prematurely');
 extensionMenu.querySelector('button').click();
 check(!$('packageInstaller').hidden&&!extensionMenu,'link installer did not open');
 const oldRevision=revision;
 $('packageSource').value=source;$('packageSource').dispatchEvent(new Event('input',{bubbles:true}));
 check(revision===oldRevision,'source input triggered settings autosave');
 await runPackageOperation('install',source);
 check(managedPackages.length===1,'package missing');
 check($('managedPackages').children.length===1 && $('agentExtensions').children.length===0,'duplicated package extension');
 check(!$('settingsContent').inert&&$('packageProgress').hidden,'busy state stuck');
 await runPackageOperation('update',source);
 const more=$('managedPackages').querySelector('button');more.click();
 check(extensionMenu.querySelectorAll('button').length===4,'package actions missing');
 document.body.dispatchEvent(new Event('pointerdown',{bubbles:true}));check(!extensionMenu,'menu stays open');
 await runPackageOperation('remove',source);check(managedPackages.length===0,'removed package remains');
 window.managePackage=async()=>{throw Error('simulated failure')};
 await runPackageOperation('install',source);
 check($('settingsStatus').classList.contains('error')&&!$('settingsContent').inert,'failure state stuck');
 let cancel;
 window.managePackage=()=>new Promise((_,reject)=>cancel=()=>reject(Error('cancelled')));
 window.cancelPackageOperation=async()=>cancel();
 const task=runPackageOperation('install',source);await new Promise(r=>setTimeout(r,30));
 check(!$('packageProgress').hidden&&!$('cancelPackage').closest('[inert]'),'cancel unavailable');
 $('cancelPackage').click();await task;
 check(!packageBusy&&!$('settingsContent').inert,'cancel state stuck');
 // Leave a representative package view for the screenshot.
 window.__state.packages=[{source,scope:'user',installedPath:'/tmp/example'}];
 managedPackages=window.__state.packages;extensionMetadata['/tmp/example']={name:'Example Pi Package',description:'A package managed by the native pi package manager.'};
 renderPackages();settingsStatus(t('save.auto'));$('packageInstaller').hidden=false;
 window.__checkDone=true;
})().catch(e=>window.__checkError=String(e));true
