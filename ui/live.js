const live=location.hostname==='127.0.0.1'&&/^#[a-f0-9]{64}$/.test(location.hash)
const auth=live?location.hash.slice(1):''
let ready=false,working=false,cwd='',modelIDs=['kimi-k3','deepseek-v4.1-flash','glm-5.3','qwen3.8-max']
const $=id=>document.getElementById(id),esc=v=>String(v).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;'),q=$('q'),d=$('d'),key='vaio.ui.v1'
const presets=['Proje yapısını incele ve önemli dosyaları özetle.','Testleri çalıştır ve hatanın kaynağını bul.','Go ile iki sayıyı toplayan bir fonksiyon yaz.']
const agents=['Genel asistan','Kod uzmanı','Analist','Planlayıcı'],models=['Kimi K3','DeepSeek V4.1 Flash','GLM 5.3','Qwen 3.8 Max'],tools=['list_dir','read_file','write_file','run_shell']
const empty=()=>({sid:crypto.getRandomValues(new Uint32Array(4)).join('-'),name:'Yeni oturum',log:[],steps:0,draft:'',files:[],agent:0,model:0,folder:'vaio-project'})
let state={items:[empty(),...['Vaio projesinin genel analizi','Üretim hatasının kök nedeni','Yeni özellik için uygulama planı'].map((name,i)=>({...empty(),name,log:[{user:name,reply:['main.go oturumu başlatıyor. tools.go dosya ve komut işlemlerini yönetiyor.','Zaman aşımını ağ isteğinde yeniden üretip bağlantı süresini ölçelim.','1. Gereksinimleri yaz.\n2. Komutu ekle.\n3. Hata durumlarını test et.'][i]}]}))],tabs:[0],id:0,jobs:[],disabled:[],auto:true,memory:'',files:{'README.md':'Vaio Agent • Go 1.20\nTest için go test ./...','main.go':'package main\nfunc main() {}','tools.go':'package main\n// Dosya ve kabuk araçları'}}
if(!live)try{state=JSON.parse(localStorage.getItem(key))||state}catch{}
if(live){state.items=[empty()];state.files={}}
let s,timer
function persist(){if(live)return;try{localStorage.setItem(key,JSON.stringify(state))}catch{toast('Kalıcı kayıt kullanılamıyor')}}
function toast(t){$('toast').textContent=t;$('toast').hidden=false;clearTimeout(timer);timer=setTimeout(()=>$('toast').hidden=true,2600)}
function toggle(){document.body.classList.toggle(innerWidth<=780?'mobile':'closed')}
function select(i){d.close();document.body.classList.remove('mobile','closedMobile');state.id=i;if(!state.tabs.includes(i))state.tabs.push(i);draw();$('tabs').querySelector('.on').scrollIntoView({block:'nearest',inline:'nearest'})}
function fresh(){state.items.push(empty());select(state.items.length-1);q.focus()}
function closeTab(i){state.tabs=state.tabs.filter(v=>v!==i);if(!state.tabs.length)return fresh();select(i===state.id?state.tabs.at(-1):state.id)}
function recent(filter=''){return state.items.map((v,i)=>v.log.length&&v.name.toLocaleLowerCase('tr').includes(filter.toLocaleLowerCase('tr'))?'<button class=item oncontextmenu="sessionMenu(event,'+i+')" onclick="select('+i+')">@MessageSquare <span class=cut>'+esc(v.name)+'</span></button>':'').reverse().join('')||'<small>Oturum bulunamadı</small>'}

