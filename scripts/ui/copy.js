window.__checkDone=false;
(async()=>{
 const check=(v,m)=>{if(!v)throw Error(m)},wait=()=>new Promise(r=>setTimeout(r,50));
 let copied='';window.copyResult=async text=>{copied=text};window.startRequest=async()=>{};
 $('prompt').value='给我 Markdown 示例';await send();const first=activeID;
 check(!document.querySelector('.answer-copy'),'empty answer has a copy action');
 const markdown='# 标题\n\n- **重点**\n- [链接](https://example.com)\n\n```go\nfmt.Println("hello")\n```';
 receive({id:first,kind:'delta',text:markdown,html:'<h1>标题</h1><p>格式化正文</p>'});
 const originalButton=document.querySelector('.answer-copy');originalButton.click();await wait();
 check(copied===markdown,'copied rendered text instead of original Markdown');
 check(document.querySelector('.copy-feedback').textContent===t('chat.copied'),'missing copy feedback');
 receive({id:first,kind:'done'});
 $('prompt').value='再回答一个';await send();const next=activeID;
 receive({id:next,kind:'delta',text:'第二条 **回答**',html:'<p>第二条 <strong>回答</strong></p>'});
 originalButton.click();await wait();check(copied===markdown,'historical answer copied latest response');
 const buttons=document.querySelectorAll('.answer-copy');check(buttons.length===2,'missing per-answer buttons');
 buttons[1].click();await wait();check(copied==='第二条 **回答**','latest answer copy failed');
 receive({id:next,kind:'delta',text:'。'});buttons[1].click();await wait();check(copied.endsWith('。'),'streaming copy missed latest text');
 receive({id:next,kind:'done'});
 window.__checkDone=true;
})().catch(e=>window.__checkError=String(e));true
