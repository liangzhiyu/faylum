'use strict';

guard(async () => {
  const [state, localeData] = await Promise.all([getConfig(), getLocaleData()]);
  config = state.config; hasSearchKey = state.hasSearchKey;
  defaultWorkingDirectory=state.defaultWorkingDirectory || '';
  initializeLocale(localeData); applyLocale();
  $('workingDirectory').placeholder=defaultWorkingDirectory || t('agent.defaultFolder');
  $('workingDirectory').title=defaultWorkingDirectory;
  if (state.warning) status(state.warning, true);
  fit();
})();