function sessionMenu(e,i){
 e.preventDefault()
 document.getElementById('session-menu')?.remove()
 const menu=document.createElement('div')
 menu.id='session-menu'
 menu.style.cssText='position:fixed;z-index:99;background:#22212c;border:1px solid #555166;border-radius:8px;padding:5px;box-shadow:0 8px 30px #0009'
 const button=document.createElement('button')
 button.textContent='Sohbeti sil'
 button.onclick=async()=>{
  menu.remove()
  if(working){toast('İşlem tamamlandıktan sonra sil');return}
  const removed=state.items[i]
  if(live){try{await api({action:'clear',session:removed.sid})}catch(err){toast(err.message);return}}
  state.items.splice(i,1)
  state.tabs=state.tabs.filter(n=>n!==i).map(n=>n>i?n-1:n)
  if(!state.items.length)state.items.push(empty())
  state.id=state.id===i?(state.tabs[0]??0):(state.id>i?state.id-1:state.id)
  if(!state.tabs.includes(state.id))state.tabs.push(state.id)
  if(d.open)d.close()
  draw();toast('Sohbet silindi')
 }
 menu.append(button);(d.open?d:document.body).append(menu)
 menu.style.left=Math.min(e.clientX,innerWidth-menu.offsetWidth-8)+'px'
 menu.style.top=Math.min(e.clientY,innerHeight-menu.offsetHeight-8)+'px'
}
document.addEventListener('click',e=>{if(!e.target.closest('#session-menu'))document.getElementById('session-menu')?.remove()})
d.addEventListener('close',()=>document.getElementById('session-menu')?.remove())
function draw(){
 document.getElementById('session-menu')?.remove()
 s=state.items[state.id];persist()
 $('history').innerHTML=recent()
 $('tabs').innerHTML=state.tabs.map(i=>'<div class="tab '+(i===state.id?'on':'')+'"><button onclick="select('+i+')">@Terminal <span class=cut>'+esc(state.items[i].name)+'</span></button><button title="Sekmeyi kapat" onclick="closeTab('+i+')">@X</button></div>').join('')
 $('model').textContent=models[s.model];$('folder').textContent=(live?cwd:s.folder);$('mode').textContent='Tam yetki';$('count').textContent=s.steps+' / 15 adım'
 $('home').hidden=!!s.log.length;$('chat').hidden=!s.log.length;q.value=s.draft
 $('attach').innerHTML=s.files.map((f,i)=>'<button onclick="s.files.splice('+i+',1);draw()">'+esc(f.slice(0,26))+' @X</button>').join('')+(s.agent?'<button onclick="panel(\'Ajanlar\')">'+agents[s.agent]+' @ChevronDown</button>':'')
 $('chat').innerHTML=s.log.map((m,i)=>'<div class="msg me">'+esc(m.user)+'</div><strong class=purple>Vaio</strong> <small>· '+esc(m.agent||agents[s.agent])+(live?' · OpenCode Go':' · Demo')+'</small><div class=msg>'+esc(m.reply)+(m.code?'<pre>'+esc(m.code)+'</pre>':'')+(m.pending?'<div class=row><button class=primary onclick="resolveTask(true)">Onayla</button><button class=border onclick="resolveTask(false)">Reddet</button></div>':'<div><button title="Kopyala" onclick="copyMsg('+i+')">@Copy</button><button title="Tekrar düzenle" onclick="fill(s.log['+i+'].user)">@Pencil</button></div>')+'</div>').join('')
 $('stage').scrollTop=$('stage').scrollHeight
}
async function copyMsg(i){try{await navigator.clipboard.writeText(s.log[i].code||s.log[i].reply);toast('Kopyalandı')}catch{toast('Pano izni gerekli')}}
function fill(v){d.close();q.value=s.draft=v;persist();q.focus()}
function preset(i){fill(presets[i])}
function resolveTask(ok){
 let m=s.log.at(-1);m.pending=false
 if(!ok)m.reply='İşlem reddedildi. Örnek çalışma alanı değişmedi.'
 else if(state.disabled.includes(m.tool))m.reply='Araç kapalı. Araçlar bölümünden etkinleştirebilirsin.'
 else{if(m.tool===2){state.files['sum.go']=m.code;m.reply='Örnek sum.go dosyası oluşturuldu. Dosyalar bölümünden indirebilirsin.'}else m.reply='Örnek test sonucu · FAIL\nTestTimeout 60 saniye içinde tamamlanamadı. Ağ çağrısını ayrı test edip süreyi ölçmeyi öneriyorum.';s.steps++}
 draw()
}
function send(){
 const v=q.value.trim();if(!v)return q.focus()
 if(v.startsWith('/')){
 const cmd=v.split(' ')[0];fill('')
 if(cmd==='/clear')return panel('Geçmişi temizle')
 if(['/exit','/quit'].includes(cmd))return closeTab(state.id)
 return panel(({'/save':'Oturum','/auto':'Onay modu','/model':'Model'})[cmd]||'Komutlar')}
 if(s.log.at(-1)?.pending)return toast('Önce bekleyen işlemi yanıtla')
 let m={user:v+(s.files.length?'\n📎 '+s.files.join(', '):''),agent:agents[s.agent],reply:'Önizleme modu · Bu serbest görev için gerçek model yanıtını terminal ajanından alabilirsin. Demoda proje inceleme, hata ayıklama veya kod yazma önerilerini dene.'}
 if(live)return executeTask(v)
 if(!s.log.length)s.name=v.slice(0,42)
 s.steps=0
 if(s.agent===3)m.reply='1. İlgili dosyaları belirle.\n2. Değişiklikleri onaya sun.\n3. Testleri çalıştırıp sonucu raporla.'
 else if(/hata|test|komut/i.test(v)){m.tool=3;m.code='go test ./...'}
 else if(/kod|fonksiyon|yaz/i.test(v)){m.tool=2;m.code='package main\n\nfunc Sum(a, b int) int {\n    return a + b\n}'}
 else if(/incele|analiz|proje|özet|liste/i.test(v)||s.agent===2){if(state.disabled.includes(0))m.reply='list_dir kapalı.';else{m.reply='Örnek proje · '+Object.keys(state.files).length+' dosya\n'+Object.keys(state.files).join('  ·  ')+'\n\nmain.go giriş noktası, tools.go araç katmanı. Testleri başlatmak için “Testleri çalıştır” yaz.';s.steps=1}}
 if(m.tool){m.pending=!state.disabled.includes(m.tool);m.reply=m.pending?'Örnek işlem için onay gerekiyor · '+tools[m.tool]+'\n'+(m.tool===2?'sum.go yazılsın mı?':'Testler çalıştırılsın mı?'):'Araç kapalı · '+tools[m.tool]}
 s.log.push(m);s.files=[];s.draft=''
 if(m.pending&&state.auto)return resolveTask(true)
 draw()
}
function download(name,data){const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([data],{type:'text/plain;charset=utf-8'}));a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),2000)}
function save(md){download('vaio.'+(md?'md':'json'),md?s.log.map(m=>'## Siz\n'+m.user+'\n\n## Vaio\n'+m.reply+'\n'+(m.code||'')).join('\n\n'):JSON.stringify(s.log,null,2))}
const item=(t,sub,act)=>'<button class=item onclick="'+esc(act)+'"><span class=grow>'+esc(t)+'<small>'+esc(sub)+'</small></span>@ChevronRight</button>'
function done(){d.close();draw()}
function addJob(){let v=$('job').value.trim();if(!v||!$('hour').value)return toast('Görev ve saat gerekli');state.jobs.push({v,time:$('hour').value});persist();panel('Zamanlayıcı')}
function panel(t){
 $('title').textContent=t;let x=''
 switch(t){
 case 'Ara':x='<input autofocus placeholder="Oturumlarda ara" oninput="document.getElementById(\'results\').innerHTML=recent(this.value)"><div id=results>'+recent()+'</div>';break
 case 'Ajanlar':case 'Model':{let a=t==='Ajanlar',p=a?'agent':'model';x=(a?agents:models).map((n,i)=>item(n,(s[p]===i?'✓ Seçili · ':'')+(a?['Tüm görevler','Kod ve testler','Proje inceleme','Yalnızca plan'][i]:'OpenCode Go'),'s.'+p+'='+i+';done()')).join('');break}
 case 'Araçlar':x=tools.map((n,i)=>item(n,(state.disabled.includes(i)?'Kapalı':'Açık')+' · '+['Klasör listele','Dosya oku','Dosya yaz','Komut çalıştır'][i],'state.disabled=state.disabled.includes('+i+')?state.disabled.filter(n=>n!=='+i+'):state.disabled.concat('+i+');persist();panel("Araçlar")')).join('');break
 case 'Zamanlayıcı':x='<small>Günlük görev taslakları bu tarayıcıda saklanır. Demo arka planda çalışmaz.</small><input id=job placeholder="Görev tanımı"><input type=time id=hour value="09:00"><button class=primary onclick="addJob()">Plan ekle</button>'+state.jobs.map((j,i)=>'<div class=row>'+item(j.v,'Her gün · '+j.time+' · Taslağı aç','fill(state.jobs['+i+'].v)')+'<button title="Sil" onclick="state.jobs.splice('+i+',1);persist();panel(\'Zamanlayıcı\')">@Trash2</button></div>').join('');break
 case 'Dosyalar':if(live){x=item('Klasörü listele',cwd,'fill("Çalışma klasöründeki dosyaları listele.")');break}x='<small>Örnek çalışma alanı</small>'+Object.keys(state.files).map(n=>item(n,'Önizle ve indir','panel("'+n+'")')).join('')+item('Dosya ekle','Yalnızca dosya adı sohbete eklenir','d.close();$("upload").click()');break
 case 'Ayarlar':x=providerBox()+''+item('Model',models[s.model],'panel("Model")')+item('Çalışma yetkisi','Tam yetki','panel("Onay modu")')+item('Komutlar','Kısayollar ve yardım','panel("Komutlar")')+'<p>Hafıza · yerel not</p><input id=note placeholder="Çalışma tercihlerin" value="'+esc(state.memory)+'"><button class=primary onclick="state.memory=$(\'note\').value;done()">Kaydet</button>';break
 case 'Oturum':x='<input id=rename value="'+esc(s.name)+'"><button class=primary onclick="s.name=$(\'rename\').value.trim()||s.name;done()">Adı kaydet</button>'+item('Markdown indir',s.log.length+' mesaj çifti','save(true)')+item('JSON indir','Oturum geçmişi','save(false)')+item('Geçmişi temizle','Yalnızca bu oturum','panel("Geçmişi temizle")');break
 case 'Geçmişi temizle':x=item('Bu oturumu temizle','Geçmiş silinecek','s.sid=crypto.getRandomValues(new Uint32Array(4)).join('-');s.log=[];s.steps=0;s.name="Yeni oturum";done()');break
 case 'Çalışma alanı':if(live){x='<pre>'+esc(cwd)+'</pre><small>Mutlak yollarla diğer klasörlere de erişilebilir.</small>';break}x='<small>Demo proje adı</small><input id=project maxlength=24 value="'+esc(s.folder)+'"><button class=primary onclick="s.folder=$(\'project\').value.trim()||(live?cwd:s.folder);done()">Kaydet</button>';break
 case 'Onay modu':x='<p>Tam yetki etkin</p><small>Dosyalar ve kabuk komutları ayrıca onay sorulmadan işlenir. Windows sürümü yönetici olarak başlar. Dosya içerikleri ve komut sonuçları modele gönderilebilir.</small>';break
 case 'Komutlar':x='<small>Ctrl + K ile ara · Enter ile gönder · Shift + Enter ile satır ekle</small>'+['/model','/auto','/clear','/save','/exit'].map((c,i)=>item(c,['Model değiştir','Çalışma yetkisi','Geçmişi temizle','Dışa aktar','Sekmeyi kapat'][i],'fill("'+c+'");send()')).join('');break
 default:x=state.disabled.includes(1)?'read_file kapalı':'<pre>'+esc(state.files[t])+'</pre>'+item('İndir',t,'download($("title").textContent,state.files[$("title").textContent])')
 }
 $('content').innerHTML=x;document.body.classList.remove('mobile');if(!d.open)d.showModal()
}
q.oninput=()=>{s.draft=q.value;persist()}
q.onkeydown=e=>{if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing){e.preventDefault();send()}}
$('upload').onchange=e=>{s.files.push(...Array.from(e.target.files,f=>f.name));e.target.value='';draw();toast('Demoya yalnızca dosya adı eklendi')}
document.onkeydown=e=>{if(e.ctrlKey&&['k','n'].includes(e.key)){e.preventDefault();e.key==='k'?panel('Ara'):fresh()}if(e.key==='Escape'){document.body.classList.remove('mobile');document.getElementById('session-menu')?.remove()}}
d.onclick=e=>{if(e.target===d&&e.clientX<d.getBoundingClientRect().left||e.target===d&&e.clientX>d.getBoundingClientRect().right)d.close()}

