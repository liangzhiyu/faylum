window.__checkDone=false;
(async()=>{
 const check=(v,m)=>{if(!v)throw Error(m)};
 const state=window.__state;
 state.shared=true;state.packages=null;state.resources=null;state.hasSearchKey=false;
 state.config={selectedProvider:'default',selectedModel:'',authProvider:'custom',hotkey:'alt+space',sessionTimeoutMinutes:10,providers:{default:{baseUrl:'https://example.com/v1',api:'openai-completions',models:null,hasKey:false}},agent:{tools:null,extensions:null,disabledExtensions:null},search:{maxCalls:3,maxResults:5,depth:'basic'}};
 settingsLoaded=false;await openSettings();
 for(const name of ['general','model','agent','extensions'])selectTab(name);
 const checked = () => [...document.querySelectorAll('#agentTools input:checked')];
 check(checked().map(input=>input.value).join(',')==='read,grep,find,ls,write,edit,bash','missing default tool selection');
 for (const input of checked()) input.click();
 $('modelName').value='first-model';$('apiKey').value='test-only-key';
 $('apiKey').dispatchEvent(new Event('input',{bubbles:true}));
 $('apiKey').dispatchEvent(new Event('change',{bubbles:true}));
 $('modelName').dispatchEvent(new Event('change',{bubbles:true}));
 await flushSettings();
 check(window.__saved?.c.selectedModel==='first-model','first model not saved');
 check(window.__saved?.key==='test-only-key','first key not saved');
 settingsLoaded=false;await openSettings();
 check($('modelName').value==='first-model','model missing after reopening');
 check($('apiKey').value==='','key echoed into input');
 check(checked().length===0,'cleared tools re-enabled after saving');
 window.__checkDone=true;
})().catch(e=>window.__checkError=String(e));true
