window.__checkDone=false;
   (async()=>{
    const assert=(ok,msg)=>{if(!ok)throw Error(msg)}, wait=()=>new Promise(r=>setTimeout(r,80));
    const esc=(repeat=false)=>document.activeElement.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true,repeat}));
    $('prompt').value='未发送草稿';await window.openSettings();await wait();esc();await wait();
    assert(!$('ask').hidden&&$('settings').hidden&&$('resultArea').hidden,'return to launcher');
    assert($('prompt').value==='未发送草稿'&&!window.__hidden,'draft retained, no hide bridge');
    esc(true);await wait();assert(!window.__hidden,'key repeat hides window');
    $('resultArea').hidden=false;$('result').textContent='已有对话';$('prompt').value='追问草稿';
    await window.openSettings();await wait();esc();await wait();
    assert(!$('resultArea').hidden&&$('result').textContent==='已有对话'&&$('prompt').value==='追问草稿','conversation retained');
    await window.openSettings();await wait();assert(getComputedStyle($('tab-model')).getPropertyValue('--app-region').trim()==='no-drag','settings pointer passthrough missing');document.body.style.width='700px';await wait();$('tab-model').click();await wait();document.body.style.width='';$('tab-general').click();await wait();$('hotkey').click();await wait();esc();await wait();
    assert(!shortcutRecording&&!$('settings').hidden,'recording escape consumed');
    openExtensionMenu($('back'),[{label:'test',action:()=>{}}]);esc();await wait();
    assert(!extensionMenu&&!$('settings').hidden,'menu escape consumed');
    esc();await wait();assert($('settings').hidden&&!window.__hidden,'settings escape returns');
    esc();await wait();assert(window.__hidden===true,'chat escape hides with no bridge args');
    window.__checkDone=true;
   })().catch(e=>window.__checkError=String(e));true
