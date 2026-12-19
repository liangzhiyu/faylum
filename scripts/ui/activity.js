window.__checkDone=false;
   (async()=>{
    const check=(ok,msg)=>{if(!ok)throw Error(msg)}, wait=()=>new Promise(r=>setTimeout(r,350));
    window.startRequest=async()=>{};$('prompt').value='查询并整理文件';await send();const id=activeID;
    check(!thinking.details.hidden&&thinking.details.classList.contains('active')&&answerNode.hidden,'initial request has no live status');
    receive({id,kind:'thinking_delta',text:'先检查文件，再查询资料。'});await wait();
    receive({id,kind:'thinking_end'});
    check(thinking.preview.textContent===t('chat.responding')&&thinking.details.classList.contains('active'),'thinking end looks complete before answer');
    thinking.details.open=true;
    receive({id,kind:'search',text:'正在读取文件…'});
    check(answerNode.hidden&&thinking.preview.textContent.includes('读取'),'tool leaked into answer');
    receive({id,kind:'tool_done',text:'read'});
    receive({id,kind:'search',text:'正在搜索…'});
    receive({id,kind:'tool_error',text:'web_search'});
    check(busy&&thinking.details.open,'tool completion ended request or collapsed detail');
    check(thinking.body.textContent.includes('read · 已完成')&&thinking.body.textContent.includes('web_search · 失败'),'tool outcomes missing');
    receive({id,kind:'thinking_delta',text:'改用已有信息。'});await wait();
    check(thinking.preview.textContent==='改用已有信息。','latest reasoning preview');
    check(thinking.body.textContent.indexOf('先检查')<thinking.body.textContent.indexOf('read ·'),'chronology lost');
    receive({id,kind:'delta',text:'整理结果如下。'});receive({id,kind:'done'});
    check(answerNode.textContent==='整理结果如下。'&&!answerNode.hidden,'answer missing');
    check(!thinking.details.classList.contains('active'),'completed animation still running');
    check(!thinking.preview.textContent.includes('正在')&&!busy,'stale progress after completion');
    $('prompt').value='工具测试';await send();const next=activeID;
    receive({id:next,kind:'search',text:'正在执行命令…'});receive({id:next,kind:'tool_done',text:'bash'});receive({id:next,kind:'done'});
    check(thinking.preview.textContent===t('chat.activityDone'),'tool-only completion');
    clearOutput();await wait();check(!thinking,'clear state leaked');
    window.__checkDone=true;
   })().catch(e=>window.__checkError=String(e));true
