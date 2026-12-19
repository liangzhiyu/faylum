window.__checkDone=false;
   (async()=>{
    const check=(ok,msg)=>{if(!ok)throw Error(msg)}, wait=()=>new Promise(r=>setTimeout(r,100));
    window.startRequest=async()=>{};$('prompt').value='长回答';await send();const id=activeID;
    check(!$('prompt').disabled,'composer disabled');
    receive({id,kind:'thinking_delta',text:'先查看资料。'});await wait();
    const compactHeight=lastHeight;
    thinking.details.querySelector('summary').dispatchEvent(new Event('pointerdown',{bubbles:true}));
    thinking.details.open=true;await wait();
    receive({id,kind:'delta',text:'正文开始。\n'.repeat(50)});await wait();
    check(!followOutput&&lastHeight>compactHeight,'clicking thinking froze compact window height');
    followOutput=true;

    receive({id,kind:'search',text:'正在搜索…'});receive({id,kind:'tool_done',text:'web_search'});
    receive({id,kind:'search',text:'正在整理结果…'});thinking.details.open=true;
    check(!thinking.body.textContent.includes('\n\n'),'blank lines between tools');
    receive({id,kind:'delta',text:'第一行内容\n'.repeat(100)});await wait();
    const area=$('resultArea');check(area.scrollTop>0,'initial stream did not follow');
    // WebKit clamps the old offset when the native window grows. This is not a reader gesture.
    previousScrollTop=area.scrollTop+100;
    area.dispatchEvent(new Event('scroll'));
    check(followOutput,'layout-driven scroll disabled following');
    const targetHeight=lastHeight;
    lastHeight=160;fit();
    check(lastHeight===targetHeight&&lastHeight>160,'layout-driven scroll froze the compact waiting window');
    scrollOutput();await wait();
    scrollOutput();area.dispatchEvent(new WheelEvent('wheel',{deltaY:-50,bubbles:true}));area.scrollTop=40;
    await wait();const top=area.scrollTop;
    receive({id,kind:'delta',text:'更多内容\n'.repeat(30)});await wait();
    check(!followOutput&&Math.abs(area.scrollTop-top)<2,'stream pulled reader down');
    $('prompt').focus();$('prompt').value='我的追问草稿';$('prompt').dispatchEvent(new Event('input'));
    check(document.activeElement===$('prompt')&&!$('prompt').disabled,'cannot focus draft');
    $('prompt').dispatchEvent(new KeyboardEvent('keydown',{key:'Enter',bubbles:true,cancelable:true}));
    check($('prompt').value==='我的追问草稿'&&busy,'busy Enter lost draft');
    const range=document.createRange();range.setStart(answerNode.firstChild,0);range.setEnd(answerNode.firstChild,5);
    getSelection().removeAllRanges();getSelection().addRange(range);await wait();
    const selected=getSelection().toString();receive({id,kind:'delta',text:'最后一段'});await wait();
    check(getSelection().toString()===selected,'selection destroyed by streaming');
    getSelection().removeAllRanges();await wait();check(answerNode.textContent.endsWith('最后一段'),'deferred output lost');
    receive({id,kind:'stopped',text:'已停止'});check($('prompt').value==='我的追问草稿','stop overwrote draft');
    area.scrollTop=area.scrollHeight;await wait();check(followOutput,'scrolling to bottom did not resume');
    clearOutput();check(followOutput&&!pendingAnswerRender,'reset leaked reading state');
    window.__checkDone=true;
   })().catch(e=>window.__checkError=String(e));true
