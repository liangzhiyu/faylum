// Runs only in Faylum's isolated settings helper; never loads user extensions.
import { SettingsManager, DefaultPackageManager, ModelRuntime } from '@earendil-works/pi-coding-agent';
import { dirname, relative, resolve } from 'node:path';
export default function(pi: any) {
 pi.on('session_start', (_: any, ctx: any) => {
  void (async()=>{
   try {
    const input=JSON.parse(process.env.FAYLUM_SETTINGS_REQUEST || '{}');
    const agentDir=process.env.PI_CODING_AGENT_DIR!;
    const settings=SettingsManager.create(process.cwd(),agentDir);
    const manager=new DefaultPackageManager({cwd:process.cwd(),agentDir,settingsManager:settings});
    if(input.operation) {
     const {action}=input.operation;
     let source=input.operation.source;
     // pi stores local paths relative to agentDir; its command APIs take cwd-relative input.
     if(action!=='install') {
      const configured=manager.listConfiguredPackages().find((p:any)=>p.scope==='user' && p.source===source);
      if(!configured)throw Error('Package is no longer configured');
      if(/^(\.|~|\/)/.test(source) && configured.installedPath)source=configured.installedPath;
     }
     if(action==='install') await manager.installAndPersist(source);
     else if(action==='update') await manager.update(source);
     else if(action==='remove') await manager.removeAndPersist(source);
     else throw Error('Invalid package operation');
     await settings.flush();
    }
    const resources=await manager.resolve(async()=> 'skip');
    if(input.changes) {
     for(const change of input.changes) {
      const items=resources.extensions.filter((r:any)=>r.path===change.path);
      if(!items.length && change.enabled!==null) {
       settings.setExtensionPaths([...settings.getGlobalSettings().extensions || [], change.path, ...(change.enabled?[]:['-'+change.path])]);
      }
      for(const item of items) {
       const project=item.metadata.scope==='project';
       const current=project?settings.getProjectSettings():settings.getGlobalSettings();
       if(item.metadata.origin==='package') {
        const packages=[...(current.packages || [])];
        const index=packages.findIndex((p:any)=>(typeof p==='string'?p:p.source)===item.metadata.source);
        if(index<0)continue;
        if(change.enabled===null && resources.extensions.filter((r:any)=>r.metadata.source===item.metadata.source).length===1) {
         // Unregister the package; retain its source and installed files.
         packages.splice(index,1);
        } else {
         const pkg=typeof packages[index]==='string'?{source:packages[index]}:{...packages[index]};
         const pattern=relative(item.metadata.baseDir || dirname(item.path),item.path);
         pkg.extensions=[...(pkg.extensions || []).filter((p:string)=>p.replace(/^[!+-]/,'')!==pattern),(change.enabled?'+':'-')+pattern];
         packages[index]=pkg;
        }
        if(project)settings.setProjectPackages(packages);else settings.setPackages(packages);
       } else {
        const entries=(current.extensions || []).filter((p:string)=>resolve(item.metadata.baseDir || agentDir,p.replace(/^[!+-]/,''))!==item.path);
        // Exclusions also cover auto-discovered extensions without deleting source.
        entries.push((change.enabled===true?'+':'-')+item.path);
        if(project)settings.setProjectExtensionPaths(entries);else settings.setExtensionPaths(entries);
       }
      }
     }
     await settings.flush();
    }
    const updated=await manager.resolve(async()=> 'skip');
    const runtime=await ModelRuntime.create({refreshOnCreate:false,allowModelNetwork:false});
    const models=runtime.getModels().filter((m:any)=>runtime.hasConfiguredAuth(m.provider)).map((m:any)=>({provider:m.provider,id:m.id,name:m.name,baseUrl:m.baseUrl,api:m.api}));
    ctx.ui.notify(JSON.stringify({done:true,extensions:updated.extensions,models,packages:manager.listConfiguredPackages().filter((p:any)=>p.scope==='user')}),'info');
   }catch(e){
    // Return actionable categories, never command output that may contain credentials.
    const message=String(e);
    const failure=/ENOENT|command not found|executable not found/i.test(message)?'dependency':/timeout|ENOTFOUND|ECONN|fetch|network/i.test(message)?'network':'package';
    ctx.ui.notify(JSON.stringify({done:true,error:true,failure}),'info');
   }
  })();
 });
}
