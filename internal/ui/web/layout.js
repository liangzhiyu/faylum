'use strict';

let lastKeepVisible;
let panelUpdates = Promise.resolve();

function fit() {
  if (!config) return;
  let height = !$('settings').hidden ? 620 : 64;
  if (!$('ask').hidden) {
    $('prompt').style.height = 'auto';
    $('prompt').style.height = Math.min(96, $('prompt').scrollHeight) + 'px';
    const padding = getComputedStyle($('ask'));
    const composer = $('composer');
    const contentHeight = ($('resultArea').hidden ? 0 : $('result').scrollHeight)
      + composer.offsetHeight + parseFloat(getComputedStyle(composer).marginTop)
      + parseFloat(padding.paddingTop) + parseFloat(padding.paddingBottom);
    height = Math.min(460, Math.max(64, contentHeight + (!$('status').hidden ? $('status').offsetHeight : 0)));
    // Preserve the reader's space without freezing a compact waiting window.
    // Scroll following is independent of growing the viewport for new content.
    if (!followOutput && !$('resultArea').hidden && lastHeight > 0) height = Math.max(lastHeight, height);
  } else if (!$('status').hidden) height += $('status').offsetHeight;
  const keepVisible = !$('settings').hidden || !$('resultArea').hidden;
  if (height !== lastHeight || keepVisible !== lastKeepVisible || resetPanelSize) {
    lastHeight = height;
    lastKeepVisible = keepVisible;
    const reset = resetPanelSize;
    resetPanelSize = false;
    // MyGo invokes service calls concurrently. Apply sizes and blur policy in UI order.
    panelUpdates = panelUpdates.then(() => resizePanel(height, reset, keepVisible)).catch(console.error);
  }
}
let outputScrollFrame = 0, previousScrollTop = 0, pendingAnswerRender = null;
function readingSelection() {
  const selection = window.getSelection();
  return selection && !selection.isCollapsed && $('resultArea').contains(selection.anchorNode);
}
function pauseOutputFollow() {
  followOutput = false;
  if (outputScrollFrame) cancelAnimationFrame(outputScrollFrame);
  outputScrollFrame = 0;
}
function renderPendingAnswer() {
  const pending = pendingAnswerRender;
  if (!pending) return;
  if (!pending.node.isConnected) { pendingAnswerRender = null; return; }
  const selection = window.getSelection();
  if (selection && !selection.isCollapsed && pending.node.contains(selection.anchorNode)) return;
  if (typeof pending.html === 'string') pending.node.innerHTML = pending.html;
  else pending.node.textContent = pending.text;
  pendingAnswerRender = null;
}
function scrollOutput() {
  if (!followOutput || outputScrollFrame || readingSelection()) return;
  outputScrollFrame = requestAnimationFrame(() => {
    outputScrollFrame = 0;
    // User input can arrive after this frame was scheduled.
    if (!followOutput || readingSelection()) return;
    const area = $('resultArea');
    area.scrollTop = area.scrollHeight;
    previousScrollTop = area.scrollTop;
  });
}
$('resultArea').addEventListener('wheel', e => {
  if (e.deltaY < 0 || e.target.closest('.thinking-content')) pauseOutputFollow();
}, {passive:true});
$('resultArea').addEventListener('pointerdown', pauseOutputFollow);
$('resultArea').addEventListener('keydown', e => {
  if (['ArrowUp','PageUp','Home'].includes(e.key)) pauseOutputFollow();
});
$('resultArea').addEventListener('scroll', () => {
  const el = $('resultArea'), top = el.scrollTop;
  // Layout and native window resizing can clamp scrollTop backwards.
  // Only explicit wheel, pointer, keyboard or selection input pauses following.
  if (top > previousScrollTop + 1 && el.scrollHeight - top - el.clientHeight < 8 && !readingSelection()) followOutput = true;
  previousScrollTop = top;
});
document.addEventListener('selectionchange', () => {
  if (readingSelection()) pauseOutputFollow();
  else {
    renderPendingAnswer();
    if (thinking && thinking.body.textContent !== thinking.text) renderThinking();
    fit();
  }
});
$('result').addEventListener('click', e => {
  const link = e.target.closest('a');
  if (!link) return;
  e.preventDefault();
  const href = link.getAttribute('href');
  if (href) guard(openLink)(href);
});
$('prompt').addEventListener('input', fit);
window.addEventListener('resize', fit);


// WebKit can finish layout after a streamed update or a details toggle.
// Measure the laid-out transcript again instead of relying on synchronous DOM reads.
let transcriptLayoutFrame = 0;
const transcriptObserver = new ResizeObserver(() => {
  if (transcriptLayoutFrame) return;
  transcriptLayoutFrame = requestAnimationFrame(() => {
    transcriptLayoutFrame = 0;
    fit();
    scrollOutput();
  });
});
transcriptObserver.observe($('result'));
