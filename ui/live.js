const live=location.hostname==='127.0.0.1'&&/^#[a-f0-9]{64}$/.test(location.hash)
const auth=live?location.hash.slice(1):''
const LANGS=[
 {code:'en',name:'English',ai:'English'},
 {code:'zh',name:'中文',ai:'Simplified Chinese'},
 {code:'hi',name:'हिन्दी',ai:'Hindi'},
 {code:'es',name:'Español',ai:'Spanish'},
 {code:'fr',name:'Français',ai:'French'},
 {code:'ar',name:'العربية',ai:'Arabic',rtl:true},
 {code:'bn',name:'বাংলা',ai:'Bengali'},
 {code:'pt',name:'Português',ai:'Portuguese'},
 {code:'ru',name:'Русский',ai:'Russian'},
 {code:'tr',name:'Türkçe',ai:'Turkish'}
]
const I18N={
 en:{
  closePanel:'Close panel',newSession:'New session',search:'Search',agents:'Agents',tools:'Tools',skills:'Skills',scheduler:'Scheduler',files:'Files',
  recentSessions:'Recent sessions',settings:'Settings',menu:'Menu',newTab:'New tab',sessionDetails:'Session details',
  heroTitle:'What shall we do today?',preset0:'Inspect project',preset1:'Debug issue',preset2:'Write code',
  taskLabel:'Task',taskPlaceholder:'Write a task or type / for commands',attachFile:'Attach file',workspace:'Workspace',
  selectModel:'Select model',send:'Send',close:'Close',fullAccess:'Full access',steps:'steps',
  noSessions:'No sessions found',deleteChat:'Delete chat',waitDelete:'Finish current task before deleting',chatDeleted:'Chat deleted',
  closeTab:'Close tab',copy:'Copy',editAgain:'Edit again',copied:'Copied',clipboardDenied:'Clipboard permission required',
  approve:'Approve',reject:'Reject',working:'Working…',busy:'A task is already running',error:'Error',
  ready:'Ready',keyRequired:'Key required',language:'Language',model:'Model',permissions:'Permissions',commands:'Commands',
  memory:'Memory · local note',memoryPlaceholder:'Your working preferences',save:'Save',
  searchPlaceholder:'Search sessions',selected:'Selected',
  agentNames:['General assistant','Code specialist','Analyst','Planner'],
  agentDescs:['All tasks','Code & tests','Project inspection','Planning only'],
  toolDescs:['List folder','Read file','Write file','Run command'],
  on:'On',off:'Off',
  schedulerNote:'Daily task drafts are saved in this browser. Demo does not run in background.',
  jobPlaceholder:'Task description',addPlan:'Add plan',daily:'Daily',openDraft:'Open draft',delete:'Delete',jobRequired:'Task and time required',
  listFolder:'List folder',listFolderPrompt:'List the files in the working folder.',
  demoWorkspace:'Sample workspace',previewDownload:'Preview & download',attachNameOnly:'Only file name is added to chat',
  renameSave:'Save name',exportMd:'Export Markdown',exportJson:'Export JSON',msgPairs:'message pairs',sessionHistory:'Session history',
  clearHistory:'Clear history',thisSessionOnly:'This session only',clearThisSession:'Clear this session',historyWillClear:'History will be cleared',
  workspaceHint:'You can also access other folders using absolute paths.',demoProjectName:'Demo project name',
  approvalTitle:'Approval mode',approvalEnabled:'Full access enabled',
  approvalDesc:'Files and shell commands run without per-action confirmation. File contents and command outputs may be sent to the model.',
  commandsHint:'Ctrl + K to search · Enter to send · Shift + Enter for new line',
  cmdDescs:['Change model','Permissions','Clear history','Export','Close tab'],
  apiKey:'API key',keyDefined:'Key configured · Enter a new one to replace.',keyMissing:'Enter your API key.',
  keyDemo:'Preview · Open with vaio_agent to save a key.',saveKey:'Save key',remove:'Remove',
  keyStorageNote:'Stored locally in ~/.config/vaio-agent/api_key (0600) on Linux, DPAPI on Windows.',
  demoNoKey:'Demo does not accept API keys.',enterKeyFirst:'Enter the API key first.',
  confirmRemoveKey:'Remove the saved OpenCode Go API key?',keyRemoved:'Key removed',keySaved:'Key saved',
  connFailed:'Connection failed. Restart Vaio Agent.',noStorage:'Persistent storage unavailable',
  fileAddedDemo:'Only file name added in demo',answerPending:'Answer the pending action first',
  previewReply:'Preview mode · Run via vaio_agent for live model responses.',
  rejectedReply:'Action rejected. Sample workspace unchanged.',toolDisabled:'Tool disabled. Enable it under Tools.',
  demoFileCreated:'Sample sum.go created. Download it under Files.',
  demoTestFail:'Sample test result · FAIL\nTestTimeout did not finish within 60s.',
  presets:['Inspect the project structure and summarize key files.','Run tests and find the root cause of the error.','Write a Go function that adds two numbers.'],
  checkUpdates:'Check for Updates',updates:'Updates',checkingUpdates:'Checking for updates…',
  upToDate:'You are up to date!',updateAvailable:'New version available!',
  currentVersion:'Current version',latestVersion:'Latest version',
  downloadInstall:'Download & Install',openDownloadPage:'Open Download Page',
  downloadingUpdate:'Downloading update…',updateDemo:'Run via vaio_agent to check for updates.',
  fetchFree:'Fetch Free Models'
 },
 zh:{
  closePanel:'关闭侧边栏',newSession:'新建会话',search:'搜索',agents:'智能体',tools:'工具',scheduler:'计划任务',files:'文件',
  recentSessions:'最近会话',settings:'设置',menu:'菜单',newTab:'新标签页',sessionDetails:'会话详情',
  heroTitle:'今天做什么？',preset0:'检查项目',preset1:'调试问题',preset2:'编写代码',
  taskLabel:'任务',taskPlaceholder:'输入任务或输入 / 查看命令',attachFile:'附加文件',workspace:'工作区',
  selectModel:'选择模型',send:'发送',close:'关闭',fullAccess:'完全权限',steps:'步',
  noSessions:'未找到会话',deleteChat:'删除对话',waitDelete:'请等待当前任务完成后再删除',chatDeleted:'对话已删除',
  closeTab:'关闭标签页',copy:'复制',editAgain:'重新编辑',copied:'已复制',clipboardDenied:'需要剪贴板权限',
  approve:'批准',reject:'拒绝',working:'处理中…',busy:'当前任务正在进行中',error:'错误',
  ready:'就绪',keyRequired:'需要密钥',language:'语言',model:'模型',permissions:'权限',commands:'命令',
  memory:'记忆 · 本地备注',memoryPlaceholder:'你的工作偏好',save:'保存',
  searchPlaceholder:'搜索会话',selected:'已选',
  agentNames:['通用助手','代码专家','分析师','规划师'],
  agentDescs:['所有任务','代码与测试','项目检查','仅规划'],
  toolDescs:['列出目录','读取文件','写入文件','执行命令'],
  on:'开启',off:'关闭',
  schedulerNote:'每日任务草稿保存在此浏览器中。演示模式不会在后台运行。',
  jobPlaceholder:'任务描述',addPlan:'添加计划',daily:'每天',openDraft:'打开草稿',delete:'删除',jobRequired:'请填写任务和时间',
  listFolder:'列出目录',listFolderPrompt:'列出工作目录中的文件。',
  demoWorkspace:'示例工作区',previewDownload:'预览并下载',attachNameOnly:'仅将文件名添加到对话',
  renameSave:'保存名称',exportMd:'导出 Markdown',exportJson:'导出 JSON',msgPairs:'组对话',sessionHistory:'会话历史',
  clearHistory:'清空历史',thisSessionOnly:'仅当前会话',clearThisSession:'清空此会话',historyWillClear:'历史记录将被清空',
  workspaceHint:'也可以使用绝对路径访问其他文件夹。',demoProjectName:'演示项目名称',
  approvalTitle:'授权模式',approvalEnabled:'已启用完全权限',
  approvalDesc:'文件和 Shell 命令将无需逐项确认直接执行。文件内容和命令输出可能会发送给模型。',
  commandsHint:'Ctrl + K 搜索 · Enter 发送 · Shift + Enter 换行',
  cmdDescs:['切换模型','权限','清空历史','导出','关闭标签页'],
  apiKey:'API 密钥',keyDefined:'已配置密钥 · 输入新密钥以替换。',keyMissing:'请输入 API 密钥。',
  keyDemo:'预览模式 · 请通过 vaio_agent 打开以保存密钥。',saveKey:'保存密钥',remove:'移除',
  keyStorageNote:'Linux 下保存在 ~/.config/vaio-agent/api_key (0600)，Windows 下使用 DPAPI 加密。',
  demoNoKey:'演示模式不接受 API 密钥。',enterKeyFirst:'请先输入 API 密钥。',
  confirmRemoveKey:'移除已保存的 OpenCode Go API 密钥？',keyRemoved:'密钥已移除',keySaved:'密钥已保存',
  connFailed:'连接失败，请重启 Vaio Agent。',noStorage:'无法使用本地存储',
  fileAddedDemo:'演示模式下仅添加了文件名',answerPending:'请先处理待确认操作',
  previewReply:'预览模式 · 请运行 vaio_agent 获取实时模型回复。',
  rejectedReply:'操作已拒绝，示例工作区未更改。',toolDisabled:'工具已禁用，请在工具面板中启用。',
  demoFileCreated:'已创建示例 sum.go，可在文件面板下载。',
  demoTestFail:'示例测试结果 · FAIL\nTestTimeout 在 60 秒内未完成。',
  presets:['检查项目结构并总结关键文件。','运行测试并找出错误根源。','用 Go 编写一个两数相加的函数。']
 },
 hi:{
  closePanel:'पैनल बंद करें',newSession:'नया सत्र',search:'खोजें',agents:'एजेंट',tools:'टूल्स',scheduler:'शेड्यूलर',files:'फ़ाइलें',
  recentSessions:'हालिया सत्र',settings:'सेटिंग्स',menu:'मेनू',newTab:'नया टैब',sessionDetails:'सत्र विवरण',
  heroTitle:'आज क्या करें?',preset0:'प्रोजेक्ट जांचें',preset1:'बग ठीक करें',preset2:'कोड लिखें',
  taskLabel:'कार्य',taskPlaceholder:'कार्य लिखें या कमांड के लिए / टाइप करें',attachFile:'फ़ाइल जोड़ें',workspace:'वर्कस्पेस',
  selectModel:'मॉडल चुनें',send:'भेजें',close:'बंद करें',fullAccess:'पूर्ण पहुँच',steps:'चरण',
  noSessions:'कोई सत्र नहीं मिला',deleteChat:'चैट हटाएँ',waitDelete:'हटाने से पहले वर्तमान कार्य पूरा होने दें',chatDeleted:'चैट हटाई गई',
  closeTab:'टैब बंद करें',copy:'कॉपी',editAgain:'फिर संपादित करें',copied:'कॉपी हुआ',clipboardDenied:'क्लिपबोर्ड अनुमति आवश्यक है',
  approve:'स्वीकारें',reject:'अस्वीकारें',working:'चल रहा है…',busy:'एक कार्य पहले से चल रहा है',error:'त्रुटि',
  ready:'तैयार',keyRequired:'कुंजी आवश्यक',language:'भाषा',model:'मॉडल',permissions:'अनुमतियाँ',commands:'कमांड',
  memory:'मेमोरी · स्थानीय नोट',memoryPlaceholder:'आपकी कार्य प्राथमिकताएँ',save:'सहेजें',
  searchPlaceholder:'सत्र खोजें',selected:'चयनित',
  agentNames:['सामान्य सहायक','कोड विशेषज्ञ','विश्लेषक','योजनाकार'],
  agentDescs:['सभी कार्य','कोड और टेस्ट','प्रोजेक्ट निरीक्षण','केवल योजना'],
  toolDescs:['फ़ोल्डर सूची','फ़ाइल पढ़ें','फ़ाइल लिखें','कमांड चलाएँ'],
  on:'चालू',off:'बंद',
  schedulerNote:'दैनिक कार्य ड्राफ़्ट इस ब्राउज़र में सहेजे जाते हैं।',
  jobPlaceholder:'कार्य विवरण',addPlan:'योजना जोड़ें',daily:'रोज़',openDraft:'ड्राफ़्ट खोलें',delete:'हटाएँ',jobRequired:'कार्य और समय आवश्यक है',
  listFolder:'फ़ोल्डर सूची देखें',listFolderPrompt:'वर्किंग फ़ोल्डर की फ़ाइलें सूचीबद्ध करें।',
  demoWorkspace:'नमूना वर्कस्पेस',previewDownload:'पूर्वावलोकन व डाउनलोड',attachNameOnly:'केवल फ़ाइल नाम चैट में जोड़ा जाएगा',
  renameSave:'नाम सहेजें',exportMd:'Markdown निर्यात',exportJson:'JSON निर्यात',msgPairs:'संदेश जोड़े',sessionHistory:'सत्र इतिहास',
  clearHistory:'इतिहास साफ़ करें',thisSessionOnly:'केवल यह सत्र',clearThisSession:'यह सत्र साफ़ करें',historyWillClear:'इतिहास साफ़ हो जाएगा',
  workspaceHint:'आप पूर्ण पथ से अन्य फ़ोल्डर भी खोल सकते हैं।',demoProjectName:'डेमो प्रोजेक्ट नाम',
  approvalTitle:'अनुमोदन मोड',approvalEnabled:'पूर्ण पहुँच सक्रिय',
  approvalDesc:'फ़ाइलें और शेल कमांड बिना प्रत्येक पुष्टि के चलते हैं। फ़ाइल सामग्री मॉडल को भेजी जा सकती है।',
  commandsHint:'Ctrl + K खोजें · Enter भेजें · Shift + Enter नई पंक्ति',
  cmdDescs:['मॉडल बदलें','अनुमतियाँ','इतिहास साफ़ करें','निर्यात','टैब बंद करें'],
  apiKey:'API कुंजी',keyDefined:'कुंजी सेट है · बदलने के लिए नई दर्ज करें।',keyMissing:'API कुंजी दर्ज करें।',
  keyDemo:'पूर्वावलोकन · कुंजी सहेजने के लिए vaio_agent से खोलें।',saveKey:'कुंजी सहेजें',remove:'हटाएँ',
  keyStorageNote:'Linux में ~/.config/vaio-agent/api_key (0600) और Windows में DPAPI द्वारा सुरक्षित।',
  demoNoKey:'डेमो API कुंजी स्वीकार नहीं करता।',enterKeyFirst:'पहले API कुंजी दर्ज करें।',
  confirmRemoveKey:'सहेजी गई OpenCode Go कुंजी हटाएँ?',keyRemoved:'कुंजी हटाई गई',keySaved:'कुंजी सहेजी गई',
  connFailed:'कनेक्शन विफल। Vaio Agent पुनः प्रारंभ करें।',noStorage:'स्थानीय संग्रहण उपलब्ध नहीं',
  fileAddedDemo:'डेमो में केवल फ़ाइल नाम जोड़ा गया',answerPending:'पहले लंबित क्रिया का उत्तर दें',
  previewReply:'पूर्वावलोकन मोड · लाइव उत्तर के लिए vaio_agent चलाएँ।',
  rejectedReply:'क्रिया अस्वीकृत।',toolDisabled:'टूल बंद है।',
  demoFileCreated:'नमूना sum.go बन गया।',demoTestFail:'नमूना टेस्ट परिणाम · FAIL',
  presets:['प्रोजेक्ट संरचना जांचें और मुख्य फ़ाइलों का सारांश दें।','टेस्ट चलाएँ और त्रुटि का कारण खोजें।','Go में दो संख्याएँ जोड़ने वाला फ़ंक्शन लिखें।']
 },
 es:{
  closePanel:'Cerrar panel',newSession:'Nueva sesión',search:'Buscar',agents:'Agentes',tools:'Herramientas',scheduler:'Programador',files:'Archivos',
  recentSessions:'Sesiones recientes',settings:'Ajustes',menu:'Menú',newTab:'Nueva pestaña',sessionDetails:'Detalles de sesión',
  heroTitle:'¿Qué hacemos hoy?',preset0:'Inspeccionar proyecto',preset1:'Depurar error',preset2:'Escribir código',
  taskLabel:'Tarea',taskPlaceholder:'Escribe una tarea o / para comandos',attachFile:'Adjuntar archivo',workspace:'Espacio de trabajo',
  selectModel:'Seleccionar modelo',send:'Enviar',close:'Cerrar',fullAccess:'Acceso total',steps:'pasos',
  noSessions:'No se encontraron sesiones',deleteChat:'Eliminar chat',waitDelete:'Espera a que termine la tarea actual',chatDeleted:'Chat eliminado',
  closeTab:'Cerrar pestaña',copy:'Copiar',editAgain:'Editar de nuevo',copied:'Copiado',clipboardDenied:'Permiso de portapapeles requerido',
  approve:'Aprobar',reject:'Rechazar',working:'Trabajando…',busy:'Ya hay una tarea en curso',error:'Error',
  ready:'Listo',keyRequired:'Falta clave',language:'Idioma',model:'Modelo',permissions:'Permisos',commands:'Comandos',
  memory:'Memoria · nota local',memoryPlaceholder:'Tus preferencias de trabajo',save:'Guardar',
  searchPlaceholder:'Buscar sesiones',selected:'Seleccionado',
  agentNames:['Asistente general','Especialista en código','Analista','Planificador'],
  agentDescs:['Todas las tareas','Código y pruebas','Revisión de proyecto','Solo planificación'],
  toolDescs:['Listar carpeta','Leer archivo','Escribir archivo','Ejecutar comando'],
  on:'Activo',off:'Inactivo',
  schedulerNote:'Los borradores diarios se guardan en este navegador. La demo no corre en segundo plano.',
  jobPlaceholder:'Descripción de la tarea',addPlan:'Añadir plan',daily:'Diario',openDraft:'Abrir borrador',delete:'Eliminar',jobRequired:'Se requiere tarea y hora',
  listFolder:'Listar carpeta',listFolderPrompt:'Lista los archivos del directorio de trabajo.',
  demoWorkspace:'Espacio de ejemplo',previewDownload:'Vista previa y descarga',attachNameOnly:'Solo se añade el nombre del archivo',
  renameSave:'Guardar nombre',exportMd:'Exportar Markdown',exportJson:'Exportar JSON',msgPairs:'pares de mensajes',sessionHistory:'Historial de sesión',
  clearHistory:'Limpiar historial',thisSessionOnly:'Solo esta sesión',clearThisSession:'Limpiar esta sesión',historyWillClear:'Se borrará el historial',
  workspaceHint:'También puedes acceder a otras carpetas con rutas absolutas.',demoProjectName:'Nombre del proyecto demo',
  approvalTitle:'Modo de aprobación',approvalEnabled:'Acceso total activado',
  approvalDesc:'Los archivos y comandos se ejecutan sin confirmación individual. El contenido puede enviarse al modelo.',
  commandsHint:'Ctrl + K buscar · Enter enviar · Shift + Enter nueva línea',
  cmdDescs:['Cambiar modelo','Permisos','Limpiar historial','Exportar','Cerrar pestaña'],
  apiKey:'Clave API',keyDefined:'Clave configurada · Introduce una nueva para reemplazar.',keyMissing:'Introduce tu clave API.',
  keyDemo:'Vista previa · Abre con vaio_agent para guardar la clave.',saveKey:'Guardar clave',remove:'Quitar',
  keyStorageNote:'En Linux se guarda en ~/.config/vaio-agent/api_key (0600); en Windows con DPAPI.',
  demoNoKey:'La demo no acepta claves API.',enterKeyFirst:'Introduce primero la clave API.',
  confirmRemoveKey:'¿Quitar la clave de OpenCode Go guardada?',keyRemoved:'Clave eliminada',keySaved:'Clave guardada',
  connFailed:'Error de conexión. Reinicia Vaio Agent.',noStorage:'Almacenamiento no disponible',
  fileAddedDemo:'Solo se añadió el nombre en modo demo',answerPending:'Responde primero la acción pendiente',
  previewReply:'Modo vista previa · Ejecuta vaio_agent para respuestas en vivo.',
  rejectedReply:'Acción rechazada.',toolDisabled:'Herramienta desactivada.',
  demoFileCreated:'Se creó sum.go de ejemplo.',demoTestFail:'Resultado de prueba de ejemplo · FAIL',
  presets:['Inspecciona la estructura del proyecto y resume los archivos clave.','Ejecuta las pruebas y encuentra la causa del error.','Escribe una función en Go que sume dos números.']
 },
 fr:{
  closePanel:'Fermer le panneau',newSession:'Nouvelle session',search:'Rechercher',agents:'Agents',tools:'Outils',scheduler:'Planificateur',files:'Fichiers',
  recentSessions:'Sessions récentes',settings:'Paramètres',menu:'Menu',newTab:'Nouvel onglet',sessionDetails:'Détails de session',
  heroTitle:'Que faisons-nous aujourd’hui ?',preset0:'Analyser le projet',preset1:'Déboguer',preset2:'Écrire du code',
  taskLabel:'Tâche',taskPlaceholder:'Écrivez une tâche ou / pour les commandes',attachFile:'Joindre un fichier',workspace:'Espace de travail',
  selectModel:'Choisir le modèle',send:'Envoyer',close:'Fermer',fullAccess:'Accès complet',steps:'étapes',
  noSessions:'Aucune session trouvée',deleteChat:'Supprimer',waitDelete:'Terminez la tâche en cours avant de supprimer',chatDeleted:'Discussion supprimée',
  closeTab:'Fermer l’onglet',copy:'Copier',editAgain:'Modifier',copied:'Copié',clipboardDenied:'Autorisation presse-papiers requise',
  approve:'Approuver',reject:'Refuser',working:'En cours…',busy:'Une tâche est déjà en cours',error:'Erreur',
  ready:'Prêt',keyRequired:'Clé requise',language:'Langue',model:'Modèle',permissions:'Permissions',commands:'Commandes',
  memory:'Mémoire · note locale',memoryPlaceholder:'Vos préférences de travail',save:'Enregistrer',
  searchPlaceholder:'Rechercher des sessions',selected:'Sélectionné',
  agentNames:['Assistant général','Expert code','Analyste','Planificateur'],
  agentDescs:['Toutes tâches','Code et tests','Inspection de projet','Planification seule'],
  toolDescs:['Lister dossier','Lire fichier','Écrire fichier','Exécuter commande'],
  on:'Activé',off:'Désactivé',
  schedulerNote:'Les brouillons quotidiens sont sauvegardés dans ce navigateur.',
  jobPlaceholder:'Description de la tâche',addPlan:'Ajouter',daily:'Quotidien',openDraft:'Ouvrir',delete:'Supprimer',jobRequired:'Tâche et heure requises',
  listFolder:'Lister le dossier',listFolderPrompt:'Liste les fichiers du dossier de travail.',
  demoWorkspace:'Espace de démo',previewDownload:'Aperçu et téléchargement',attachNameOnly:'Seul le nom du fichier est ajouté',
  renameSave:'Enregistrer le nom',exportMd:'Exporter Markdown',exportJson:'Exporter JSON',msgPairs:'paires',sessionHistory:'Historique',
  clearHistory:'Effacer l’historique',thisSessionOnly:'Cette session uniquement',clearThisSession:'Effacer cette session',historyWillClear:'L’historique sera effacé',
  workspaceHint:'Vous pouvez aussi utiliser des chemins absolus.',demoProjectName:'Nom du projet démo',
  approvalTitle:'Mode d’approbation',approvalEnabled:'Accès complet activé',
  approvalDesc:'Les fichiers et commandes s’exécutent sans confirmation. Le contenu peut être envoyé au modèle.',
  commandsHint:'Ctrl + K rechercher · Entrée envoyer · Maj + Entrée nouvelle ligne',
  cmdDescs:['Changer de modèle','Permissions','Effacer','Exporter','Fermer l’onglet'],
  apiKey:'Clé API',keyDefined:'Clé configurée · Saisissez-en une nouvelle pour remplacer.',keyMissing:'Entrez votre clé API.',
  keyDemo:'Aperçu · Ouvrez avec vaio_agent pour enregistrer la clé.',saveKey:'Enregistrer',remove:'Supprimer',
  keyStorageNote:'Stockée dans ~/.config/vaio-agent/api_key (0600) sous Linux, DPAPI sous Windows.',
  demoNoKey:'La démo n’accepte pas de clé API.',enterKeyFirst:'Entrez d’abord la clé API.',
  confirmRemoveKey:'Supprimer la clé OpenCode Go enregistrée ?',keyRemoved:'Clé supprimée',keySaved:'Clé enregistrée',
  connFailed:'Connexion échouée. Redémarrez Vaio Agent.',noStorage:'Stockage indisponible',
  fileAddedDemo:'Seul le nom a été ajouté en démo',answerPending:'Répondez d’abord à l’action en attente',
  previewReply:'Mode aperçu · Lancez vaio_agent pour des réponses réelles.',
  rejectedReply:'Action refusée.',toolDisabled:'Outil désactivé.',
  demoFileCreated:'Fichier sum.go créé.',demoTestFail:'Résultat test démo · FAIL',
  presets:['Inspecte la structure du projet et résume les fichiers clés.','Lance les tests et trouve la cause de l’erreur.','Écris une fonction Go qui additionne deux nombres.']
 },
 ar:{
  closePanel:'إغلاق اللوحة',newSession:'جلسة جديدة',search:'بحث',agents:'الوكلاء',tools:'الأدوات',scheduler:'المجدول',files:'الملفات',
  recentSessions:'الجلسات الأخيرة',settings:'الإعدادات',menu:'القائمة',newTab:'تبويب جديد',sessionDetails:'تفاصيل الجلسة',
  heroTitle:'ماذا سنفعل اليوم؟',preset0:'فحص المشروع',preset1:'إصلاح خطأ',preset2:'كتابة كود',
  taskLabel:'المهمة',taskPlaceholder:'اكتب مهمة أو / لعرض الأوامر',attachFile:'إرفاق ملف',workspace:'مساحة العمل',
  selectModel:'اختر النموذج',send:'إرسال',close:'إغلاق',fullAccess:'وصول كامل',steps:'خطوات',
  noSessions:'لا توجد جلسات',deleteChat:'حذف المحادثة',waitDelete:'انتظر انتهاء المهمة الحالية',chatDeleted:'تم حذف المحادثة',
  closeTab:'إغلاق التبويب',copy:'نسخ',editAgain:'تعديل',copied:'تم النسخ',clipboardDenied:'مطلوب إذن الحافظة',
  approve:'موافقة',reject:'رفض',working:'جارٍ العمل…',busy:'هناك مهمة قيد التنفيذ',error:'خطأ',
  ready:'جاهز',keyRequired:'المفتاح مطلوب',language:'اللغة',model:'النموذج',permissions:'الصلاحيات',commands:'الأوامر',
  memory:'الذاكرة · ملاحظة محلية',memoryPlaceholder:'تفضيلات العمل',save:'حفظ',
  searchPlaceholder:'البحث في الجلسات',selected:'محدد',
  agentNames:['مساعد عام','خبير برمجة','محلل','مخطط'],
  agentDescs:['جميع المهام','كود واختبارات','فحص المشروع','تخطيط فقط'],
  toolDescs:['عرض المجلد','قراءة ملف','كتابة ملف','تشغيل أمر'],
  on:'مفعّل',off:'معطّل',
  schedulerNote:'تُحفظ مسودات المهام اليومية في هذا المتصفح.',
  jobPlaceholder:'وصف المهمة',addPlan:'إضافة خطة',daily:'يومياً',openDraft:'فتح المسودة',delete:'حذف',jobRequired:'المهمة والوقت مطلوبان',
  listFolder:'عرض المجلد',listFolderPrompt:'اعرض الملفات في مجلد العمل.',
  demoWorkspace:'مساحة تجريبية',previewDownload:'معاينة وتنزيل',attachNameOnly:'يُضاف اسم الملف فقط',
  renameSave:'حفظ الاسم',exportMd:'تصدير Markdown',exportJson:'تصدير JSON',msgPairs:'أزواج رسائل',sessionHistory:'سجل الجلسة',
  clearHistory:'مسح السجل',thisSessionOnly:'هذه الجلسة فقط',clearThisSession:'مسح هذه الجلسة',historyWillClear:'سيتم مسح السجل',
  workspaceHint:'يمكنك الوصول إلى مجلدات أخرى باستخدام المسارات المطلقة.',demoProjectName:'اسم المشروع التجريبي',
  approvalTitle:'وضع الموافقة',approvalEnabled:'الوصول الكامل مفعّل',
  approvalDesc:'تُنفذ الملفات والأوامر دون تأكيد فردي وقد تُرسل المحتويات إلى النموذج.',
  commandsHint:'Ctrl + K بحث · Enter إرسال · Shift + Enter سطر جديد',
  cmdDescs:['تغيير النموذج','الصلاحيات','مسح السجل','تصدير','إغلاق التبويب'],
  apiKey:'مفتاح API',keyDefined:'تم ضبط المفتاح · أدخل مفتاحاً جديداً للاستبدال.',keyMissing:'أدخل مفتاح API.',
  keyDemo:'معاينة · افتح عبر vaio_agent لحفظ المفتاح.',saveKey:'حفظ المفتاح',remove:'إزالة',
  keyStorageNote:'يُحفظ في ~/.config/vaio-agent/api_key (0600) على Linux وDPAPI على Windows.',
  demoNoKey:'العرض التجريبي لا يقبل مفاتيح API.',enterKeyFirst:'أدخل مفتاح API أولاً.',
  confirmRemoveKey:'إزالة مفتاح OpenCode Go المحفوظ؟',keyRemoved:'تمت إزالة المفتاح',keySaved:'تم حفظ المفتاح',
  connFailed:'فشل الاتصال. أعد تشغيل Vaio Agent.',noStorage:'التخزين المحلي غير متاح',
  fileAddedDemo:'تمت إضافة اسم الملف فقط',answerPending:'أجب عن الإجراء المعلق أولاً',
  previewReply:'وضع المعاينة · شغّل vaio_agent للردود الحقيقية.',
  rejectedReply:'تم رفض الإجراء.',toolDisabled:'الأداة معطّلة.',
  demoFileCreated:'تم إنشاء sum.go التجريبي.',demoTestFail:'نتيجة اختبار تجريبية · FAIL',
  presets:['افحص بنية المشروع ولخّص الملفات المهمة.','شغّل الاختبارات واعثر على سبب الخطأ.','اكتب دالة بلغة Go لجمع رقمين.']
 },
 bn:{
  closePanel:'প্যানেল বন্ধ করুন',newSession:'নতুন সেশন',search:'অনুসন্ধান',agents:'এজেন্ট',tools:'টুলস',scheduler:'শিডিউলার',files:'ফাইল',
  recentSessions:'সাম্প্রতিক সেশন',settings:'সেটিংস',menu:'মেনু',newTab:'নতুন ট্যাব',sessionDetails:'সেশন বিবরণ',
  heroTitle:'আজ কী করব?',preset0:'প্রজেক্ট দেখুন',preset1:'ডিবাগ করুন',preset2:'কোড লিখুন',
  taskLabel:'কাজ',taskPlaceholder:'কাজ লিখুন বা কমান্ডের জন্য / লিখুন',attachFile:'ফাইল যুক্ত করুন',workspace:'ওয়ার্কস্পেস',
  selectModel:'মডেল বেছে নিন',send:'পাঠান',close:'বন্ধ করুন',fullAccess:'সম্পূর্ণ অ্যাক্সেস',steps:'ধাপ',
  noSessions:'কোনো সেশন পাওয়া যায়নি',deleteChat:'চ্যাট মুছুন',waitDelete:'মুছে ফেলার আগে চলমান কাজ শেষ হতে দিন',chatDeleted:'চ্যাট মুছে ফেলা হয়েছে',
  closeTab:'ট্যাব বন্ধ করুন',copy:'কপি',editAgain:'পুনরায় সম্পাদনা',copied:'কপি হয়েছে',clipboardDenied:'ক্লিপবোর্ড অনুমতি প্রয়োজন',
  approve:'অনুমোদন',reject:'প্রত্যাখ্যান',working:'চলছে…',busy:'একটি কাজ ইতিমধ্যে চলছে',error:'ত্রুটি',
  ready:'প্রস্তুত',keyRequired:'কী প্রয়োজন',language:'ভাষা',model:'মডেল',permissions:'অনুমতি',commands:'কমান্ড',
  memory:'মেমোরি · লোকাল নোট',memoryPlaceholder:'আপনার কাজের পছন্দ',save:'সংরক্ষণ',
  searchPlaceholder:'সেশন খুঁজুন',selected:'নির্বাচিত',
  agentNames:['সাধারণ সহায়ক','কোড বিশেষজ্ঞ','বিশ্লেষক','পরিকল্পক'],
  agentDescs:['সব কাজ','কোড ও টেস্ট','প্রজেক্ট বিশ্লেষণ','শুধু পরিকল্পনা'],
  toolDescs:['ফোল্ডার তালিকা','ফাইল পড়ুন','ফাইল লিখুন','কমান্ড চালান'],
  on:'চালু',off:'বন্ধ',
  schedulerNote:'দৈনিক কাজের খসড়া এই ব্রাউজারে সংরক্ষিত হয়।',
  jobPlaceholder:'কাজের বিবরণ',addPlan:'পরিকল্পনা যোগ করুন',daily:'দৈনিক',openDraft:'খসড়া খুলুন',delete:'মুছুন',jobRequired:'কাজ ও সময় প্রয়োজন',
  listFolder:'ফোল্ডার তালিকা',listFolderPrompt:'ওয়ার্কিং ফোল্ডারের ফাইলগুলোর তালিকা দেখান।',
  demoWorkspace:'নমুনা ওয়ার্কস্পেস',previewDownload:'প্রিভিউ ও ডাউনলোড',attachNameOnly:'শুধু ফাইলের নাম যোগ হবে',
  renameSave:'নাম সংরক্ষণ',exportMd:'Markdown এক্সপোর্ট',exportJson:'JSON এক্সপোর্ট',msgPairs:'বার্তা জোড়া',sessionHistory:'সেশন ইতিহাস',
  clearHistory:'ইতিহাস মুছুন',thisSessionOnly:'শুধু এই সেশন',clearThisSession:'এই সেশন পরিষ্কার করুন',historyWillClear:'ইতিহাস মুছে যাবে',
  workspaceHint:'পূর্ণ পাথ ব্যবহার করে অন্য ফোল্ডারেও প্রবেশ করা যায়।',demoProjectName:'ডেমো প্রজেক্ট নাম',
  approvalTitle:'অনুমোদন মোড',approvalEnabled:'সম্পূর্ণ অ্যাক্সেস চালু',
  approvalDesc:'ফাইল ও শেল কমান্ড আলাদা নিশ্চিতকরণ ছাড়াই চলে।',
  commandsHint:'Ctrl + K খুঁজুন · Enter পাঠান · Shift + Enter নতুন লাইন',
  cmdDescs:['মডেল পরিবর্তন','অনুমতি','ইতিহাস মুছুন','এক্সপোর্ট','ট্যাব বন্ধ করুন'],
  apiKey:'API কী',keyDefined:'কী সেট করা আছে · বদলাতে নতুনটি লিখুন।',keyMissing:'API কী লিখুন।',
  keyDemo:'প্রিভিউ · কী সংরক্ষণে vaio_agent ব্যবহার করুন।',saveKey:'কী সংরক্ষণ',remove:'সরান',
  keyStorageNote:'Linux-এ ~/.config/vaio-agent/api_key (0600) ও Windows-এ DPAPI-তে সংরক্ষিত।',
  demoNoKey:'ডেমো API কী গ্রহণ করে না।',enterKeyFirst:'আগে API কী লিখুন।',
  confirmRemoveKey:'সংরক্ষিত OpenCode Go কী সরাবেন?',keyRemoved:'কী সরানো হয়েছে',keySaved:'কী সংরক্ষিত হয়েছে',
  connFailed:'সংযোগ ব্যর্থ। Vaio Agent আবার চালু করুন।',noStorage:'লোকাল স্টোরেজ নেই',
  fileAddedDemo:'ডেমোতে শুধু ফাইলের নাম যোগ হয়েছে',answerPending:'আগে অপেক্ষমাণ কাজের উত্তর দিন',
  previewReply:'প্রিভিউ মোড · লাইভ উত্তরের জন্য vaio_agent চালান।',
  rejectedReply:'কাজ প্রত্যাখ্যাত হয়েছে।',toolDisabled:'টুল বন্ধ আছে।',
  demoFileCreated:'নমুনা sum.go তৈরি হয়েছে।',demoTestFail:'নমুনা টেস্ট ফলাফল · FAIL',
  presets:['প্রজেক্টের গঠন দেখে মূল ফাইলগুলো সংক্ষেপে বলুন।','টেস্ট চালিয়ে ত্রুটির কারণ খুঁজুন।','Go দিয়ে দুটি সংখ্যা যোগ করার ফাংশন লিখুন।']
 },
 pt:{
  closePanel:'Fechar painel',newSession:'Nova sessão',search:'Pesquisar',agents:'Agentes',tools:'Ferramentas',scheduler:'Agendador',files:'Arquivos',
  recentSessions:'Sessões recentes',settings:'Configurações',menu:'Menu',newTab:'Nova aba',sessionDetails:'Detalhes da sessão',
  heroTitle:'O que vamos fazer hoje?',preset0:'Inspecionar projeto',preset1:'Depurar erro',preset2:'Escrever código',
  taskLabel:'Tarefa',taskPlaceholder:'Digite uma tarefa ou / para comandos',attachFile:'Anexar arquivo',workspace:'Área de trabalho',
  selectModel:'Selecionar modelo',send:'Enviar',close:'Fechar',fullAccess:'Acesso total',steps:'passos',
  noSessions:'Nenhuma sessão encontrada',deleteChat:'Excluir conversa',waitDelete:'Conclua a tarefa atual antes de excluir',chatDeleted:'Conversa excluída',
  closeTab:'Fechar aba',copy:'Copiar',editAgain:'Editar novamente',copied:'Copiado',clipboardDenied:'Permissão de área de transferência necessária',
  approve:'Aprovar',reject:'Rejeitar',working:'Trabalhando…',busy:'Há uma tarefa em andamento',error:'Erro',
  ready:'Pronto',keyRequired:'Chave necessária',language:'Idioma',model:'Modelo',permissions:'Permissões',commands:'Comandos',
  memory:'Memória · nota local',memoryPlaceholder:'Suas preferências de trabalho',save:'Salvar',
  searchPlaceholder:'Pesquisar sessões',selected:'Selecionado',
  agentNames:['Assistente geral','Especialista em código','Analista','Planejador'],
  agentDescs:['Todas as tarefas','Código e testes','Inspeção de projeto','Apenas planejamento'],
  toolDescs:['Listar pasta','Ler arquivo','Escrever arquivo','Executar comando'],
  on:'Ativo',off:'Inativo',
  schedulerNote:'Rascunhos diários ficam salvos neste navegador.',
  jobPlaceholder:'Descrição da tarefa',addPlan:'Adicionar plano',daily:'Diário',openDraft:'Abrir rascunho',delete:'Excluir',jobRequired:'Tarefa e hora são obrigatórias',
  listFolder:'Listar pasta',listFolderPrompt:'Liste os arquivos da pasta de trabalho.',
  demoWorkspace:'Espaço de exemplo',previewDownload:'Prévia e download',attachNameOnly:'Apenas o nome do arquivo é adicionado',
  renameSave:'Salvar nome',exportMd:'Exportar Markdown',exportJson:'Exportar JSON',msgPairs:'pares',sessionHistory:'Histórico da sessão',
  clearHistory:'Limpar histórico',thisSessionOnly:'Apenas esta sessão',clearThisSession:'Limpar esta sessão',historyWillClear:'O histórico será apagado',
  workspaceHint:'Você também pode acessar outras pastas com caminhos absolutos.',demoProjectName:'Nome do projeto demo',
  approvalTitle:'Modo de aprovação',approvalEnabled:'Acesso total ativado',
  approvalDesc:'Arquivos e comandos executam sem confirmação individual. Conteúdos podem ser enviados ao modelo.',
  commandsHint:'Ctrl + K pesquisar · Enter enviar · Shift + Enter nova linha',
  cmdDescs:['Trocar modelo','Permissões','Limpar histórico','Exportar','Fechar aba'],
  apiKey:'Chave API',keyDefined:'Chave configurada · Digite uma nova para substituir.',keyMissing:'Digite sua chave API.',
  keyDemo:'Prévia · Abra com vaio_agent para salvar a chave.',saveKey:'Salvar chave',remove:'Remover',
  keyStorageNote:'No Linux salva em ~/.config/vaio-agent/api_key (0600); no Windows via DPAPI.',
  demoNoKey:'A demo não aceita chaves API.',enterKeyFirst:'Digite a chave API primeiro.',
  confirmRemoveKey:'Remover a chave OpenCode Go salva?',keyRemoved:'Chave removida',keySaved:'Chave salva',
  connFailed:'Falha na conexão. Reinicie o Vaio Agent.',noStorage:'Armazenamento indisponível',
  fileAddedDemo:'Apenas o nome foi adicionado na demo',answerPending:'Responda à ação pendente primeiro',
  previewReply:'Modo prévia · Execute vaio_agent para respostas reais.',
  rejectedReply:'Ação rejeitada.',toolDisabled:'Ferramenta desativada.',
  demoFileCreated:'sum.go de exemplo criado.',demoTestFail:'Resultado de teste de exemplo · FAIL',
  presets:['Inspecione a estrutura do projeto e resuma os arquivos principais.','Execute os testes e encontre a causa do erro.','Escreva uma função em Go que some dois números.']
 },
 ru:{
  closePanel:'Закрыть панель',newSession:'Новая сессия',search:'Поиск',agents:'Агенты',tools:'Инструменты',scheduler:'Планировщик',files:'Файлы',
  recentSessions:'Недавние сессии',settings:'Настройки',menu:'Меню',newTab:'Новая вкладка',sessionDetails:'Детали сессии',
  heroTitle:'Чем займёмся сегодня?',preset0:'Анализ проекта',preset1:'Отладка',preset2:'Написать код',
  taskLabel:'Задача',taskPlaceholder:'Введите задачу или / для команд',attachFile:'Прикрепить файл',workspace:'Рабочая папка',
  selectModel:'Выбрать модель',send:'Отправить',close:'Закрыть',fullAccess:'Полный доступ',steps:'шагов',
  noSessions:'Сессии не найдены',deleteChat:'Удалить чат',waitDelete:'Дождитесь завершения текущей задачи',chatDeleted:'Чат удалён',
  closeTab:'Закрыть вкладку',copy:'Копировать',editAgain:'Редактировать',copied:'Скопировано',clipboardDenied:'Нужен доступ к буферу обмена',
  approve:'Одобрить',reject:'Отклонить',working:'Выполняется…',busy:'Задача уже выполняется',error:'Ошибка',
  ready:'Готово',keyRequired:'Нужен ключ',language:'Язык',model:'Модель',permissions:'Права',commands:'Команды',
  memory:'Память · локальная заметка',memoryPlaceholder:'Ваши предпочтения',save:'Сохранить',
  searchPlaceholder:'Поиск сессий',selected:'Выбрано',
  agentNames:['Общий ассистент','Эксперт по коду','Аналитик','Планировщик'],
  agentDescs:['Все задачи','Код и тесты','Анализ проекта','Только планирование'],
  toolDescs:['Список файлов','Читать файл','Записать файл','Выполнить команду'],
  on:'Вкл',off:'Выкл',
  schedulerNote:'Черновики ежедневных задач хранятся в этом браузере.',
  jobPlaceholder:'Описание задачи',addPlan:'Добавить план',daily:'Ежедневно',openDraft:'Открыть',delete:'Удалить',jobRequired:'Укажите задачу и время',
  listFolder:'Список файлов',listFolderPrompt:'Покажи список файлов в рабочей папке.',
  demoWorkspace:'Демо-папка',previewDownload:'Просмотр и загрузка',attachNameOnly:'Добавляется только имя файла',
  renameSave:'Сохранить имя',exportMd:'Экспорт Markdown',exportJson:'Экспорт JSON',msgPairs:'пар сообщений',sessionHistory:'История сессии',
  clearHistory:'Очистить историю',thisSessionOnly:'Только эта сессия',clearThisSession:'Очистить эту сессию',historyWillClear:'История будет очищена',
  workspaceHint:'Также доступны другие папки по абсолютным путям.',demoProjectName:'Имя демо-проекта',
  approvalTitle:'Режим подтверждения',approvalEnabled:'Полный доступ включён',
  approvalDesc:'Файлы и команды выполняются без подтверждения. Содержимое может отправляться модели.',
  commandsHint:'Ctrl + K поиск · Enter отправка · Shift + Enter новая строка',
  cmdDescs:['Сменить модель','Права','Очистить историю','Экспорт','Закрыть вкладку'],
  apiKey:'API-ключ',keyDefined:'Ключ задан · Введите новый для замены.',keyMissing:'Введите API-ключ.',
  keyDemo:'Предпросмотр · Откройте через vaio_agent для сохранения.',saveKey:'Сохранить ключ',remove:'Удалить',
  keyStorageNote:'В Linux хранится в ~/.config/vaio-agent/api_key (0600), в Windows — DPAPI.',
  demoNoKey:'Демо не принимает API-ключи.',enterKeyFirst:'Сначала введите API-ключ.',
  confirmRemoveKey:'Удалить сохранённый ключ OpenCode Go?',keyRemoved:'Ключ удалён',keySaved:'Ключ сохранён',
  connFailed:'Ошибка соединения. Перезапустите Vaio Agent.',noStorage:'Хранилище недоступно',
  fileAddedDemo:'В демо добавлено только имя файла',answerPending:'Сначала ответьте на ожидающее действие',
  previewReply:'Режим предпросмотра · Запустите vaio_agent для живых ответов.',
  rejectedReply:'Действие отклонено.',toolDisabled:'Инструмент отключён.',
  demoFileCreated:'Создан пример sum.go.',demoTestFail:'Пример результата теста · FAIL',
  presets:['Изучи структуру проекта и опиши ключевые файлы.','Запусти тесты и найди причину ошибки.','Напиши функцию на Go для сложения двух чисел.']
 },
 tr:{
  closePanel:'Paneli kapat',newSession:'Yeni oturum',search:'Ara',agents:'Ajanlar',tools:'Araçlar',skills:'Yetenekler',scheduler:'Zamanlayıcı',files:'Dosyalar',
  recentSessions:'Son oturumlar',settings:'Ayarlar',menu:'Menü',newTab:'Yeni sekme',sessionDetails:'Oturum ayrıntıları',
  heroTitle:'Bugün ne yapalım?',preset0:'Projeyi incele',preset1:'Hata ayıkla',preset2:'Kod yaz',
  taskLabel:'Görev',taskPlaceholder:'Bir görev yaz veya / ile komutları gör',attachFile:'Dosya ekle',workspace:'Çalışma alanı',
  selectModel:'Model seç',send:'Gönder',close:'Kapat',fullAccess:'Tam yetki',steps:'adım',
  noSessions:'Oturum bulunamadı',deleteChat:'Sohbeti sil',waitDelete:'İşlem tamamlandıktan sonra sil',chatDeleted:'Sohbet silindi',
  closeTab:'Sekmeyi kapat',copy:'Kopyala',editAgain:'Tekrar düzenle',copied:'Kopyalandı',clipboardDenied:'Pano izni gerekli',
  approve:'Onayla',reject:'Reddet',working:'Çalışıyor…',busy:'Geçerli işlem devam ediyor',error:'Hata',
  ready:'Hazır',keyRequired:'Anahtar gerekli',language:'Dil',model:'Model',permissions:'Çalışma yetkisi',commands:'Komutlar',
  memory:'Hafıza · yerel not',memoryPlaceholder:'Çalışma tercihlerin',save:'Kaydet',
  searchPlaceholder:'Oturumlarda ara',selected:'Seçili',
  agentNames:['Genel asistan','Kod uzmanı','Analist','Planlayıcı'],
  agentDescs:['Tüm görevler','Kod ve testler','Proje inceleme','Yalnızca plan'],
  toolDescs:['Klasör listele','Dosya oku','Dosya yaz','Komut çalıştır'],
  on:'Açık',off:'Kapalı',
  schedulerNote:'Günlük görev taslakları bu tarayıcıda saklanır. Demo arka planda çalışmaz.',
  jobPlaceholder:'Görev tanımı',addPlan:'Plan ekle',daily:'Her gün',openDraft:'Taslağı aç',delete:'Sil',jobRequired:'Görev ve saat gerekli',
  listFolder:'Klasörü listele',listFolderPrompt:'Çalışma klasöründeki dosyaları listele.',
  demoWorkspace:'Örnek çalışma alanı',previewDownload:'Önizle ve indir',attachNameOnly:'Yalnızca dosya adı sohbete eklenir',
  renameSave:'Adı kaydet',exportMd:'Markdown indir',exportJson:'JSON indir',msgPairs:'mesaj çifti',sessionHistory:'Oturum geçmişi',
  clearHistory:'Geçmişi temizle',thisSessionOnly:'Yalnızca bu oturum',clearThisSession:'Bu oturumu temizle',historyWillClear:'Geçmiş silinecek',
  workspaceHint:'Mutlak yollarla diğer klasörlere de erişilebilir.',demoProjectName:'Demo proje adı',
  approvalTitle:'Onay modu',approvalEnabled:'Tam yetki etkin',
  approvalDesc:'Dosyalar ve kabuk komutları ayrıca onay sorulmadan işlenir. Dosya içerikleri ve komut sonuçları modele gönderilebilir.',
  commandsHint:'Ctrl + K ile ara · Enter ile gönder · Shift + Enter ile satır ekle',
  cmdDescs:['Model değiştir','Çalışma yetkisi','Geçmişi temizle','Dışa aktar','Sekmeyi kapat'],
  apiKey:'API anahtarı',keyDefined:'Anahtar tanımlı · Değiştirmek için yenisini gir.',keyMissing:'API anahtarını gir.',
  keyDemo:'Önizleme · Anahtarı kaydetmek için vaio_agent ile aç.',saveKey:'Anahtarı kaydet',remove:'Kaldır',
  keyStorageNote:'Linux’ta ~/.config/vaio-agent/api_key (0600) dosyasında, Windows’ta DPAPI ile saklanır.',
  demoNoKey:'Demo anahtar kabul etmez.',enterKeyFirst:'Önce anahtarı gir.',
  confirmRemoveKey:'Kayıtlı OpenCode Go anahtarını kaldır?',keyRemoved:'Anahtar kaldırıldı',keySaved:'Anahtar kaydedildi',
  connFailed:'Bağlantı kurulamadı. Vaio Agent’ı yeniden aç.',noStorage:'Kalıcı kayıt kullanılamıyor',
  fileAddedDemo:'Demoya yalnızca dosya adı eklendi',answerPending:'Önce bekleyen işlemi yanıtla',
  previewReply:'Önizleme modu · Gerçek yanıt için vaio_agent ile çalıştır.',
  rejectedReply:'İşlem reddedildi. Örnek çalışma alanı değişmedi.',toolDisabled:'Araç kapalı. Araçlar bölümünden etkinleştirebilirsin.',
  demoFileCreated:'Örnek sum.go dosyası oluşturuldu. Dosyalar bölümünden indirebilirsin.',
  demoTestFail:'Örnek test sonucu · FAIL\nTestTimeout 60 saniye içinde tamamlanamadı.',
  presets:['Proje yapısını incele ve önemli dosyaları özetle.','Testleri çalıştır ve hatanın kaynağını bul.','Go ile iki sayıyı toplayan bir fonksiyon yaz.'],
  checkUpdates:'Güncellemeleri kontrol et',updates:'Güncellemeler',checkingUpdates:'Güncellemeler kontrol ediliyor…',
  upToDate:'Güncelsiniz!',updateAvailable:'Yeni sürüm mevcut!',
  currentVersion:'Mevcut sürüm',latestVersion:'En son sürüm',
  downloadInstall:'İndir ve Kur',openDownloadPage:'İndirme Sayfasını Aç',
  downloadingUpdate:'Güncelleme indiriliyor…',updateDemo:'Güncellemeleri kontrol etmek için vaio_agent ile çalıştır.',
  fetchFree:'Ücretsiz modelleri çek'
 }
}
const langKey='vaio.lang'
let lang='en'
try{const saved=localStorage.getItem(langKey);if(saved&&I18N[saved])lang=saved}catch{}
const t=k=>I18N[lang][k]??I18N.en[k]??k
const langMeta=()=>LANGS.find(l=>l.code===lang)||LANGS[0]
const langOptions=()=>LANGS.map(l=>'<option value="'+l.code+'"'+(l.code===lang?' selected':'')+'>'+l.name+'</option>').join('')

