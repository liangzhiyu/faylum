'use strict';

// Keep the page's promise-based API backed by the named MyGo service.
for (const method of [
  'GetConfig', 'GetLocaleData', 'SaveSettings', 'GetExtensionMetadata', 'ManagePackage',
  'CancelPackageOperation', 'RecordShortcut', 'CodexAuth', 'CancelCodexAuth',
  'AnswerCodexAuth', 'OpenLink', 'ResetConversation', 'ResizePanel',
  'ChooseWorkingDirectory', 'AnswerQuestion', 'StartRequest', 'StopRequest',
  'HideApp', 'CopyResult'
]) {
  const name = method[0].toLowerCase() + method.slice(1);
  window[name] = (...args) => mygo.call('Faylum.' + method, ...args);
}

mygo.on('conversation', event => window.receive(event));
mygo.on('codex-auth', event => window.onCodexAuth(event));
mygo.on('panel-action', action => {
  switch (action) {
    case 'prompt': window.openPrompt(); break;
    case 'settings': guard(window.openSettings)(); break;
    case 'expire': window.expireConversation(); break;
    case 'copy': window.copyAnswer(); break;
    case 'new': window.newQuestion(); break;
  }
});
