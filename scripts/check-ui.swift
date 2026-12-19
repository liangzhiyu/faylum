// Run from the repository root: swift scripts/check-ui.swift
import Cocoa
import WebKit
let app = NSApplication.shared
let css = try String(contentsOfFile: "internal/ui/web/style.css", encoding: .utf8)
var html = try String(contentsOfFile: "internal/ui/web/index.html", encoding: .utf8)
let testName = CommandLine.arguments.dropFirst().first ?? "settings"
guard ["settings", "reading", "activity", "navigation", "extensions", "copy", "packages", "submit", "extension-details", "first-install"].contains(testName) else { fatalError("Unknown UI suite") }
let testSource = try String(contentsOfFile: "scripts/ui/" + testName + ".js", encoding: .utf8)
// Load scripts in exactly the same order as the packaged WebView.
let scriptPattern = #"<script src="([a-z-]+\.js)"></script>"#
let scriptRegex = try NSRegularExpression(pattern: scriptPattern)
let matches = scriptRegex.matches(in: html, range: NSRange(html.startIndex..., in: html))
let source = try matches.map { match -> String in
 let filename = String(html[Range(match.range(at: 1), in: html)!])
 return try String(contentsOfFile: "internal/ui/web/" + filename, encoding: .utf8)
}.joined(separator: "\n")
html = scriptRegex.stringByReplacingMatches(in: html, range: NSRange(html.startIndex..., in: html), withTemplate: "")
html = html.replacingOccurrences(of: "<meta http-equiv=\"Content-Security-Policy\"[^>]*>", with: "", options: .regularExpression)
html = html.replacingOccurrences(of: "<link rel=\"stylesheet\" href=\"style.css\">", with: "<style>\(css)</style>")
let localeFolder = URL(fileURLWithPath: "internal/i18n/locales")
var catalogs: [String:Any] = [:]
for file in try FileManager.default.contentsOfDirectory(at:localeFolder,includingPropertiesForKeys:nil) where file.pathExtension == "json" {
 catalogs[file.deletingPathExtension().lastPathComponent] = try JSONSerialization.jsonObject(with:Data(contentsOf:file))
}
let localeJSON = String(data:try JSONSerialization.data(withJSONObject:["catalogs":catalogs,"preferred":["zh-CN"],"languages":catalogs.keys.sorted().map{["code":$0,"name":$0,"rtl":$0=="ar"||$0=="he"] as [String:Any]}]),encoding:.utf8)!
let bridge = """
// Offscreen WKWebView suspends animation frames; schedule layout callbacks for policy checks.
window.requestAnimationFrame=callback=>setTimeout(()=>callback(performance.now()),0);window.cancelAnimationFrame=clearTimeout;
window.__state={config:{selectedProvider:'test',selectedModel:'model',hotkey:'alt+space',sessionTimeoutMinutes:10,providers:{test:{baseUrl:'https://example.com/v1',api:'openai-completions',models:[{id:'model'}],hasKey:true}},search:{maxCalls:3,maxResults:5,depth:'basic'},agent:{tools:['Read','read','todo'],workingDirectory:'/tmp',extensions:[]}},hasSearchKey:true};
window.__state.defaultWorkingDirectory='/Users/example/Documents/Faylum';const localeData=\(localeJSON);
const mocks = {};
mocks.GetLocaleData=async()=>localeData;
mocks.GetConfig=async()=>window.__state;
mocks.SaveSettings=async(c,key,action,search)=>{await new Promise(r=>setTimeout(r,40));if(window.__failSave)throw Error('模拟保存失败');window.__saved={c,key,action,search};window.__state.config=c};
window.__folder='/tmp';mocks.ChooseWorkingDirectory=async()=>window.__folder;mocks.ResetConversation=async()=>{};mocks.ResizePanel=async(height,reset,keepVisible)=>{window.__windowPolicy={keepVisible}};
mocks.RecordShortcut=async active=>{window.__recording=active};mocks.HideApp=async(...args)=>{if(args.length)throw Error('function arguments mismatch');window.__hidden=true};mocks.OpenLink=async()=>{};mocks.CopyResult=async()=>{};mocks.StopRequest=async()=>{};
mocks.CodexAuth=async action=>{window.__authAction=action;if(action==='login'&&window.__holdAuth)return await new Promise((resolve,reject)=>window.__cancelAuth=()=>reject(Error('context canceled')));if(action==='login')window.__signedIn=true;if(action==='logout')window.__signedIn=false;return {loggedIn:!!window.__signedIn,models:[{id:'test-codex',name:'Test Codex'}]}};
mocks.CancelCodexAuth=async()=>window.__cancelAuth?.();mocks.AnswerCodexAuth=async(id,value,cancelled)=>{window.__authReply={id,value,cancelled}};
mocks.AnswerQuestion=async(id,answer)=>{window.__answer=answer;window.receive({id:window.__request,kind:'question_closed',text:id});setTimeout(()=>{window.receive({id:window.__request,kind:'delta',text:'继续',html:'<p><strong>继续</strong></p>'});window.receive({id:window.__request,kind:'done'})},10)};
mocks.StartRequest=async(id,prompt)=>{if(window.__askMode){window.__request=id;setTimeout(()=>window.receive({id,kind:'question',text:JSON.stringify({ID:'q-test',Method:window.__askMode,Title:'请选择',Options:['茶','咖啡']})}),10);return;}setTimeout(()=>{window.receive({id,kind:'search',text:'正在搜索…'});window.receive({id,kind:'delta',text:'**回答**',html:'<p><strong>回答</strong></p>'});window.receive({id,kind:'done',text:'生成完成'})},10)};
window.mygo={call:(method,...args)=>{
 const fn=mocks[method.replace(/^Faylum[.]/,'')];
 if(!fn) return Promise.reject(Error('Unexpected MyGo call '+method));
 return fn(...args);
},on:()=>{}};
"""
class Check: NSObject, WKNavigationDelegate {
 let web: WKWebView
 init(source: String) {
  let config = WKWebViewConfiguration()
  config.userContentController.addUserScript(WKUserScript(source: source, injectionTime: .atDocumentEnd, forMainFrameOnly: true))
  web = WKWebView(frame: NSRect(x:0,y:0,width:480,height:620),configuration:config)
  super.init();web.navigationDelegate=self
 }
 func fail(_ text:String) -> Never { print(text);exit(1) }
 func evaluate(_ js:String,_ next:@escaping(Any?)->Void) {
  web.evaluateJavaScript(js){value,error in if let error=error{self.fail("JS failure: \(error)")};next(value)}
 }
 func webView(_ webView:WKWebView,didFinish navigation:WKNavigation!) {
  DispatchQueue.main.asyncAfter(deadline:.now()+0.2){
   self.evaluate(testSource) {_ in self.poll() }

  }
 }
 func poll() {
  DispatchQueue.main.asyncAfter(deadline:.now()+0.2) {
   self.evaluate("JSON.stringify({done:window.__checkDone,error:window.__checkError,step:window.__checkStep})") { value in
    guard let str=value as? String,let result=try? JSONSerialization.jsonObject(with:Data(str.utf8)) as? [String:Any] else {self.fail("Missing results")}
    if let error=result["error"] as? String {self.fail(error)}
    if result["done"] as? Bool == true {
     self.web.takeSnapshot(with:nil) { image,error in
      if let image=image,let data=image.tiffRepresentation,let bitmap=NSBitmapImageRep(data:data),let png=bitmap.representation(using:.png,properties:[:]) {try? png.write(to:URL(fileURLWithPath:"/tmp/faylum-ui-\(testName).png"))}
      print("WebKit suite passed: \(testName)");exit(0)
     }
    } else {self.poll()}
   }
  }
 }

}
let check=Check(source:bridge+source)
check.web.loadHTMLString(html,baseURL:URL(string:"https://faylum.test"))
DispatchQueue.main.asyncAfter(deadline:.now()+120){print("UI check timed out");exit(1)}
app.run()
