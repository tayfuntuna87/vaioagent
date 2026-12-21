const fs=require('fs'),lib=require('lucide'),read=f=>fs.readFileSync(f,'utf8')
const html=read("ui.html").replace('</style>', '.providerbox{padding:16px;background:#100f17;border:1px solid #413850;border-radius:12px;margin-bottom:12px}.providerbox label{display:block;margin-top:16px;font-size:14px}button:disabled{opacity:.55;cursor:default}.providerbox .row{margin-bottom:8px}dialog{max-height:90dvh} #folder{max-width:230px}</style>').replace('Onay açık','Tam yetki').replace('APPJS',()=>read('live.js')).replace(/@([A-Z]\w*)/g,(_,k)=>'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">'+lib[k].map(([t,a])=>'<'+t+' '+Object.entries(a).map(([n,v])=>n+'="'+v+'"').join(' ')+'/>').join('')+'</svg>').replace('ARTDATA','data:image/png;base64,'+fs.readFileSync('concept.png').toString('base64'))
fs.writeFileSync('../Vaio.html',html+'<!--'+read('node_modules/lucide/LICENSE').replaceAll('--','—')+'-->')


