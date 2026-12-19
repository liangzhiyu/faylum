#!/usr/bin/env python3
"""Isolated standalone-pi integration check. No Node, network, or real user data."""
import json, os, pathlib, selectors, subprocess, tempfile, time
root=pathlib.Path(__file__).resolve().parents[1]
binary=root/'.cache/pi-0.84.2-arm64/pi'
bridge=root/'extensions/pi-settings/index.ts'
def run(directory, changes=None):
 env=dict(os.environ,PI_CODING_AGENT_DIR=str(directory),FAYLUM_SETTINGS_REQUEST=json.dumps({'changes':changes}))
 p=subprocess.Popen([str(binary),'--mode','rpc','--no-session','--no-extensions','--no-skills','--no-prompt-templates','--no-builtin-tools','-e',str(bridge)],cwd=directory.parent,env=env,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
 try:
  selector=selectors.DefaultSelector();selector.register(p.stdout,selectors.EVENT_READ);until=time.monotonic()+20
  while time.monotonic()<until:
   if not selector.select(.5):continue
   line=p.stdout.readline()
   if not line:raise RuntimeError('helper exited')
   data=json.loads(line)
   if data.get('method')=='notify':
    result=json.loads(data['message']);assert not result.get('error'), result
    return result['extensions']
  raise RuntimeError('helper timeout')
 finally:p.terminate();p.communicate(timeout=5)
with tempfile.TemporaryDirectory() as temp:
 base=pathlib.Path(temp);agent=base/'agent';agent.mkdir();ext=base/'example';ext.mkdir();(ext/'index.ts').write_text('export default function() {}')
 (agent/'settings.json').write_text(json.dumps({'theme':'preserve','extensions':[str(ext)]}))
 first=run(agent);assert len(first)==1 and first[0]['enabled'];path=first[0]['path']
 off=run(agent,[{'path':path,'enabled':False}]);assert len(off)==1 and not off[0]['enabled'],off
 on=run(agent,[{'path':path,'enabled':True}]);assert on[0]['enabled'],on
 removed=run(agent,[{'path':path,'enabled':None}]);assert not any(r['enabled'] for r in removed),removed
 assert (ext/'index.ts').exists();assert json.loads((agent/'settings.json').read_text())['theme']=='preserve'
 # Installed packages also use pi's native resource filtering.
 (ext/'package.json').write_text(json.dumps({'name':'test-package','pi':{'extensions':['./index.ts']}}))
 (agent/'settings.json').write_text(json.dumps({'packages':[str(ext)]}))
 package=run(agent);assert len(package)==1 and package[0]['enabled'],package
 package=run(agent,[{'path':package[0]['path'],'enabled':False}]);assert not package[0]['enabled'],package
 package=run(agent,[{'path':package[0]['path'],'enabled':None}]);assert package==[],package
 assert (ext/'index.ts').exists()
print('PASS: bundled pi shared extensions, package filtering, removal and source preservation')
