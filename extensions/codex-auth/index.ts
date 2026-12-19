// UI adapter only: pi owns OAuth, credential storage, refresh and model catalogs.
import { ModelRuntime } from '@earendil-works/pi-coding-agent';
import type { ExtensionAPI } from '@earendil-works/pi-coding-agent';

export default function (pi: ExtensionAPI) {
  const controller = new AbortController();
  pi.registerCommand('faylum-cancel-auth', {description:'Cancel authorization', handler:async()=>controller.abort()});
  pi.on('session_start', (_event, ctx) => {
    // RPC begins reading responses after session_start returns.
    void (async () => {
      const send = (data: unknown) => ctx.ui.notify(JSON.stringify(data), 'info');
      const timer = setTimeout(() => controller.abort(), 180000);
      try {
        const runtime = await ModelRuntime.create({signal:controller.signal});
        const provider = 'openai-codex';
        const action = process.env.FAYLUM_AUTH_ACTION;
        if (action === 'login') await runtime.login(provider, 'oauth', {
          signal: controller.signal,
          notify(event) { send({event}); },
          async prompt(p) {
            const options = {signal:p.signal || controller.signal};
            const value = p.type === 'select'
              ? await ctx.ui.select(p.message, p.options.map(o=>o.label), options)
              : await ctx.ui.input(p.message, p.placeholder || '', options);
            if (value === undefined) throw new Error('cancelled');
            return p.type === 'select' ? p.options.find(o=>o.label===value)!.id : value;
          },
        });
        if (action === 'logout') await runtime.logout(provider, {signal:controller.signal});
        const auth = await runtime.checkAuth(provider, {signal:controller.signal});
        send({done:true, loggedIn:auth?.type === 'oauth', models:runtime.getModels().filter(m=>m.provider===provider).map(m=>({id:m.id,name:m.name}))});
      } catch (error) {
        // Never forward provider errors: they can contain authorization codes or tokens.
        const messages: string[] = [];
        for (let e: any = error; e && messages.length < 5; e = e.cause) messages.push(String(e.message || ''));
        const message = messages.join(' ');
        const status = message.match(/token \w+ failed \((400|401|403)\)/)?.[1];
        const errorCode = controller.signal.aborted ? 'cancelled' : status ? 'http_'+status
          : /fetch|connect|network|socket|TLS|certificate/i.test(message) ? 'network'
          : /EACCES|EPERM|write|lock/i.test(message) ? 'storage' : 'unknown';
        send({done:true, error:true, errorCode});
      } finally { clearTimeout(timer); }
    })();
  });
}