function providerBox(){
 return '<div class=providerbox><strong>OpenCode Go</strong><small id=keyInfo>'+(live?(ready?'Anahtar tanımlı · Değiştirmek için yenisini gir.':'API anahtarını gir.'):'Önizleme · Anahtarı kaydetmek için vaio_agent.exe ile aç.')+'</small><label for=apiKey>API anahtarı</label><input id=apiKey type=password autocomplete=off spellcheck=false maxlength=4096 placeholder="••••••••••••••••" '+(!live?'disabled':'')+'><div class=row><button class=primary id=store '+(!live?'disabled':'')+' onclick="changeKey(false)">Anahtarı kaydet</button>'+(live&&ready?'<button onclick="changeKey(true)">Kaldır</button>':'')+'</div><small>'+(live?'Windows’ta hesap şifrelemesiyle saklanır. Linux’ta yalnızca bu çalıştırma için geçerlidir.':'Demo anahtar kabul etmez.')+'</small></div>'
}
async function api(data){
 let r=await fetch('/agent',{method:'POST',headers:{Authorization:'Bearer '+auth,'Content-Type':'application/json'},body:JSON.stringify(data)})
 if(!r.ok)throw Error(await r.text())
 return r.json()
}
function badge(){document.querySelector('.provider small').textContent=ready?'Hazır':'Anahtar gerekli';document.querySelector('.dot').style.background=ready?'#76efad':'#edbd72'}
async function changeKey(remove){
 let field=$('apiKey'),value=field.value.trim()
 if(!remove&&!value){$('keyInfo').textContent='Önce anahtarı gir.';return}
 if(remove&&!confirm('Kayıtlı OpenCode Go anahtarını kaldır?'))return
 field.value=''
 try{ready=(await api({action:'key',key:remove?'':value})).ready;badge();d.close();toast(remove?'Anahtar kaldırıldı':'Anahtar kaydedildi');q.focus()}catch(e){toast(e.message)}
}
async function executeTask(v){
 if(!ready)return panel('Ayarlar')
 if(working)return toast('Geçerli işlem devam ediyor')
 working=true
 const target=s
 if(!s.log.length)s.name=v.slice(0,42)
 const m={user:v,agent:agents[s.agent],reply:'Çalışıyor…'}
 s.log.push(m);s.draft='';s.steps=0;draw()
 try{
 const data=await api({action:'chat',session:target.sid,model:modelIDs[target.model],text:v,profile:agents[target.agent]+' '+state.memory,disabled:state.disabled.map(i=>tools[i])})
 m.reply=(data.calls.length?data.calls.join(' → ')+'\n\n':'')+data.reply
 target.steps=data.calls.length
 }catch(e){m.reply='Hata · '+e.message}
 finally{working=false;draw()}
}
async function init(){
 if(live){
 document.title='Vaio Agent'
 document.querySelector('[title="Dosya ekle"]').hidden=true
 try{const info=await api({action:'status'});cwd=info.cwd;ready=info.ready;badge()
 if(!modelIDs.includes(info.model)){models.push(info.model);modelIDs.push(info.model)}
 state.items[0].model=modelIDs.indexOf(info.model)
 draw();if(!ready)panel('Ayarlar')
 }catch(e){toast('Bağlantı kurulamadı. EXE’yi yeniden aç.')}
 }else draw()
}
document.addEventListener('keydown',e=>{if(e.key==='Enter'&&live&&e.target.id==='apiKey'){e.preventDefault();changeKey(false)}})
init()