let ready=false,syntheticReady=false,working=false,cwd='',currentPanel='',modelIDs=['kimi-k3','deepseek-v4.1-flash','glm-5.3','qwen3.8-max']
const isSynthetic=id=>{const l=String(id||'').toLowerCase();return l.startsWith('syn:')||l.startsWith('synthetic/')}
const isFreeModel=id=>{const l=String(id||'').toLowerCase();return l.endsWith('-free')||l==='big-pickle'}
function mergeModelList(list){
 if(!Array.isArray(list))return 0
 let added=0
 for(const m of list){
  if(!m||!m.id)continue
  const idx=modelIDs.findIndex(x=>x.toLowerCase()===m.id.toLowerCase())
  if(idx>=0){if(m.name)models[idx]=m.name}
  else{models.push(m.name||m.id);modelIDs.push(m.id);added++}
 }
 return added
}
const $=id=>document.getElementById(id),esc=v=>String(v).replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;').replaceAll('"','&quot;'),q=$('q'),d=$('d'),key='vaio.ui.v1'
function inlineMd(s){
 let out=esc(s)
  .replace(/`([^`\n]+)`/g,'<code>$1</code>')
  .replace(/\*\*\*([^*\n]+)\*\*\*/g,'<strong><em>$1</em></strong>')
  .replace(/\*\*([^*\n]+)\*\*/g,'<strong>$1</strong>')
  .replace(/(^|[^*])\*([^*\n]+)\*(?!\*)/g,'$1<em>$2</em>')
  .replace(/(^|[^_])_([^_\n]+)_(?!_)/g,'$1<em>$2</em>')
  .replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g,'<a href="$2" target="_blank" rel="noopener noreferrer" style="color:#a78bfa;text-decoration:underline">$1</a>')
 out=out.replace(/(^|[\s(>])(https?:\/\/[^\s<)"']+)/g,(m,pre,u)=>{
  const clean=u.replace(/[.,;:!?)]+$/,''),tail=u.slice(clean.length)
  return pre+'<a href="'+clean+'" target="_blank" rel="noopener noreferrer" style="color:#a78bfa;text-decoration:underline">'+clean+'</a>'+tail
 })
 return out
}
function renderMd(raw){
 const parts=String(raw||'').split(/(```[\s\S]*?```)/g)
 return parts.map((part,idx)=>{
  if(idx%2===1){
   const code=part.replace(/^```[^\n]*\n?/,'').replace(/```$/,'')
   return '<pre><code>'+esc(code)+'</code></pre>'
  }
  const lines=part.split('\n'),out=[];let list=''
  const closeList=()=>{if(list){out.push('</'+list+'>');list=''}}
  for(const line of lines){
   const tr=line.trim()
   if(!tr){closeList();continue}
   const hm=line.match(/^(#{1,3})\s+(.*)$/)
   if(hm){closeList();const lv=hm[1].length;out.push('<h'+lv+'>'+inlineMd(hm[2])+'</h'+lv+'>');continue}
   if(tr.startsWith('> ')){closeList();out.push('<blockquote>'+inlineMd(tr.slice(2))+'</blockquote>');continue}
   const ul=line.match(/^\s*[-*]\s+(.*)$/)
   if(ul){if(list!=='ul'){closeList();out.push('<ul>');list='ul'}out.push('<li>'+inlineMd(ul[1])+'</li>');continue}
   const ol=line.match(/^\s*\d+\.\s+(.*)$/)
   if(ol){if(list!=='ol'){closeList();out.push('<ol>');list='ol'}out.push('<li>'+inlineMd(ol[1])+'</li>');continue}
   closeList();out.push('<p>'+inlineMd(line)+'</p>')
  }
  closeList()
  return out.join('')
 }).join('')
}
const models=['Kimi K3','DeepSeek V4.1 Flash','GLM 5.3','Qwen 3.8 Max'],tools=['list_dir','read_file','write_file','run_shell']
const empty=()=>({sid:crypto.getRandomValues(new Uint32Array(4)).join('-'),name:t('newSession'),log:[],steps:0,draft:'',files:[],agent:0,model:0,folder:'vaio-project'})
let state={items:[empty()],tabs:[0],id:0,jobs:[],disabled:[],auto:true,memory:'',zoom:100,maxSteps:100,sidebar:true,files:{'README.md':'Vaio Agent • Go 1.20\ngo test ./...','main.go':'package main\nfunc main() {}','tools.go':'package main\n// File and shell tools'}}
if(!live)try{state=JSON.parse(localStorage.getItem(key))||state}catch{}
if(live){state.items=[empty()];state.files={}}
let s,timer

function applyLang(){
 const m=langMeta()
 document.documentElement.lang=lang
 document.documentElement.dir=m.rtl?'rtl':'ltr'
 const sel=$('langSel');if(sel){sel.innerHTML=langOptions();sel.value=lang}
 document.querySelectorAll('[data-i18n]').forEach(el=>{el.textContent=t(el.dataset.i18n)})
 q.placeholder=t('taskPlaceholder');q.setAttribute('aria-label',t('taskLabel'))
 $('btnClosePanel').title=t('closePanel');$('open').title=t('menu');$('btnNewTab').title=t('newTab')
 $('btnSession').title=t('sessionDetails');$('btnAttach').title=t('attachFile');$('btnWorkspace').title=t('workspace')
 $('btnModel').title=t('selectModel');$('btnSend').title=t('send');$('btnCloseDlg').title=t('close')
 if(live)badge()
}
function setLang(code){
 if(!I18N[code])return
 lang=code
 try{localStorage.setItem(langKey,code)}catch{}
 applyLang();draw()
 if(d.open&&currentPanel)panel(currentPanel)
}

let saveTimer,prefsTimer,progTimer,hydrating=false
function applyZoom(z){
 state.zoom=Math.max(75,Math.min(175,Math.round(z||100)))
 document.documentElement.style.fontSize=(15*state.zoom/100)+'px'
 const lbl=document.getElementById('zoomPct');if(lbl)lbl.textContent=state.zoom+'%'
}
function adjustZoom(delta,reset){
 applyZoom(reset?100:(state.zoom||100)+delta)
 saveLivePrefs()
 toast('UI scale: '+state.zoom+'%')
}
function toggleFocusMode(){
 document.body.classList.toggle('focus')
 toast(document.body.classList.contains('focus')?'Focus Mode • F11 / Esc to exit':'Focus Mode off')
}
function saveLivePrefs(){
 if(!live||hydrating)return
 clearTimeout(prefsTimer)
 const cur=state.items[state.id]
 const model=(cur&&modelIDs[cur.model])||''
 const disabled=state.disabled.map(i=>typeof i==='number'?tools[i]:i)
 const jobs=(state.jobs||[]).map(j=>({text:j.v||j.text||'',time:j.time||'09:00'}))
 prefsTimer=setTimeout(()=>{api({action:'save_prefs',prefs:{zoom:state.zoom||100,sidebar:state.sidebar!==false,max_steps:state.maxSteps||100,model,memory:state.memory||'',disabled,jobs}}).catch(()=>{})},250)
}
function saveLiveSessions(){
 if(!live||hydrating)return
 clearTimeout(saveTimer)
 saveTimer=setTimeout(()=>{api({action:'save_sessions',items:state.items,tabs:state.tabs,active:state.id}).catch(()=>{})},250)
}
function persist(){if(live){saveLiveSessions();saveLivePrefs();return}try{localStorage.setItem(key,JSON.stringify(state))}catch{toast(t('noStorage'))}}
function toast(msg){$('toast').textContent=msg;$('toast').hidden=false;clearTimeout(timer);timer=setTimeout(()=>$('toast').hidden=true,2600)}
function toggle(){if(innerWidth<=780){document.body.classList.toggle('mobile')}else{document.body.classList.toggle('closed');state.sidebar=!document.body.classList.contains('closed');saveLivePrefs()}}
function select(i){d.close();document.body.classList.remove('mobile','closedMobile');state.id=i;if(!state.tabs.includes(i))state.tabs.push(i);draw();$('tabs').querySelector('.on').scrollIntoView({block:'nearest',inline:'nearest'})}
function fresh(){state.items.push(empty());select(state.items.length-1);q.focus()}
function closeTab(i){state.tabs=state.tabs.filter(v=>v!==i);if(!state.tabs.length)return fresh();select(i===state.id?state.tabs.at(-1):state.id)}
function recent(filter=''){return state.items.map((v,i)=>v.log.length&&v.name.toLocaleLowerCase(lang).includes(filter.toLocaleLowerCase(lang))?'<button class=item oncontextmenu="sessionMenu(event,'+i+')" onclick="select('+i+')">@MessageSquare <span class=cut>'+esc(v.name)+'</span></button>':'').reverse().join('')||'<small>'+esc(t('noSessions'))+'</small>'}

function sessionMenu(e,i){
 e.preventDefault()
 document.getElementById('session-menu')?.remove()
 const menu=document.createElement('div')
 menu.id='session-menu'
 menu.style.cssText='position:fixed;z-index:99;background:#22212c;border:1px solid #555166;border-radius:8px;padding:5px;box-shadow:0 8px 30px #0009;display:flex;flex-direction:column;min-width:150px'
 const mkBtn=(lbl,fn)=>{const b=document.createElement('button');b.style.justifyContent='flex-start';b.textContent=lbl;b.onclick=fn;return b}
 menu.append(mkBtn('Rename',()=>{menu.remove();select(i);panel('session')}))
 menu.append(mkBtn(t('clearHistory'),async()=>{
  menu.remove()
  if(working){toast(t('waitDelete'));return}
  const it=state.items[i]
  if(live){try{await api({action:'clear',session:it.sid})}catch(err){toast(err.message);return}}
  it.sid=crypto.getRandomValues(new Uint32Array(4)).join('-');it.log=[];it.steps=0;it.name=t('newSession')
  draw();toast('Session cleared')
 }))
 menu.append(mkBtn(t('deleteChat'),async()=>{
  menu.remove()
  if(working){toast(t('waitDelete'));return}
  const removed=state.items[i]
  if(live){try{await api({action:'clear',session:removed.sid})}catch(err){toast(err.message);return}}
  state.items.splice(i,1)
  state.tabs=state.tabs.filter(n=>n!==i).map(n=>n>i?n-1:n)
  if(!state.items.length)state.items.push(empty())
  state.id=state.id===i?(state.tabs[0]??0):(state.id>i?state.id-1:state.id)
  if(!state.tabs.includes(state.id))state.tabs.push(state.id)
  if(d.open)d.close()
  draw();toast(t('chatDeleted'))
 }))
 ;(d.open?d:document.body).append(menu)
 menu.style.left=Math.min(e.clientX,innerWidth-menu.offsetWidth-8)+'px'
 menu.style.top=Math.min(e.clientY,innerHeight-menu.offsetHeight-8)+'px'
}
document.addEventListener('click',e=>{if(!e.target.closest('#session-menu'))document.getElementById('session-menu')?.remove()})
d.addEventListener('close',()=>document.getElementById('session-menu')?.remove())
function draw(){
 document.getElementById('session-menu')?.remove()
 s=state.items[state.id];persist()
 const agentNames=t('agentNames')
 $('history').innerHTML=recent()
 $('tabs').innerHTML=state.tabs.map(i=>'<div class="tab '+(i===state.id?'on':'')+'"><button onclick="select('+i+')">@Terminal <span class=cut>'+esc(state.items[i].name)+'</span></button><button title="'+esc(t('closeTab'))+'" onclick="closeTab('+i+')">@X</button></div>').join('')
 $('model').innerHTML=esc(models[s.model]||models[0])+' <span style="opacity:.52;font-size:.82em;font-weight:400">· '+esc(providerLabel(modelIDs[s.model]))+'</span>';$('folder').textContent=(live?cwd:s.folder);$('mode').textContent=t('fullAccess');$('count').textContent=s.steps+' / '+(state.maxSteps||100)+' '+t('steps')
 $('home').hidden=!!s.log.length;$('chat').hidden=!s.log.length;q.value=s.draft
 $('attach').innerHTML=s.files.map((f,i)=>'<button onclick="s.files.splice('+i+',1);draw()">'+esc(f.slice(0,26))+' @X</button>').join('')+(s.agent?'<button onclick="panel(\'agents\')">'+esc(agentNames[s.agent])+' @ChevronDown</button>':'')
 $('chat').innerHTML=s.log.map((m,i)=>{const prov=m.provider||(live?providerLabel(modelIDs[s.model]):'Demo');const bodyHtml=(working&&i===s.log.length-1)?'<pre style="font-size:11.5px;line-height:1.45;color:#b8b4cc;margin:0;padding:8px 10px">'+esc(m.reply)+'</pre>':renderMd(m.reply);return '<div class="msg me">'+esc(m.user)+'</div><strong class=purple>Vaio</strong> <small>· '+esc(m.agent||agentNames[s.agent])+' · '+esc(prov)+'</small><div class="msg bot">'+bodyHtml+(m.code?'<pre><code>'+esc(m.code)+'</code></pre>':'')+(m.pending?'<div class=row><button class=primary onclick="resolveTask(true)">'+esc(t('approve'))+'</button><button class=border onclick="resolveTask(false)">'+esc(t('reject'))+'</button></div>':'<div class=msg-actions><button title="'+esc(t('copy'))+'" onclick="copyMsg('+i+')">@Copy</button><button title="'+esc(t('editAgain'))+'" onclick="fill(s.log['+i+'].user)">@Pencil</button></div>')+'</div>'}).join('')
 $('stage').scrollTop=$('stage').scrollHeight
}
async function copyMsg(i){try{await navigator.clipboard.writeText(s.log[i].code||s.log[i].reply);toast(t('copied'))}catch{toast(t('clipboardDenied'))}}
function fill(v){d.close();q.value=s.draft=v;persist();q.focus()}
function preset(i){fill(t('presets')[i])}
function resolveTask(ok){
 let m=s.log.at(-1);m.pending=false
 if(!ok)m.reply=t('rejectedReply')
 else if(state.disabled.includes(m.tool))m.reply=t('toolDisabled')
 else{if(m.tool===2){state.files['sum.go']=m.code;m.reply=t('demoFileCreated')}else m.reply=t('demoTestFail');s.steps++}
 draw()
}
function send(){
 const v=q.value.trim();if(!v&&!pendingImages.length&&!pendingDocs.length)return q.focus()
 hideSlashMenu()
 if(v.startsWith('/')){
 const spIdx=v.indexOf(' ')
 const cmd=spIdx>=0?v.slice(0,spIdx):v
 const rest=spIdx>=0?v.slice(spIdx+1).trim():''
 if(cmd==='/clear'){fill('');return panel('clear')}
 if(['/exit','/quit'].includes(cmd)){fill('');return closeTab(state.id)}
 if(['/save','/auto','/model'].includes(cmd)){fill('');return panel(({'/save':'session','/auto':'approval','/model':'model'})[cmd])}
 if(cmd==='/skills'){fill('');if(live)loadSkills();return panel('skills')}
 if(cmd==='/learn'&&live){
  const nm=rest.split(' ')[0]||'',pr=rest.slice(nm.length).trim()
  if(!nm||!pr){toast('Usage: /learn <name> <instructions>');return}
  fill('')
  api({action:'save_skill',skillName:nm,skillDesc:'',skillPrompt:pr}).then(r=>{if(r&&Array.isArray(r.skills))skillsList=r.skills;toast('Learned /'+nm.replace(/^\/+/,''))}).catch(e=>toast(e.message))
  return
 }
 const skMatch=skillsList.find(x=>x.prompt&&('/'+x.name)===cmd.toLowerCase())
 if(!skMatch){fill('');return panel('commands')}
 }
 if(s.log.at(-1)?.pending)return toast(t('answerPending'))
 const agentNames=t('agentNames')
 let attachNote=''
 if(pendingImages.length||pendingDocs.length){
  attachNote='\n📎 '+pendingImages.map(x=>x.name).concat(pendingDocs.map(x=>x.name)).join(', ')
 }
 let m={user:v+attachNote,agent:agentNames[s.agent],reply:t('previewReply')}
 if(live)return executeTask(v)
 if(!s.log.length)s.name=v.slice(0,42)
 s.steps=0
 if(/test|bug|error|hata/i.test(v)){m.tool=3;m.code='go test ./...'}
 else if(/code|func|kod|yaz/i.test(v)){m.tool=2;m.code='package main\n\nfunc Sum(a, b int) int {\n    return a + b\n}'}
 else if(/inspect|project|summary|list|incele|proje/i.test(v)||s.agent===2){if(state.disabled.includes(0))m.reply=t('toolDisabled');else{m.reply=Object.keys(state.files).join('  ·  ');s.steps=1}}
 if(m.tool){m.pending=!state.disabled.includes(m.tool);m.reply=m.pending?tools[m.tool]:t('toolDisabled')}
 s.log.push(m);s.files=[];s.draft=''
 if(m.pending&&state.auto)return resolveTask(true)
 draw()
}
function download(name,data){const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([data],{type:'text/plain;charset=utf-8'}));a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),2000)}
function save(md){download('vaio.'+(md?'md':'json'),md?s.log.map(m=>'## User\n'+m.user+'\n\n## Vaio\n'+m.reply+'\n'+(m.code||'')).join('\n\n'):JSON.stringify(s.log,null,2))}
const item=(title,sub,act)=>'<button class=item onclick="'+esc(act)+'"><span class=grow>'+esc(title)+'<small>'+esc(sub)+'</small></span>@ChevronRight</button>'
function done(){d.close();draw()}
function addJob(){let v=$('job').value.trim();if(!v||!$('hour').value)return toast(t('jobRequired'));state.jobs.push({v,time:$('hour').value});persist();panel('scheduler')}
let localModels=[]
function findLocal(id){return localModels.find(m=>m.model_id&&id&&m.model_id.toLowerCase()===id.toLowerCase())||null}
function mergeLocalModels(list){
 localModels=Array.isArray(list)?list:[]
 // Keep saved local/custom models at the very top of the model list.
 for(let j=localModels.length-1;j>=0;j--){
  const cm=localModels[j];if(!cm.model_id)continue
  const idx=modelIDs.findIndex(x=>x.toLowerCase()===cm.model_id.toLowerCase())
  if(idx>=0){modelIDs.splice(idx,1);models.splice(idx,1)}
  models.unshift(cm.name||cm.model_id);modelIDs.unshift(cm.model_id)
 }
}
async function detectLocalModel(){
 const addr=($('localAddr')?.value||'').trim(),key=($('localKey')?.value||'').trim(),st=$('localStatus')
 if(!addr){if(st)st.textContent='Enter server IP:port or URL';return}
 try{
  const r=await api({action:'detect_local_model',base_url:addr,key})
  if($('localAddr'))$('localAddr').value=r.base_url||addr
  if(r.models&&r.models.length){
   if($('localModelId'))$('localModelId').value=r.models[0]
   if($('localName')&&!$('localName').value.trim())$('localName').value=r.models[0]
   if(st)st.textContent='Detected: '+r.models.join(', ')
  }else if(st)st.textContent='Connected to '+(r.base_url||addr)+' (no models returned).'
 }catch(e){if(st)st.textContent=e.message}
}
async function addLocalModel(){
 const name=($('localName')?.value||'').trim(),base_url=($('localAddr')?.value||'').trim(),model_id=($('localModelId')?.value||'').trim(),api_key=($('localKey')?.value||'').trim(),st=$('localStatus')
 if(!base_url){if(st)st.textContent='Enter server IP:port or URL';return}
 try{
  const r=await api({action:'add_local_model',local:{name,base_url,model_id,api_key}})
  mergeLocalModels(r.models||[])
  const idx=modelIDs.findIndex(x=>x.toLowerCase()===r.model.model_id.toLowerCase())
  if(idx>=0)s.model=idx
  badge();saveLivePrefs();done();toast('Added local model: '+(r.model.name||r.model.model_id))
 }catch(e){if(st)st.textContent=e.message}
}
async function delLocalModel(id){
 try{
  const r=await api({action:'del_local_model',model:id})
  const idx=modelIDs.findIndex(x=>x.toLowerCase()===id.toLowerCase())
  if(idx>=0){modelIDs.splice(idx,1);models.splice(idx,1);if(s.model===idx)s.model=0;else if(s.model>idx)s.model--}
  mergeLocalModels(r.models||[])
  badge();draw();panel('model');toast('Local model removed')
 }catch(e){toast(e.message)}
}
function useCustomModel(){
 const el=$('customModel');if(!el)return
 const id=el.value.trim();if(!id)return
 if(!modelIDs.includes(id)){models.push(id);modelIDs.push(id)}
 s.model=modelIDs.indexOf(id);saveLivePrefs();done()
}
async function changeCwd(){
 const el=$('cwdInput');if(!el)return
 const dir=el.value.trim();if(!dir)return
 try{const res=await api({action:'set_cwd',cwd:dir});cwd=res.cwd;draw();panel(currentPanel);toast('Folder updated')}catch(err){toast(err.message)}
}
function changeMaxSteps(delta){
 state.maxSteps=Math.max(10,Math.min(200,(state.maxSteps||100)+delta))
 saveLivePrefs();draw();panel('settings')
}
function panel(id){
 currentPanel=id
 const titles={search:t('search'),agents:t('agents'),tools:t('tools'),skills:t('skills'),scheduler:t('scheduler'),files:t('files'),settings:t('settings'),updates:t('updates'),session:t('sessionDetails'),clear:t('clearHistory'),workspace:t('workspace'),approval:t('approvalTitle'),commands:t('commands'),model:t('model')}
 $('title').textContent=titles[id]||id
 let x=''
 switch(id){
 case 'search':x='<input autofocus placeholder="'+esc(t('searchPlaceholder'))+'" oninput="document.getElementById(\'results\').innerHTML=recent(this.value)"><div id=results>'+recent()+'</div>';break
 case 'model':{const list=models;x=(live?'<div class=row style="margin-bottom:10px;flex-wrap:wrap">'+(syntheticReady?'<button class=border onclick="loadSyntheticModels(false)">↻ Fetch Synthetic models</button>':'')+'<button class=border onclick="loadFreeModels(false)">↻ '+esc(t('fetchFree'))+'</button></div>':'')+list.map((n,i)=>{const loc=findLocal(modelIDs[i]);const prov=providerLabel(modelIDs[i]);const sub=(s.model===i?'✓ '+t('selected')+' · ':'')+(loc?loc.base_url+' · '+modelIDs[i]:modelIDs[i]);const label=n+' · '+prov;return loc?'<div class=row>'+item(label,sub,'s.model='+i+';badge();done()')+'<button title="Delete" onclick="delLocalModel('+esc(JSON.stringify(modelIDs[i]))+')">@Trash2</button></div>':item(label,sub,'s.model='+i+';badge();done()')}).join('')+'<div class=row style="margin-top:12px"><input id=customModel style="margin:0" placeholder="Custom model ID…"><button class=primary onclick="useCustomModel()">Use</button></div>'+(live?'<div class=providerbox style="margin-top:14px"><strong>Local / Custom LLM Server</strong><small id=localStatus>Start your local server first, enter IP:port, click Detect model, then Add & select.</small><label for=localName>Display name (e.g. Qwen4 Local)</label><input id=localName style="margin:4px 0 8px" placeholder="Qwen4 Local"><label for=localAddr>Server IP:Port or URL</label><input id=localAddr style="margin:4px 0 8px" placeholder="127.0.0.1:1235"><label for=localModelId>Model ID (optional, auto-detected)</label><input id=localModelId style="margin:4px 0 8px" placeholder="qwen4-35b-a3b"><label for=localKey>API key (optional)</label><input id=localKey type=password style="margin:4px 0 8px" placeholder="Leave empty for local servers"><div class=row><button class=border onclick="detectLocalModel()">Detect model</button><button class=primary onclick="addLocalModel()">Add & select</button></div></div>':'');break}
 case 'agents':{const list=t('agentNames'),descs=t('agentDescs');x=list.map((n,i)=>item(n,(s.agent===i?'✓ '+t('selected')+' · ':'')+descs[i],'s.agent='+i+';done()')).join('');break}
 case 'tools':x=tools.map((n,i)=>item(n,(state.disabled.includes(i)?t('off'):t('on'))+' · '+t('toolDescs')[i],'state.disabled=state.disabled.includes('+i+')?state.disabled.filter(n=>n!=='+i+'):state.disabled.concat('+i+');persist();panel("tools")')).join('');break
 case 'scheduler':x='<small>'+esc(t('schedulerNote'))+'</small><input id=job placeholder="'+esc(t('jobPlaceholder'))+'"><input type=time id=hour value="09:00"><button class=primary onclick="addJob()">'+esc(t('addPlan'))+'</button>'+state.jobs.map((j,i)=>'<div class=row>'+item(j.v,t('daily')+' · '+j.time+' · '+t('openDraft'),'fill(state.jobs['+i+'].v)')+'<button title="'+esc(t('delete'))+'" onclick="state.jobs.splice('+i+',1);persist();panel(\'scheduler\')">@Trash2</button></div>').join('');break
 case 'files':if(live){x='<small>'+esc(t('workspaceHint'))+'</small><div class=row><input id=cwdInput style="margin:0" value="'+esc(cwd)+'"><button class=primary onclick="changeCwd()">Change</button></div>'+item(t('listFolder'),cwd,'fill('+JSON.stringify(t('listFolderPrompt'))+')');break}x='<small>'+esc(t('demoWorkspace'))+'</small>'+Object.keys(state.files).map(n=>item(n,t('previewDownload'),'panel("'+n+'")')).join('')+item(t('attachFile'),t('attachNameOnly'),'d.close();$("upload").click()');break
 case 'settings':x=providerBox()+'<div class=row style="margin:10px 0"><span class=grow>UI Scale: <b>'+(state.zoom||100)+'%</b></span><button class=border onclick="adjustZoom(-10)">A−</button><button class=border onclick="adjustZoom(0,true)">100%</button><button class=border onclick="adjustZoom(10)">A+</button></div><div class=row style="margin:10px 0"><span class=grow>Max steps: <b>'+(state.maxSteps||100)+'</b></span><button class=border onclick="changeMaxSteps(-5)">−5</button><button class=border onclick="changeMaxSteps(5)">+5</button></div><label for=langPanel>'+esc(t('language'))+'</label><select id=langPanel onchange="setLang(this.value)">'+langOptions()+'</select>'+item(t('skills'),'Manage custom /skills','panel("skills")')+item(t('checkUpdates'),'GitHub Releases','panel("updates")')+item(t('model'),models[s.model]||models[0],'panel("model")')+item(t('permissions'),t('fullAccess'),'panel("approval")')+item(t('commands'),t('sessionDetails'),'panel("commands")')+'<p>'+esc(t('memory'))+'</p><input id=note placeholder="'+esc(t('memoryPlaceholder'))+'" value="'+esc(state.memory)+'"><div class=row><button class=primary onclick="state.memory=$(\'note\').value;saveLivePrefs();done()">'+esc(t('save'))+'</button><span class=grow></span><small>Vaio Agent • by Tayfun Tuna</small></div>';break
 case 'updates':x='<div id=updBox><p>'+esc(live?t('checkingUpdates'):t('updateDemo'))+'</p><div class=row><a class=border style="text-decoration:none;padding:7px 12px;border-radius:8px;color:inherit" target=_blank rel=noopener href="https://github.com/tayfuntuna87/vaioagent/releases">'+esc(t('openDownloadPage'))+'</a></div></div>';if(live)setTimeout(runUpdateCheck,10);break
 case 'session':x='<input id=rename value="'+esc(s.name)+'"><button class=primary onclick="s.name=$(\'rename\').value.trim()||s.name;done()">'+esc(t('renameSave'))+'</button>'+item(t('exportMd'),s.log.length+' '+t('msgPairs'),'save(true)')+item(t('exportJson'),t('sessionHistory'),'save(false)')+item(t('clearHistory'),t('thisSessionOnly'),'panel("clear")');break
 case 'clear':x=item(t('clearThisSession'),t('historyWillClear'),'s.sid=crypto.getRandomValues(new Uint32Array(4)).join("-");s.log=[];s.steps=0;s.name=t("newSession");done()');break
 case 'workspace':if(live){x='<div class=row><input id=cwdInput style="margin:0" value="'+esc(cwd)+'"><button class=primary onclick="changeCwd()">Change</button></div><small>'+esc(t('workspaceHint'))+'</small>';break}x='<small>'+esc(t('demoProjectName'))+'</small><input id=project maxlength=24 value="'+esc(s.folder)+'"><button class=primary onclick="s.folder=$(\'project\').value.trim()||(live?cwd:s.folder);done()">'+esc(t('save'))+'</button>';break
 case 'approval':x='<p>'+esc(t('approvalEnabled'))+'</p><small>'+esc(t('approvalDesc'))+'</small>';break
 case 'commands':x='<small>'+esc(t('commandsHint'))+'</small>'+skillsList.map(sk=>item('/'+sk.name+(sk.builtin?'':' · learned'),sk.description,'fill("/'+sk.name+' ");d.close();q.focus()')).join('');break
 case 'skills':x='<small>Type / in the chat box to pick any skill, or teach Vaio naturally ("bu işlemi /örnek olarak öğren").</small>'+skillsList.map(sk=>sk.builtin?item('/'+sk.name,sk.description,'fill("/'+sk.name+' ");d.close();q.focus()'):'<div class=row>'+item('/'+sk.name+' · learned',sk.description,'fill("/'+sk.name+' ");d.close();q.focus()')+'<button class=border title="Rename" onclick="renameSkill('+esc(JSON.stringify(sk.name))+')">Rename</button><button title="Delete" onclick="delSkill('+esc(JSON.stringify(sk.name))+')">@Trash2</button></div>').join('')+'<div class=providerbox style="margin-top:12px"><strong>Add / Learn Skill</strong><input id=skName placeholder="name (e.g. deploy)"><input id=skDesc placeholder="Short description"><input id=skPrompt placeholder="Instructions when /name is invoked"><button class=primary onclick="addSkillFromPanel()">Save Skill</button></div>';break
 default:x=state.disabled.includes(1)?t('toolDisabled'):'<pre>'+esc(state.files[id])+'</pre>'+item(t('previewDownload'),id,'download($("title").textContent,state.files[$("title").textContent])')
 }
 $('content').innerHTML=x;document.body.classList.remove('mobile');if(!d.open)d.showModal()
}
let skillsList=[
 {name:'goal',description:'Thorough mode — do not stop until the goal is fully achieved',prompt:'GOAL MODE',builtin:true},
 {name:'learn',description:'Teach Vaio a new /skill (usage: /learn name instructions)',builtin:true},
 {name:'skills',description:'List all built-in and learned skills',builtin:true},
 {name:'model',description:'Switch model',builtin:true},
 {name:'clear',description:'Clear current session',builtin:true},
 {name:'save',description:'Export session to Markdown/JSON',builtin:true},
 {name:'auto',description:'Full access mode info',builtin:true},
 {name:'exit',description:'Close tab',builtin:true}
]
let pendingImages=[],pendingDocs=[]
async function loadSkills(){
 if(!live)return
 try{const r=await api({action:'skills'});if(r&&Array.isArray(r.skills))skillsList=r.skills}catch{}
}
async function addSkillFromPanel(){
 const n=($('skName')?.value||'').trim(),ds=($('skDesc')?.value||'').trim(),pr=($('skPrompt')?.value||'').trim()
 if(!n||!pr){toast('Name and instructions required');return}
 try{const r=await api({action:'save_skill',skillName:n,skillDesc:ds,skillPrompt:pr});if(r&&Array.isArray(r.skills))skillsList=r.skills;panel('skills');toast('Saved /'+n.replace(/^\/+/,''))}catch(e){toast(e.message)}
}
async function delSkill(name){
 try{const r=await api({action:'del_skill',skillName:name});if(r&&Array.isArray(r.skills))skillsList=r.skills;panel('skills');toast('Removed /'+name)}catch(e){toast(e.message)}
}
async function renameSkill(oldName){
 const next=prompt('New name for /'+oldName+':',oldName)
 if(!next||!next.trim()||next.trim()===oldName)return
 try{const r=await api({action:'rename_skill',skillName:oldName,skillNewName:next.trim()});if(r&&Array.isArray(r.skills))skillsList=r.skills;panel('skills');toast('Renamed to /'+r.skill.name)}catch(e){toast(e.message)}
}
function hideSlashMenu(){const m=document.getElementById('slashMenu');if(m)m.remove()}
function updateSlashMenu(){
 const v=q.value
 if(!v.startsWith('/')||v.includes('\n')){hideSlashMenu();return}
 const spIdx=v.indexOf(' ')
 if(spIdx>=0){hideSlashMenu();return}
 const pref=v.slice(1).toLowerCase()
 const hits=skillsList.filter(sk=>!pref||sk.name.toLowerCase().includes(pref)||(sk.description||'').toLowerCase().includes(pref))
 if(!hits.length){hideSlashMenu();return}
 let m=document.getElementById('slashMenu')
 if(!m){
  m=document.createElement('div');m.id='slashMenu'
  m.style.cssText='position:fixed;z-index:50;max-height:220px;overflow:auto;background:#1e1a2e;border:1px solid #4d416d;border-radius:10px;padding:4px;box-shadow:0 8px 24px rgba(0,0,0,.45);min-width:260px'
  document.body.appendChild(m)
 }
 const r=q.getBoundingClientRect()
 m.style.left=Math.max(8,r.left)+'px'
 m.style.bottom=Math.max(8,window.innerHeight-r.top+8)+'px'
 m.style.maxWidth=Math.min(460,window.innerWidth-16)+'px'
 m.innerHTML=hits.map(sk=>'<button style="display:flex;width:100%;text-align:left;gap:8px;padding:6px 10px;border:0;border-radius:7px;background:transparent;color:#eeecf8;cursor:pointer;font-size:13px" onmouseover="this.style.background=\'#2e2745\'" onmouseout="this.style.background=\'transparent\'" onclick="pickSlash(\''+esc(sk.name)+'\')"><b style="color:#b78bfa">/'+esc(sk.name)+'</b><span style="color:#a09bb8;font-size:12px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">'+esc(sk.description||'')+'</span></button>').join('')
}
function pickSlash(name){q.value='/'+name+' ';s.draft=q.value;hideSlashMenu();q.focus()}
q.oninput=()=>{s.draft=q.value;persist();updateSlashMenu()}
q.onkeydown=e=>{if(e.key==='Escape'){hideSlashMenu();return}if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing){e.preventDefault();send()}}
$('upload').onchange=async e=>{
 const files=Array.from(e.target.files||[])
 e.target.value=''
 if(!live){s.files.push(...files.map(f=>f.name));draw();toast(t('fileAddedDemo'));return}
 for(const f of files){
  if(f.type&&f.type.startsWith('image/')){
   if(f.size>6*1024*1024){toast('Image too large (max 6 MB): '+f.name);continue}
   await new Promise(res=>{const fr=new FileReader();fr.onload=()=>{pendingImages.push({name:f.name,url:fr.result});s.files.push(f.name);res()};fr.onerror=res;fr.readAsDataURL(f)})
  }else{
   if(f.size>512*1024){toast('File too large (max 512 KB): '+f.name);continue}
   await new Promise(res=>{const fr=new FileReader();fr.onload=()=>{pendingDocs.push({name:f.name,text:String(fr.result||'')});s.files.push(f.name);res()};fr.onerror=res;fr.readAsText(f)})
  }
 }
 draw()
 toast('Attached: '+files.map(f=>f.name).join(', '))
}
document.onkeydown=e=>{if(e.key==='F11'){e.preventDefault();toggleFocusMode();return}if(!d.open&&(e.key==='PageUp'||e.key==='PageDown')){e.preventDefault();const st=$('stage');if(st)st.scrollBy({top:(e.key==='PageUp'?-1:1)*Math.max(160,Math.round(st.clientHeight*0.85)),behavior:'smooth'});return}if(!d.open&&e.ctrlKey&&(e.key==='Home'||e.key==='End')){e.preventDefault();const st=$('stage');if(st)st.scrollTop=e.key==='Home'?0:st.scrollHeight;return}if(e.ctrlKey&&['k','n'].includes(e.key)){e.preventDefault();e.key==='k'?panel('search'):fresh()}if(e.ctrlKey&&['+','='].includes(e.key)){e.preventDefault();adjustZoom(10)}if(e.ctrlKey&&e.key==='-'){e.preventDefault();adjustZoom(-10)}if(e.ctrlKey&&e.key==='0'){e.preventDefault();adjustZoom(0,true)}if(e.key==='Escape'){document.body.classList.remove('mobile','focus');document.getElementById('session-menu')?.remove()}}
d.onclick=e=>{if(e.target===d&&e.clientX<d.getBoundingClientRect().left||e.target===d&&e.clientX>d.getBoundingClientRect().right)d.close()}

function providerBox(){
 return '<div class=providerbox><strong>OpenCode Go</strong><small id=keyInfo>'+(live?(ready?t('keyDefined'):t('keyMissing')):t('keyDemo'))+'</small><label for=apiKey>'+esc(t('apiKey'))+'</label><input id=apiKey type=password autocomplete=off spellcheck=false maxlength=4096 placeholder="••••••••••••••••" '+(!live?'disabled':'')+'><div class=row><button class=primary id=store '+(!live?'disabled':'')+' onclick="changeKey(false)">'+esc(t('saveKey'))+'</button>'+(live&&ready?'<button onclick="changeKey(true)">'+esc(t('remove'))+'</button>':'')+'</div><small>'+(live?t('keyStorageNote'):t('demoNoKey'))+'</small></div>'
 +'<div class=providerbox><strong>Synthetic Go</strong><small id=synKeyInfo>'+(live?(syntheticReady?t('keyDefined'):t('keyMissing')):t('keyDemo'))+'</small><label for=synApiKey>Synthetic API Key</label><input id=synApiKey type=password autocomplete=off spellcheck=false maxlength=4096 placeholder="syn_…" '+(!live?'disabled':'')+'><div class=row><button class=primary '+(!live?'disabled':'')+' onclick="changeSyntheticKey(false)">'+esc(t('saveKey'))+'</button>'+(live&&syntheticReady?'<button onclick="changeSyntheticKey(true)">'+esc(t('remove'))+'</button><button class=border onclick="loadSyntheticModels(false)">↻ Fetch Synthetic models</button>':'')+'</div></div>'
}
async function changeSyntheticKey(remove){
 let field=$('synApiKey'),value=field.value.trim()
 if(!remove&&!value){$('synKeyInfo').textContent=t('enterKeyFirst');return}
 field.value=''
 try{
  syntheticReady=(await api({action:'synthetic_key',key:remove?'':value})).synthetic_ready
  badge()
  toast(remove?'Synthetic key removed':'Synthetic key saved')
  if(syntheticReady)await loadSyntheticModels(false)
  if(currentPanel==='settings')panel('settings')
 }catch(e){toast(e.message)}
}
async function loadSyntheticModels(silent){
 try{
  const r=await api({action:'synthetic_models'})
  if(r&&Array.isArray(r.models)){mergeModelList(r.models);if(!silent)toast('Synthetic: '+r.models.length+' models');if(currentPanel==='model')panel('model')}
 }catch(e){if(!silent)toast(e.message)}
}
async function loadFreeModels(silent){
 try{
  const r=await api({action:'free_models'})
  if(r&&Array.isArray(r.models)){mergeModelList(r.models);if(!silent)toast('Free: '+r.models.length+' models');if(currentPanel==='model')panel('model')}
 }catch(e){if(!silent)toast(e.message)}
}
async function api(data){
 let r=await fetch('/agent',{method:'POST',headers:{Authorization:'Bearer '+auth,'Content-Type':'application/json'},body:JSON.stringify(data)})
 if(!r.ok)throw Error(await r.text())
 return r.json()
}
function providerLabel(id){return findLocal(id)?'Local LLM':(isSynthetic(id)?'Synthetic':(isFreeModel(id)?'OpenCode Free':'OpenCode Go'))}
function badge(){
 const curId=(s&&modelIDs[s.model])||''
 const isL=!!findLocal(curId),isS=!isL&&isSynthetic(curId),isF=!isL&&!isS&&isFreeModel(curId)
 const ok=isL?true:(isS?syntheticReady:(isF?true:ready))
 const lbl=providerLabel(curId)
 const sp=document.querySelector('.provider span');if(sp)sp.textContent=lbl
 document.querySelector('.provider small').textContent=ok?t('ready'):t('keyRequired')
 document.querySelector('.dot').style.background=ok?'#76efad':'#edbd72'
}
async function runUpdateCheck(){
 const box=$('updBox');if(!box)return
 try{
  const u=await api({action:'check_update'})
  const relUrl=u.release_url||'https://github.com/tayfuntuna87/vaioagent/releases'
  let html='<p>'+esc(t('currentVersion'))+': <b>v'+esc(u.current_version)+'</b><br>'+esc(t('latestVersion'))+': <b>v'+esc(u.latest_version)+'</b></p>'
  html+='<p style="color:'+(u.update_available?'#76efad':'#a9a7ba')+'"><b>'+esc(u.update_available?t('updateAvailable'):t('upToDate'))+'</b></p>'
  if(u.release_notes)html+='<pre style="max-height:170px;overflow:auto">'+esc(u.release_notes)+'</pre>'
  html+='<div class=row style="margin-top:12px">'
  if(u.update_available)html+='<button class=primary id=btnDlUpd onclick="runUpdateDownload()">'+esc(t('downloadInstall'))+'</button>'
  html+='<a class=border style="text-decoration:none;padding:7px 12px;border-radius:8px;color:inherit" target=_blank rel=noopener href="'+esc(relUrl)+'">'+esc(t('openDownloadPage'))+'</a></div><small id=updMsg></small>'
  box.innerHTML=html
 }catch(e){
  box.innerHTML='<p style="color:#ff8090">'+esc(e.message)+'</p><div class=row><a class=border style="text-decoration:none;padding:7px 12px;border-radius:8px;color:inherit" target=_blank rel=noopener href="https://github.com/tayfuntuna87/vaioagent/releases">'+esc(t('openDownloadPage'))+'</a></div>'
 }
}
async function runUpdateDownload(){
 const btn=$('btnDlUpd'),msg=$('updMsg')
 if(btn)btn.disabled=true
 if(msg)msg.textContent=t('downloadingUpdate')
 try{
  const r=await api({action:'download_update'})
  if(msg)msg.textContent=r.message||''
  toast(r.message||'OK')
 }catch(e){
  if(msg)msg.textContent=e.message
  toast(e.message)
 }finally{if(btn)btn.disabled=false}
}
async function changeKey(remove){
 let field=$('apiKey'),value=field.value.trim()
 if(!remove&&!value){$('keyInfo').textContent=t('enterKeyFirst');return}
 if(remove&&!confirm(t('confirmRemoveKey')))return
 field.value=''
 try{ready=(await api({action:'key',key:remove?'':value})).ready;badge();d.close();toast(remove?t('keyRemoved'):t('keySaved'));q.focus()}catch(e){toast(e.message)}
}
async function executeTask(v){
 const curId=modelIDs[s.model]||''
 const provOk=findLocal(curId)?true:(isSynthetic(curId)?syntheticReady:(isFreeModel(curId)?true:ready))
 if(!provOk)return panel('settings')
 if(working)return toast(t('busy'))
 working=true
 const target=s
 const imgs=pendingImages.map(x=>x.url),docs=pendingDocs.slice(),imgNames=pendingImages.map(x=>x.name)
 pendingImages=[];pendingDocs=[];s.files=[]
 let fullText=v
 if(docs.length){
  fullText=(fullText?fullText+'\n\n':'')+docs.map(dc=>'[Attached document: '+dc.name+']\n```\n'+dc.text.slice(0,24000)+'\n```').join('\n\n')
 }
 if(!fullText&&imgs.length)fullText='Inspect the attached image(s).'
 const displayUser=(v||'(attachment)')+(imgNames.length||docs.length?'\n📎 '+imgNames.concat(docs.map(dc=>dc.name)).join(', '):'')
 if(!s.log.length)s.name=(v||'Attachment').slice(0,42)
 const m={user:displayUser,agent:t('agentNames')[s.agent],provider:providerLabel(curId),reply:t('working')}
 s.log.push(m);s.draft='';s.steps=0;draw()
 clearInterval(progTimer)
 progTimer=setInterval(async()=>{
  try{const pr=await api({action:'progress'});if(pr&&pr.text&&working){m.reply=pr.text;draw()}}catch{}
 },650)
 try{
 const data=await api({action:'chat',session:target.sid,model:modelIDs[target.model],maxSteps:state.maxSteps||100,text:fullText,images:imgs,profile:t('agentNames')[target.agent]+' Reply in '+langMeta().ai+' unless the user writes in another language. '+state.memory,disabled:state.disabled.map(i=>typeof i==='number'?tools[i]:i)})
 m.reply=(data.calls.length?data.calls.join(' → ')+'\n\n':'')+data.reply
 target.steps=data.calls.length
 if(data.calls.includes('save_skill'))loadSkills()
 }catch(e){m.reply=t('error')+' · '+e.message}
 finally{clearInterval(progTimer);working=false;draw()}
}
async function init(){
 applyLang()
 const fx=document.createElement('button');fx.className='focus-exit';fx.textContent='F11 / Esc · Exit Focus';fx.onclick=toggleFocusMode;document.body.append(fx)
 const ft=document.querySelector('footer'),cnt=$('count')
 if(ft&&cnt){const zb=document.createElement('span');zb.className='zoombar';zb.innerHTML='<button onclick="adjustZoom(-10)" title="Zoom out">A−</button><button id=zoomPct onclick="adjustZoom(0,true)" title="Reset zoom">100%</button><button onclick="adjustZoom(10)" title="Zoom in">A+</button>';ft.insertBefore(zb,cnt)}
 if(live){
 document.title='Vaio Agent'
 $('btnAttach').hidden=false
 try{const info=await api({action:'status'});cwd=info.cwd;ready=info.ready;syntheticReady=!!info.synthetic_ready;badge()
 if(syntheticReady)loadSyntheticModels(true)
 loadFreeModels(true)
 loadSkills()
 if(info.max_steps)state.maxSteps=info.max_steps
 if(!modelIDs.includes(info.model)){models.push(info.model);modelIDs.push(info.model)}
 hydrating=true
 try{
  const p=await api({action:'prefs'})
  if(p){
   if(p.zoom)applyZoom(p.zoom)
   if(p.max_steps)state.maxSteps=p.max_steps
   if(typeof p.sidebar==='boolean'){state.sidebar=p.sidebar;if(!p.sidebar)document.body.classList.add('closed')}
   if(p.memory)state.memory=p.memory
   if(Array.isArray(p.disabled))state.disabled=p.disabled.map(n=>typeof n==='string'?tools.indexOf(n):n).filter(i=>i>=0)
   if(Array.isArray(p.jobs))state.jobs=p.jobs.map(j=>({v:j.text||j.v||'',time:j.time||'09:00'}))
   if(p.model&&!modelIDs.includes(p.model)){models.push(p.model);modelIDs.push(p.model)}
   if(Array.isArray(p.custom_models))mergeLocalModels(p.custom_models)
  }
 }catch{}
 try{
  const saved=await api({action:'sessions'})
  if(saved&&Array.isArray(saved.items)&&saved.items.length){
   state.items=saved.items
   state.tabs=Array.isArray(saved.tabs)&&saved.tabs.length?saved.tabs:[0]
   state.id=(typeof saved.active==='number'&&saved.active>=0&&saved.active<state.items.length)?saved.active:state.tabs[0]
   if(!state.tabs.includes(state.id))state.tabs.push(state.id)
  }else state.items[0].model=modelIDs.indexOf(info.model)
 }catch{state.items[0].model=modelIDs.indexOf(info.model)}
 hydrating=false
 draw();badge();if(!ready&&!syntheticReady)panel('settings')
 }catch(e){toast(t('connFailed'))}
 }else draw()
}
document.addEventListener('keydown',e=>{if(e.key==='Enter'&&live&&e.target.id==='apiKey'){e.preventDefault();changeKey(false)}})
init()
