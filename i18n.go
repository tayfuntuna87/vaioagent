package main

// Languages supported by the native GUI. Index order matches i18nRows columns.
var guiLangs = []struct{ Code, Name, AI string }{
	{"en", "English", "English"},
	{"zh", "中文", "Simplified Chinese"},
	{"hi", "हिन्दी", "Hindi"},
	{"es", "Español", "Spanish"},
	{"fr", "Français", "French"},
	{"ar", "العربية", "Arabic"},
	{"bn", "বাংলা", "Bengali"},
	{"pt", "Português", "Portuguese"},
	{"ru", "Русский", "Russian"},
	{"tr", "Türkçe", "Turkish"},
}

var (
	curLang   = "en"
	i18nTable map[string]map[string]string
)

func langIndex(code string) int {
	for i, l := range guiLangs {
		if l.Code == code {
			return i
		}
	}
	return -1
}

func validLang(code string) bool { return langIndex(code) >= 0 }

func setLang(code string) {
	if validLang(code) {
		curLang = code
	}
}

func langAIName() string {
	if i := langIndex(curLang); i >= 0 {
		return guiLangs[i].AI
	}
	return "English"
}

// T translates an English UI string into the current language (falls back to English).
func T(s string) string {
	if curLang == "en" {
		return s
	}
	if i18nTable == nil {
		buildI18n()
	}
	if v, ok := i18nTable[curLang][s]; ok && v != "" {
		return v
	}
	return s
}

// displayName localizes the default (untitled) session name only.
func displayName(n string) string {
	if n == "New session" {
		return T(n)
	}
	return n
}

func buildI18n() {
	i18nTable = map[string]map[string]string{}
	for i, l := range guiLangs {
		i18nTable[l.Code] = map[string]string{}
		for _, r := range i18nRows {
			if r[i] != "" {
				i18nTable[l.Code][r[0]] = r[i]
			}
		}
	}
}

// Columns: en, zh, hi, es, fr, ar, bn, pt, ru, tr
var i18nRows = [][10]string{
	{"+  New session", "+  新建会话", "+  नया सत्र", "+  Nueva sesión", "+  Nouvelle session", "+  جلسة جديدة", "+  নতুন সেশন", "+  Nova sessão", "+  Новая сессия", "+  Yeni oturum"},
	{"New session", "新建会话", "नया सत्र", "Nueva sesión", "Nouvelle session", "جلسة جديدة", "নতুন সেশন", "Nova sessão", "Новая сессия", "Yeni oturum"},
	{"Search  (Ctrl+K)", "搜索  (Ctrl+K)", "खोजें  (Ctrl+K)", "Buscar  (Ctrl+K)", "Rechercher  (Ctrl+K)", "بحث  (Ctrl+K)", "অনুসন্ধান  (Ctrl+K)", "Pesquisar  (Ctrl+K)", "Поиск  (Ctrl+K)", "Ara  (Ctrl+K)"},
	{"Agents", "智能体", "एजेंट", "Agentes", "Agents", "الوكلاء", "এজেন্ট", "Agentes", "Агенты", "Ajanlar"},
	{"Tools", "工具", "टूल्स", "Herramientas", "Outils", "الأدوات", "টুলস", "Ferramentas", "Инструменты", "Araçlar"},
	{"Scheduler", "计划任务", "शेड्यूलर", "Programador", "Planificateur", "المجدول", "শিডিউলার", "Agendador", "Планировщик", "Zamanlayıcı"},
	{"Files", "文件", "फ़ाइलें", "Archivos", "Fichiers", "الملفات", "ফাইল", "Arquivos", "Файлы", "Dosyalar"},
	{"Recent sessions", "最近会话", "हालिया सत्र", "Sesiones recientes", "Sessions récentes", "الجلسات الأخيرة", "সাম্প্রতিক সেশন", "Sessões recentes", "Недавние сессии", "Son oturumlar"},
	{"No sessions yet", "暂无会话", "अभी कोई सत्र नहीं", "Aún no hay sesiones", "Aucune session", "لا توجد جلسات بعد", "এখনও কোনো সেশন নেই", "Nenhuma sessão ainda", "Сессий пока нет", "Henüz oturum yok"},
	{"⚙  Settings  (Ctrl+,)", "⚙  设置  (Ctrl+,)", "⚙  सेटिंग्स  (Ctrl+,)", "⚙  Ajustes  (Ctrl+,)", "⚙  Paramètres  (Ctrl+,)", "⚙  الإعدادات  (Ctrl+,)", "⚙  সেটিংস  (Ctrl+,)", "⚙  Configurações  (Ctrl+,)", "⚙  Настройки  (Ctrl+,)", "⚙  Ayarlar  (Ctrl+,)"},
	{"Session", "会话", "सत्र", "Sesión", "Session", "الجلسة", "সেশন", "Sessão", "Сессия", "Oturum"},
	{"Key required", "需要密钥", "कुंजी आवश्यक", "Falta clave", "Clé requise", "المفتاح مطلوب", "কী প্রয়োজন", "Chave necessária", "Нужен ключ", "Anahtar gerekli"},
	{"Ready", "就绪", "तैयार", "Listo", "Prêt", "جاهز", "প্রস্তুত", "Pronto", "Готово", "Hazır"},
	{"What should we do today?", "今天做什么？", "आज क्या करें?", "¿Qué hacemos hoy?", "Que faisons-nous aujourd’hui ?", "ماذا سنفعل اليوم؟", "আজ কী করব?", "O que vamos fazer hoje?", "Чем займёмся сегодня?", "Bugün ne yapalım?"},
	{"Full access", "完全权限", "पूर्ण पहुँच", "Acceso total", "Accès complet", "وصول كامل", "সম্পূর্ণ অ্যাক্সেস", "Acesso total", "Полный доступ", "Tam yetki"},
	{"Send", "发送", "भेजें", "Enviar", "Envoyer", "إرسال", "পাঠান", "Enviar", "Отправить", "Gönder"},
	{"Model", "模型", "मॉडल", "Modelo", "Modèle", "النموذج", "মডেল", "Modelo", "Модель", "Model"},
	{"F11 / Esc · Exit Focus", "F11 / Esc · 退出专注模式", "F11 / Esc · फ़ोकस से बाहर", "F11 / Esc · Salir del modo foco", "F11 / Échap · Quitter le mode focus", "F11 / Esc · إنهاء وضع التركيز", "F11 / Esc · ফোকাস থেকে বের হন", "F11 / Esc · Sair do modo foco", "F11 / Esc · Выйти из режима фокуса", "F11 / Esc · Odak modundan çık"},
	{"Copy reply", "复制回复", "उत्तर कॉपी करें", "Copiar respuesta", "Copier la réponse", "نسخ الرد", "উত্তর কপি করুন", "Copiar resposta", "Копировать ответ", "Yanıtı kopyala"},
	{"Reply copied", "回复已复制", "उत्तर कॉपी हुआ", "Respuesta copiada", "Réponse copiée", "تم نسخ الرد", "উত্তর কপি হয়েছে", "Resposta copiada", "Ответ скопирован", "Yanıt kopyalandı"},
	{"Copy", "复制", "कॉपी", "Copiar", "Copier", "نسخ", "কপি", "Copiar", "Копировать", "Kopyala"},
	{"Edit", "编辑", "संपादित करें", "Editar", "Modifier", "تعديل", "সম্পাদনা", "Editar", "Изменить", "Düzenle"},
	{"Copied", "已复制", "कॉपी हुआ", "Copiado", "Copié", "تم النسخ", "কপি হয়েছে", "Copiado", "Скопировано", "Kopyalandı"},
	{"UI scale: %d%%", "界面缩放：%d%%", "UI स्केल: %d%%", "Escala de la interfaz: %d%%", "Échelle de l’interface : %d%%", "حجم الواجهة: %d%%", "UI স্কেল: %d%%", "Escala da interface: %d%%", "Масштаб интерфейса: %d%%", "Arayüz ölçeği: %d%%"},
	{"Focus Mode • Press F11 or Esc to exit", "专注模式 • 按 F11 或 Esc 退出", "फ़ोकस मोड • बाहर निकलने के लिए F11 या Esc दबाएँ", "Modo foco • Pulsa F11 o Esc para salir", "Mode focus • Appuyez sur F11 ou Échap pour quitter", "وضع التركيز • اضغط F11 أو Esc للخروج", "ফোকাস মোড • বের হতে F11 বা Esc চাপুন", "Modo foco • Pressione F11 ou Esc para sair", "Режим фокуса • F11 или Esc для выхода", "Odak Modu • Çıkmak için F11 veya Esc"},
	{"Focus Mode off", "专注模式已关闭", "फ़ोकस मोड बंद", "Modo foco desactivado", "Mode focus désactivé", "تم إيقاف وضع التركيز", "ফোকাস মোড বন্ধ", "Modo foco desativado", "Режим фокуса выключен", "Odak modu kapalı"},
	{"%d / %d steps", "%d / %d 步", "%d / %d चरण", "%d / %d pasos", "%d / %d étapes", "%d / %d خطوات", "%d / %d ধাপ", "%d / %d passos", "%d / %d шагов", "%d / %d adım"},
	{"Tools: ", "工具：", "टूल्स: ", "Herramientas: ", "Outils : ", "الأدوات: ", "টুলস: ", "Ferramentas: ", "Инструменты: ", "Araçlar: "},
	{"Enter your OpenCode Go API key to get started.", "请输入 OpenCode Go API 密钥以开始使用。", "शुरू करने के लिए अपनी OpenCode Go API कुंजी दर्ज करें।", "Introduce tu clave API de OpenCode Go para empezar.", "Saisissez votre clé API OpenCode Go pour commencer.", "أدخل مفتاح OpenCode Go API للبدء.", "শুরু করতে আপনার OpenCode Go API কী দিন।", "Digite sua chave API do OpenCode Go para começar.", "Введите API-ключ OpenCode Go, чтобы начать.", "Başlamak için OpenCode Go API anahtarını gir."},
	{"Wait for the current task to finish", "请等待当前任务完成", "वर्तमान कार्य पूरा होने तक प्रतीक्षा करें", "Espera a que termine la tarea actual", "Attendez la fin de la tâche en cours", "انتظر انتهاء المهمة الحالية", "চলমান কাজ শেষ হওয়া পর্যন্ত অপেক্ষা করুন", "Aguarde a tarefa atual terminar", "Дождитесь завершения текущей задачи", "Geçerli işlemin bitmesini bekle"},
	{"Session deleted", "会话已删除", "सत्र हटाया गया", "Sesión eliminada", "Session supprimée", "تم حذف الجلسة", "সেশন মুছে ফেলা হয়েছে", "Sessão excluída", "Сессия удалена", "Oturum silindi"},
	{"Session cleared", "会话已清空", "सत्र साफ़ किया गया", "Sesión limpiada", "Session effacée", "تم مسح الجلسة", "সেশন পরিষ্কার করা হয়েছে", "Sessão limpa", "Сессия очищена", "Oturum temizlendi"},
	{"Copied last reply", "已复制最后一条回复", "अंतिम उत्तर कॉपी हुआ", "Última respuesta copiada", "Dernière réponse copiée", "تم نسخ آخر رد", "শেষ উত্তর কপি হয়েছে", "Última resposta copiada", "Последний ответ скопирован", "Son yanıt kopyalandı"},
	{"Export failed: ", "导出失败：", "निर्यात विफल: ", "Error al exportar: ", "Échec de l’export : ", "فشل التصدير: ", "এক্সপোর্ট ব্যর্থ: ", "Falha ao exportar: ", "Ошибка экспорта: ", "Dışa aktarılamadı: "},
	{"Write failed: ", "写入失败：", "लिखना विफल: ", "Error al escribir: ", "Échec d’écriture : ", "فشلت الكتابة: ", "লেখা ব্যর্থ: ", "Falha ao gravar: ", "Ошибка записи: ", "Yazılamadı: "},
	{"Saved: ", "已保存：", "सहेजा गया: ", "Guardado: ", "Enregistré : ", "تم الحفظ: ", "সংরক্ষিত: ", "Salvo: ", "Сохранено: ", "Kaydedildi: "},
	{"Model: ", "模型：", "मॉडल: ", "Modelo: ", "Modèle : ", "النموذج: ", "মডেল: ", "Modelo: ", "Модель: ", "Model: "},
	{"A task is already running", "已有任务正在运行", "एक कार्य पहले से चल रहा है", "Ya hay una tarea en curso", "Une tâche est déjà en cours", "هناك مهمة قيد التنفيذ", "একটি কাজ ইতিমধ্যে চলছে", "Já há uma tarefa em andamento", "Задача уже выполняется", "Bir işlem zaten çalışıyor"},
	{"Working…", "处理中…", "चल रहा है…", "Trabajando…", "En cours…", "جارٍ العمل…", "চলছে…", "Trabalhando…", "Выполняется…", "Çalışıyor…"},
	{"Working…  [%d/%d] %s", "处理中…  [%d/%d] %s", "चल रहा है…  [%d/%d] %s", "Trabajando…  [%d/%d] %s", "En cours…  [%d/%d] %s", "جارٍ العمل…  [%d/%d] %s", "চলছে…  [%d/%d] %s", "Trabalhando…  [%d/%d] %s", "Выполняется…  [%d/%d] %s", "Çalışıyor…  [%d/%d] %s"},
	{"Error · ", "错误 · ", "त्रुटि · ", "Error · ", "Erreur · ", "خطأ · ", "ত্রুটি · ", "Erro · ", "Ошибка · ", "Hata · "},
	{" • Completed actions were not rolled back.", " • 已完成的操作不会被撤销。", " • पूर्ण की गई क्रियाएँ वापस नहीं ली गईं।", " • Las acciones completadas no se revirtieron.", " • Les actions terminées n’ont pas été annulées.", " • لم يتم التراجع عن الإجراءات المكتملة.", " • সম্পন্ন কাজগুলো ফেরত নেওয়া হয়নি।", " • As ações concluídas não foram desfeitas.", " • Выполненные действия не были отменены.", " • Tamamlanan işlemler geri alınmadı."},
	{"Rename", "重命名", "नाम बदलें", "Renombrar", "Renommer", "إعادة تسمية", "নাম পরিবর্তন", "Renomear", "Переименовать", "Yeniden adlandır"},
	{"Clear session", "清空会话", "सत्र साफ़ करें", "Limpiar sesión", "Effacer la session", "مسح الجلسة", "সেশন পরিষ্কার করুন", "Limpar sessão", "Очистить сессию", "Oturumu temizle"},
	{"Delete session", "删除会话", "सत्र हटाएँ", "Eliminar sesión", "Supprimer la session", "حذف الجلسة", "সেশন মুছুন", "Excluir sessão", "Удалить сессию", "Oturumu sil"},
	{"Copy last reply", "复制最后回复", "अंतिम उत्तर कॉपी करें", "Copiar última respuesta", "Copier la dernière réponse", "نسخ آخر رد", "শেষ উত্তর কপি করুন", "Copiar última resposta", "Копировать последний ответ", "Son yanıtı kopyala"},
	{"Export Markdown...", "导出 Markdown...", "Markdown निर्यात...", "Exportar Markdown...", "Exporter en Markdown...", "تصدير Markdown...", "Markdown এক্সপোর্ট...", "Exportar Markdown...", "Экспорт Markdown...", "Markdown dışa aktar..."},
	{"Export JSON...", "导出 JSON...", "JSON निर्यात...", "Exportar JSON...", "Exporter en JSON...", "تصدير JSON...", "JSON এক্সপোর্ট...", "Exportar JSON...", "Экспорт JSON...", "JSON dışa aktar..."},
	{"Full access enabled", "已启用完全权限", "पूर्ण पहुँच सक्रिय", "Acceso total activado", "Accès complet activé", "الوصول الكامل مفعّل", "সম্পূর্ণ অ্যাক্সেস চালু", "Acesso total ativado", "Полный доступ включён", "Tam yetki etkin"},
	{"File writes and shell commands run without per-action confirmation. The Windows build runs elevated as Administrator. File contents and command outputs may be sent to OpenCode Go.",
		"文件写入和 Shell 命令将无需逐项确认直接执行。Windows 版本以管理员权限运行。文件内容和命令输出可能会发送到 OpenCode Go。",
		"फ़ाइल लिखना और शेल कमांड प्रत्येक क्रिया की पुष्टि के बिना चलते हैं। Windows संस्करण व्यवस्थापक के रूप में चलता है। फ़ाइल सामग्री और कमांड आउटपुट OpenCode Go को भेजे जा सकते हैं।",
		"Las escrituras de archivos y los comandos de shell se ejecutan sin confirmación individual. La versión de Windows se ejecuta como administrador. El contenido de archivos y la salida de comandos pueden enviarse a OpenCode Go.",
		"Les écritures de fichiers et commandes shell s’exécutent sans confirmation. La version Windows s’exécute en administrateur. Le contenu des fichiers et les sorties de commandes peuvent être envoyés à OpenCode Go.",
		"تُنفَّذ كتابة الملفات وأوامر الشل دون تأكيد لكل إجراء. تعمل نسخة Windows بصلاحيات المسؤول. قد تُرسل محتويات الملفات ونواتج الأوامر إلى OpenCode Go.",
		"ফাইল লেখা ও শেল কমান্ড আলাদা নিশ্চিতকরণ ছাড়াই চলে। Windows সংস্করণ অ্যাডমিনিস্ট্রেটর হিসেবে চলে। ফাইলের বিষয়বস্তু ও কমান্ডের আউটপুট OpenCode Go-তে পাঠানো হতে পারে।",
		"Gravações de arquivos e comandos de shell executam sem confirmação individual. A versão do Windows executa como Administrador. Conteúdos de arquivos e saídas de comandos podem ser enviados ao OpenCode Go.",
		"Запись файлов и shell-команды выполняются без подтверждения каждого действия. Версия для Windows запускается от имени администратора. Содержимое файлов и вывод команд могут отправляться в OpenCode Go.",
		"Dosya yazma ve kabuk komutları işlem başına onay istenmeden çalışır. Windows sürümü Yönetici olarak çalışır. Dosya içerikleri ve komut çıktıları OpenCode Go'ya gönderilebilir."},
	{"Commands", "命令", "कमांड", "Comandos", "Commandes", "الأوامر", "কমান্ড", "Comandos", "Команды", "Komutlar"},
	{"/model <name>   Switch model\n/clear          Clear session\n/save [.md]     Export session\n/auto           Access mode info\n/exit           Close tab\n\nShortcuts:\nCtrl+N New · Ctrl+W Close · Ctrl+K Search\nCtrl+, Settings · Ctrl+B Sidebar\nCtrl++ / Ctrl+- / Ctrl+0 UI scale\nF11 / Esc Focus Mode",
		"/model <名称>   切换模型\n/clear          清空会话\n/save [.md]     导出会话\n/auto           权限模式说明\n/exit           关闭标签页\n\n快捷键：\nCtrl+N 新建 · Ctrl+W 关闭 · Ctrl+K 搜索\nCtrl+, 设置 · Ctrl+B 侧边栏\nCtrl++ / Ctrl+- / Ctrl+0 界面缩放\nF11 / Esc 专注模式",
		"/model <नाम>   मॉडल बदलें\n/clear          सत्र साफ़ करें\n/save [.md]     सत्र निर्यात\n/auto           पहुँच मोड जानकारी\n/exit           टैब बंद करें\n\nशॉर्टकट:\nCtrl+N नया · Ctrl+W बंद · Ctrl+K खोज\nCtrl+, सेटिंग्स · Ctrl+B साइडबार\nCtrl++ / Ctrl+- / Ctrl+0 UI स्केल\nF11 / Esc फ़ोकस मोड",
		"/model <nombre>   Cambiar modelo\n/clear          Limpiar sesión\n/save [.md]     Exportar sesión\n/auto           Info del modo de acceso\n/exit           Cerrar pestaña\n\nAtajos:\nCtrl+N Nueva · Ctrl+W Cerrar · Ctrl+K Buscar\nCtrl+, Ajustes · Ctrl+B Barra lateral\nCtrl++ / Ctrl+- / Ctrl+0 Escala\nF11 / Esc Modo foco",
		"/model <nom>   Changer de modèle\n/clear          Effacer la session\n/save [.md]     Exporter la session\n/auto           Infos du mode d’accès\n/exit           Fermer l’onglet\n\nRaccourcis :\nCtrl+N Nouvelle · Ctrl+W Fermer · Ctrl+K Rechercher\nCtrl+, Paramètres · Ctrl+B Barre latérale\nCtrl++ / Ctrl+- / Ctrl+0 Échelle\nF11 / Échap Mode focus",
		"/model <الاسم>   تغيير النموذج\n/clear          مسح الجلسة\n/save [.md]     تصدير الجلسة\n/auto           معلومات وضع الوصول\n/exit           إغلاق التبويب\n\nالاختصارات:\nCtrl+N جديد · Ctrl+W إغلاق · Ctrl+K بحث\nCtrl+, الإعدادات · Ctrl+B الشريط الجانبي\nCtrl++ / Ctrl+- / Ctrl+0 حجم الواجهة\nF11 / Esc وضع التركيز",
		"/model <নাম>   মডেল পরিবর্তন\n/clear          সেশন পরিষ্কার\n/save [.md]     সেশন এক্সপোর্ট\n/auto           অ্যাক্সেস মোড তথ্য\n/exit           ট্যাব বন্ধ\n\nশর্টকাট:\nCtrl+N নতুন · Ctrl+W বন্ধ · Ctrl+K খোঁজ\nCtrl+, সেটিংস · Ctrl+B সাইডবার\nCtrl++ / Ctrl+- / Ctrl+0 UI স্কেল\nF11 / Esc ফোকাস মোড",
		"/model <nome>   Trocar modelo\n/clear          Limpar sessão\n/save [.md]     Exportar sessão\n/auto           Info do modo de acesso\n/exit           Fechar aba\n\nAtalhos:\nCtrl+N Nova · Ctrl+W Fechar · Ctrl+K Pesquisar\nCtrl+, Configurações · Ctrl+B Barra lateral\nCtrl++ / Ctrl+- / Ctrl+0 Escala\nF11 / Esc Modo foco",
		"/model <имя>   Сменить модель\n/clear          Очистить сессию\n/save [.md]     Экспорт сессии\n/auto           Режим доступа\n/exit           Закрыть вкладку\n\nГорячие клавиши:\nCtrl+N Новая · Ctrl+W Закрыть · Ctrl+K Поиск\nCtrl+, Настройки · Ctrl+B Боковая панель\nCtrl++ / Ctrl+- / Ctrl+0 Масштаб\nF11 / Esc Режим фокуса",
		"/model <ad>   Model değiştir\n/clear          Oturumu temizle\n/save [.md]     Oturumu dışa aktar\n/auto           Erişim modu bilgisi\n/exit           Sekmeyi kapat\n\nKısayollar:\nCtrl+N Yeni · Ctrl+W Kapat · Ctrl+K Ara\nCtrl+, Ayarlar · Ctrl+B Kenar çubuğu\nCtrl++ / Ctrl+- / Ctrl+0 Arayüz ölçeği\nF11 / Esc Odak modu"},
	{"Enter your OpenCode Go API key.", "请输入 OpenCode Go API 密钥。", "अपनी OpenCode Go API कुंजी दर्ज करें।", "Introduce tu clave API de OpenCode Go.", "Saisissez votre clé API OpenCode Go.", "أدخل مفتاح OpenCode Go API.", "আপনার OpenCode Go API কী দিন।", "Digite sua chave API do OpenCode Go.", "Введите API-ключ OpenCode Go.", "OpenCode Go API anahtarını gir."},
	{"Key saved (encrypted with Windows DPAPI). Enter a new key to replace it.", "密钥已保存（使用 Windows DPAPI 加密）。输入新密钥可替换。", "कुंजी सहेजी गई (Windows DPAPI से एन्क्रिप्टेड)। बदलने के लिए नई कुंजी दर्ज करें।", "Clave guardada (cifrada con Windows DPAPI). Introduce una nueva para reemplazarla.", "Clé enregistrée (chiffrée avec Windows DPAPI). Saisissez-en une nouvelle pour la remplacer.", "تم حفظ المفتاح (مشفّر بـ Windows DPAPI). أدخل مفتاحاً جديداً للاستبدال.", "কী সংরক্ষিত (Windows DPAPI দিয়ে এনক্রিপ্টেড)। বদলাতে নতুন কী দিন।", "Chave salva (criptografada com Windows DPAPI). Digite uma nova para substituir.", "Ключ сохранён (зашифрован Windows DPAPI). Введите новый для замены.", "Anahtar kaydedildi (Windows DPAPI ile şifreli). Değiştirmek için yenisini gir."},
	{"Settings • Vaio Agent v", "设置 • Vaio Agent v", "सेटिंग्स • Vaio Agent v", "Ajustes • Vaio Agent v", "Paramètres • Vaio Agent v", "الإعدادات • Vaio Agent v", "সেটিংস • Vaio Agent v", "Configurações • Vaio Agent v", "Настройки • Vaio Agent v", "Ayarlar • Vaio Agent v"},
	{"OpenCode Go API key", "OpenCode Go API 密钥", "OpenCode Go API कुंजी", "Clave API de OpenCode Go", "Clé API OpenCode Go", "مفتاح OpenCode Go API", "OpenCode Go API কী", "Chave API do OpenCode Go", "API-ключ OpenCode Go", "OpenCode Go API anahtarı"},
	{"OpenCode Go • API Key", "OpenCode Go • API 密钥", "OpenCode Go • API कुंजी", "OpenCode Go • Clave API", "OpenCode Go • Clé API", "OpenCode Go • مفتاح API", "OpenCode Go • API কী", "OpenCode Go • Chave API", "OpenCode Go • API-ключ", "OpenCode Go • API Anahtarı"},
	{"Save key", "保存密钥", "कुंजी सहेजें", "Guardar clave", "Enregistrer", "حفظ المفتاح", "কী সংরক্ষণ", "Salvar chave", "Сохранить ключ", "Anahtarı kaydet"},
	{"Remove", "移除", "हटाएँ", "Quitar", "Supprimer", "إزالة", "সরান", "Remover", "Удалить", "Kaldır"},
	{"Model ID (custom model supported)", "模型 ID（支持自定义模型）", "मॉडल ID (कस्टम मॉडल समर्थित)", "ID del modelo (modelos personalizados)", "ID du modèle (modèle personnalisé possible)", "معرّف النموذج (يدعم نماذج مخصصة)", "মডেল ID (কাস্টম মডেল সমর্থিত)", "ID do modelo (modelo personalizado aceito)", "ID модели (поддерживаются свои модели)", "Model kimliği (özel model desteklenir)"},
	{"List ▾", "列表 ▾", "सूची ▾", "Lista ▾", "Liste ▾", "قائمة ▾", "তালিকা ▾", "Lista ▾", "Список ▾", "Liste ▾"},
	{"Agent Tools (enable / disable)", "智能体工具（启用 / 禁用）", "एजेंट टूल्स (चालू / बंद)", "Herramientas del agente (activar / desactivar)", "Outils de l’agent (activer / désactiver)", "أدوات الوكيل (تفعيل / تعطيل)", "এজেন্ট টুলস (চালু / বন্ধ)", "Ferramentas do agente (ativar / desativar)", "Инструменты агента (вкл / выкл)", "Ajan araçları (aç / kapat)"},
	{"Appearance & Limits", "外观与限制", "रूप और सीमाएँ", "Apariencia y límites", "Apparence et limites", "المظهر والحدود", "চেহারা ও সীমা", "Aparência e limites", "Внешний вид и лимиты", "Görünüm ve sınırlar"},
	{"UI Scale: %d%%", "界面缩放：%d%%", "UI स्केल: %d%%", "Escala de interfaz: %d%%", "Échelle de l’interface : %d%%", "حجم الواجهة: %d%%", "UI স্কেল: %d%%", "Escala da interface: %d%%", "Масштаб интерфейса: %d%%", "Arayüz ölçeği: %d%%"},
	{"Max steps: %d", "最大步数：%d", "अधिकतम चरण: %d", "Pasos máximos: %d", "Étapes max : %d", "أقصى عدد خطوات: %d", "সর্বোচ্চ ধাপ: %d", "Passos máx.: %d", "Макс. шагов: %d", "Maks. adım: %d"},
	{"Sidebar: Visible", "侧边栏：显示", "साइडबार: दिखाएँ", "Barra lateral: visible", "Barre latérale : visible", "الشريط الجانبي: ظاهر", "সাইডবার: দৃশ্যমান", "Barra lateral: visível", "Боковая панель: показана", "Kenar çubuğu: Görünür"},
	{"Sidebar: Hidden", "侧边栏：隐藏", "साइडबार: छिपा", "Barra lateral: oculta", "Barre latérale : masquée", "الشريط الجانبي: مخفي", "সাইডবার: লুকানো", "Barra lateral: oculta", "Боковая панель: скрыта", "Kenar çubuğu: Gizli"},
	{"Working Folder", "工作文件夹", "कार्य फ़ोल्डर", "Carpeta de trabajo", "Dossier de travail", "مجلد العمل", "ওয়ার্কিং ফোল্ডার", "Pasta de trabalho", "Рабочая папка", "Çalışma klasörü"},
	{"Change…", "更改…", "बदलें…", "Cambiar…", "Changer…", "تغيير…", "পরিবর্তন…", "Alterar…", "Изменить…", "Değiştir…"},
	{"Memory / Local Note (system prompt)", "记忆 / 本地备注（系统提示）", "मेमोरी / स्थानीय नोट (सिस्टम प्रॉम्प्ट)", "Memoria / nota local (prompt del sistema)", "Mémoire / note locale (prompt système)", "الذاكرة / ملاحظة محلية (موجّه النظام)", "মেমোরি / লোকাল নোট (সিস্টেম প্রম্পট)", "Memória / nota local (prompt do sistema)", "Память / локальная заметка (системный промпт)", "Hafıza / yerel not (sistem istemi)"},
	{"Save & Close", "保存并关闭", "सहेजें और बंद करें", "Guardar y cerrar", "Enregistrer et fermer", "حفظ وإغلاق", "সংরক্ষণ ও বন্ধ", "Salvar e fechar", "Сохранить и закрыть", "Kaydet ve kapat"},
	{"Close", "关闭", "बंद करें", "Cerrar", "Fermer", "إغلاق", "বন্ধ করুন", "Fechar", "Закрыть", "Kapat"},
	{"Enter your API key first.", "请先输入 API 密钥。", "पहले API कुंजी दर्ज करें।", "Introduce primero la clave API.", "Saisissez d’abord la clé API.", "أدخل مفتاح API أولاً.", "আগে API কী দিন।", "Digite a chave API primeiro.", "Сначала введите API-ключ.", "Önce API anahtarını gir."},
	{"Invalid API key format.", "API 密钥格式无效。", "API कुंजी का प्रारूप अमान्य है।", "Formato de clave API no válido.", "Format de clé API invalide.", "صيغة مفتاح API غير صالحة.", "API কী-এর ফরম্যাট সঠিক নয়।", "Formato de chave API inválido.", "Неверный формат API-ключа.", "Geçersiz API anahtarı biçimi."},
	{"Could not save key: ", "无法保存密钥：", "कुंजी सहेज नहीं सके: ", "No se pudo guardar la clave: ", "Impossible d’enregistrer la clé : ", "تعذّر حفظ المفتاح: ", "কী সংরক্ষণ করা যায়নি: ", "Não foi possível salvar a chave: ", "Не удалось сохранить ключ: ", "Anahtar kaydedilemedi: "},
	{"Key saved and encrypted with DPAPI.", "密钥已保存并使用 DPAPI 加密。", "कुंजी सहेजी और DPAPI से एन्क्रिप्ट की गई।", "Clave guardada y cifrada con DPAPI.", "Clé enregistrée et chiffrée avec DPAPI.", "تم حفظ المفتاح وتشفيره بـ DPAPI.", "কী সংরক্ষিত ও DPAPI দিয়ে এনক্রিপ্টেড।", "Chave salva e criptografada com DPAPI.", "Ключ сохранён и зашифрован DPAPI.", "Anahtar kaydedildi ve DPAPI ile şifrelendi."},
	{"API key saved", "API 密钥已保存", "API कुंजी सहेजी गई", "Clave API guardada", "Clé API enregistrée", "تم حفظ مفتاح API", "API কী সংরক্ষিত", "Chave API salva", "API-ключ сохранён", "API anahtarı kaydedildi"},
	{"Remove API key", "移除 API 密钥", "API कुंजी हटाएँ", "Quitar clave API", "Supprimer la clé API", "إزالة مفتاح API", "API কী সরান", "Remover chave API", "Удалить API-ключ", "API anahtarını kaldır"},
	{"Remove the saved OpenCode Go API key?", "移除已保存的 OpenCode Go API 密钥？", "सहेजी गई OpenCode Go API कुंजी हटाएँ?", "¿Quitar la clave API de OpenCode Go guardada?", "Supprimer la clé API OpenCode Go enregistrée ?", "إزالة مفتاح OpenCode Go API المحفوظ؟", "সংরক্ষিত OpenCode Go API কী সরাবেন?", "Remover a chave API do OpenCode Go salva?", "Удалить сохранённый API-ключ OpenCode Go?", "Kayıtlı OpenCode Go API anahtarı kaldırılsın mı?"},
	{"Could not remove key: ", "无法移除密钥：", "कुंजी हटा नहीं सके: ", "No se pudo quitar la clave: ", "Impossible de supprimer la clé : ", "تعذّرت إزالة المفتاح: ", "কী সরানো যায়নি: ", "Não foi possível remover a chave: ", "Не удалось удалить ключ: ", "Anahtar kaldırılamadı: "},
	{"Saved API key removed.", "已移除保存的 API 密钥。", "सहेजी गई API कुंजी हटाई गई।", "Clave API guardada eliminada.", "Clé API enregistrée supprimée.", "تمت إزالة مفتاح API المحفوظ.", "সংরক্ষিত API কী সরানো হয়েছে।", "Chave API salva removida.", "Сохранённый API-ключ удалён.", "Kayıtlı API anahtarı kaldırıldı."},
	{"API key removed", "API 密钥已移除", "API कुंजी हटाई गई", "Clave API eliminada", "Clé API supprimée", "تمت إزالة مفتاح API", "API কী সরানো হয়েছে", "Chave API removida", "API-ключ удалён", "API anahtarı kaldırıldı"},
	{"Select working folder", "选择工作文件夹", "कार्य फ़ोल्डर चुनें", "Seleccionar carpeta de trabajo", "Choisir le dossier de travail", "اختر مجلد العمل", "ওয়ার্কিং ফোল্ডার বেছে নিন", "Selecionar pasta de trabalho", "Выберите рабочую папку", "Çalışma klasörünü seç"},
	{"Folder updated", "文件夹已更新", "फ़ोल्डर अपडेट हुआ", "Carpeta actualizada", "Dossier mis à jour", "تم تحديث المجلد", "ফোল্ডার আপডেট হয়েছে", "Pasta atualizada", "Папка обновлена", "Klasör güncellendi"},
	{"Error", "错误", "त्रुटि", "Error", "Erreur", "خطأ", "ত্রুটি", "Erro", "Ошибка", "Hata"},
	{"Could not open folder: ", "无法打开文件夹：", "फ़ोल्डर नहीं खुला: ", "No se pudo abrir la carpeta: ", "Impossible d’ouvrir le dossier : ", "تعذّر فتح المجلد: ", "ফোল্ডার খোলা যায়নি: ", "Não foi possível abrir a pasta: ", "Не удалось открыть папку: ", "Klasör açılamadı: "},
	{"Settings saved", "设置已保存", "सेटिंग्स सहेजी गईं", "Ajustes guardados", "Paramètres enregistrés", "تم حفظ الإعدادات", "সেটিংস সংরক্ষিত", "Configurações salvas", "Настройки сохранены", "Ayarlar kaydedildi"},
	{"Search sessions", "搜索会话", "सत्र खोजें", "Buscar sesiones", "Rechercher des sessions", "البحث في الجلسات", "সেশন খুঁজুন", "Pesquisar sessões", "Поиск сессий", "Oturumlarda ara"},
	{"Search sessions… (right-click: delete)", "搜索会话…（右键：删除）", "सत्र खोजें… (राइट-क्लिक: हटाएँ)", "Buscar sesiones… (clic derecho: eliminar)", "Rechercher… (clic droit : supprimer)", "ابحث في الجلسات… (نقر أيمن: حذف)", "সেশন খুঁজুন… (ডান-ক্লিক: মুছুন)", "Pesquisar sessões… (botão direito: excluir)", "Поиск сессий… (ПКМ: удалить)", "Oturumlarda ara… (sağ tık: sil)"},
	{"No matching sessions.", "没有匹配的会话。", "कोई मेल खाता सत्र नहीं।", "No hay sesiones coincidentes.", "Aucune session correspondante.", "لا توجد جلسات مطابقة.", "কোনো মিলে যাওয়া সেশন নেই।", "Nenhuma sessão correspondente.", "Совпадающих сессий нет.", "Eşleşen oturum yok."},
	{"%d turns", "%d 轮对话", "%d बार वार्तालाप", "%d turnos", "%d échanges", "%d محادثات", "%d বার্তা বিনিময়", "%d turnos", "%d ходов", "%d tur"},
	{"Select model", "选择模型", "मॉडल चुनें", "Seleccionar modelo", "Choisir le modèle", "اختر النموذج", "মডেল বেছে নিন", "Selecionar modelo", "Выбрать модель", "Model seç"},
	{"Custom model ID…", "自定义模型 ID…", "कस्टम मॉडल ID…", "ID de modelo personalizado…", "ID de modèle personnalisé…", "معرّف نموذج مخصص…", "কাস্টম মডেল ID…", "ID de modelo personalizado…", "Свой ID модели…", "Özel model kimliği…"},
	{"Use", "使用", "उपयोग करें", "Usar", "Utiliser", "استخدام", "ব্যবহার করুন", "Usar", "Применить", "Kullan"},
	{"Enabled", "已启用", "चालू", "Activado", "Activé", "مفعّل", "চালু", "Ativado", "Включено", "Açık"},
	{"Disabled", "已禁用", "बंद", "Desactivado", "Désactivé", "معطّل", "বন্ধ", "Desativado", "Выключено", "Kapalı"},
	{"✓ Selected · ", "✓ 已选择 · ", "✓ चयनित · ", "✓ Seleccionado · ", "✓ Sélectionné · ", "✓ محدد · ", "✓ নির্বাচিত · ", "✓ Selecionado · ", "✓ Выбрано · ", "✓ Seçili · "},
	{"Scheduler (task drafts)", "计划任务（任务草稿）", "शेड्यूलर (कार्य ड्राफ़्ट)", "Programador (borradores)", "Planificateur (brouillons)", "المجدول (مسودات المهام)", "শিডিউলার (কাজের খসড়া)", "Agendador (rascunhos)", "Планировщик (черновики)", "Zamanlayıcı (görev taslakları)"},
	{"Task prompt…", "任务提示…", "कार्य प्रॉम्प्ट…", "Descripción de la tarea…", "Description de la tâche…", "وصف المهمة…", "কাজের প্রম্পট…", "Descrição da tarefa…", "Описание задачи…", "Görev tanımı…"},
	{"Drafts are saved locally and do not run in the background.", "草稿保存在本地，不会在后台运行。", "ड्राफ़्ट स्थानीय रूप से सहेजे जाते हैं और पृष्ठभूमि में नहीं चलते।", "Los borradores se guardan localmente y no se ejecutan en segundo plano.", "Les brouillons sont enregistrés localement et ne s’exécutent pas en arrière-plan.", "تُحفظ المسودات محلياً ولا تعمل في الخلفية.", "খসড়া লোকালি সংরক্ষিত হয়, ব্যাকগ্রাউন্ডে চলে না।", "Os rascunhos são salvos localmente e não executam em segundo plano.", "Черновики хранятся локально и не выполняются в фоне.", "Taslaklar yerelde saklanır, arka planda çalışmaz."},
	{"Add", "添加", "जोड़ें", "Añadir", "Ajouter", "إضافة", "যোগ করুন", "Adicionar", "Добавить", "Ekle"},
	{"No task drafts saved.", "没有已保存的任务草稿。", "कोई कार्य ड्राफ़्ट सहेजा नहीं गया।", "No hay borradores guardados.", "Aucun brouillon enregistré.", "لا توجد مسودات محفوظة.", "কোনো কাজের খসড়া সংরক্ষিত নেই।", "Nenhum rascunho salvo.", "Черновиков нет.", "Kayıtlı görev taslağı yok."},
	{"Daily · ", "每天 · ", "रोज़ · ", "Diario · ", "Quotidien · ", "يومياً · ", "দৈনিক · ", "Diário · ", "Ежедневно · ", "Her gün · "},
	{" · Load draft", " · 载入草稿", " · ड्राफ़्ट लोड करें", " · Cargar borrador", " · Charger le brouillon", " · تحميل المسودة", " · খসড়া লোড করুন", " · Carregar rascunho", " · Загрузить черновик", " · Taslağı yükle"},
	{"Del", "删除", "हटाएँ", "Borrar", "Suppr.", "حذف", "মুছুন", "Excluir", "Удал.", "Sil"},
	{"Task and time required", "请填写任务和时间", "कार्य और समय आवश्यक है", "Se requiere tarea y hora", "Tâche et heure requises", "المهمة والوقت مطلوبان", "কাজ ও সময় প্রয়োজন", "Tarefa e hora são obrigatórias", "Укажите задачу и время", "Görev ve saat gerekli"},
	{"Files & workspace", "文件与工作区", "फ़ाइलें और वर्कस्पेस", "Archivos y espacio de trabajo", "Fichiers et espace de travail", "الملفات ومساحة العمل", "ফাইল ও ওয়ার্কস্পেস", "Arquivos e espaço de trabalho", "Файлы и рабочая область", "Dosyalar ve çalışma alanı"},
	{"Working folder", "工作文件夹", "कार्य फ़ोल्डर", "Carpeta de trabajo", "Dossier de travail", "مجلد العمل", "ওয়ার্কিং ফোল্ডার", "Pasta de trabalho", "Рабочая папка", "Çalışma klasörü"},
	{"List folder with agent", "用智能体列出文件夹", "एजेंट से फ़ोल्डर सूचीबद्ध करें", "Listar carpeta con el agente", "Lister le dossier avec l’agent", "عرض المجلد عبر الوكيل", "এজেন্ট দিয়ে ফোল্ডার তালিকা", "Listar pasta com o agente", "Показать папку через агента", "Klasörü ajanla listele"},
	{"Inserts a listing prompt into the input box", "在输入框中插入列出文件的提示", "इनपुट बॉक्स में सूची प्रॉम्प्ट डालता है", "Inserta un prompt de listado en el cuadro de entrada", "Insère une demande de liste dans la zone de saisie", "يُدرج طلب عرض في مربع الإدخال", "ইনপুট বক্সে তালিকার প্রম্পট বসায়", "Insere um prompt de listagem na caixa de entrada", "Вставляет запрос списка в поле ввода", "Giriş kutusuna listeleme istemi ekler"},
	{"Open in Explorer", "在资源管理器中打开", "Explorer में खोलें", "Abrir en el Explorador", "Ouvrir dans l’Explorateur", "فتح في المستكشف", "Explorer-এ খুলুন", "Abrir no Explorer", "Открыть в Проводнике", "Gezgin'de aç"},
	{"Change working folder", "更改工作文件夹", "कार्य फ़ोल्डर बदलें", "Cambiar carpeta de trabajo", "Changer le dossier de travail", "تغيير مجلد العمل", "ওয়ার্কিং ফোল্ডার পরিবর্তন", "Alterar pasta de trabalho", "Сменить рабочую папку", "Çalışma klasörünü değiştir"},
	{"Absolute paths can still access any folder", "仍可通过绝对路径访问任何文件夹", "पूर्ण पथ से किसी भी फ़ोल्डर तक पहुँच संभव है", "Las rutas absolutas siguen accediendo a cualquier carpeta", "Les chemins absolus accèdent toujours à tout dossier", "يمكن الوصول لأي مجلد عبر المسارات المطلقة", "পূর্ণ পাথ দিয়ে যেকোনো ফোল্ডারে যাওয়া যায়", "Caminhos absolutos ainda acessam qualquer pasta", "Абсолютные пути по-прежнему дают доступ к любой папке", "Mutlak yollarla her klasöre erişilebilir"},
	{"List the files in the current working directory.", "列出当前工作目录中的文件。", "वर्तमान कार्य निर्देशिका की फ़ाइलें सूचीबद्ध करें।", "Lista los archivos del directorio de trabajo actual.", "Liste les fichiers du dossier de travail actuel.", "اعرض الملفات في مجلد العمل الحالي.", "বর্তমান ওয়ার্কিং ডিরেক্টরির ফাইলগুলোর তালিকা দেখান।", "Liste os arquivos do diretório de trabalho atual.", "Покажи список файлов в текущей рабочей папке.", "Geçerli çalışma klasöründeki dosyaları listele."},
	{"Session details", "会话详情", "सत्र विवरण", "Detalles de sesión", "Détails de session", "تفاصيل الجلسة", "সেশন বিবরণ", "Detalhes da sessão", "Детали сессии", "Oturum ayrıntıları"},
	{"Export Markdown (.md)", "导出 Markdown (.md)", "Markdown निर्यात (.md)", "Exportar Markdown (.md)", "Exporter Markdown (.md)", "تصدير Markdown (.md)", "Markdown এক্সপোর্ট (.md)", "Exportar Markdown (.md)", "Экспорт Markdown (.md)", "Markdown dışa aktar (.md)"},
	{"Export JSON (.json)", "导出 JSON (.json)", "JSON निर्यात (.json)", "Exportar JSON (.json)", "Exporter JSON (.json)", "تصدير JSON (.json)", "JSON এক্সপোর্ট (.json)", "Exportar JSON (.json)", "Экспорт JSON (.json)", "JSON dışa aktar (.json)"},
	{"Export full session log", "导出完整会话记录", "पूरा सत्र लॉग निर्यात करें", "Exportar el registro completo", "Exporter le journal complet", "تصدير سجل الجلسة كاملاً", "সম্পূর্ণ সেশন লগ এক্সপোর্ট", "Exportar o registro completo", "Экспорт полного журнала сессии", "Tüm oturum günlüğünü dışa aktar"},
	{"Clear history", "清空历史", "इतिहास साफ़ करें", "Limpiar historial", "Effacer l’historique", "مسح السجل", "ইতিহাস মুছুন", "Limpar histórico", "Очистить историю", "Geçmişi temizle"},
	{"Deletes messages in this session only", "仅删除此会话中的消息", "केवल इस सत्र के संदेश हटाता है", "Elimina solo los mensajes de esta sesión", "Supprime uniquement les messages de cette session", "يحذف رسائل هذه الجلسة فقط", "শুধু এই সেশনের বার্তা মুছে", "Exclui apenas as mensagens desta sessão", "Удаляет сообщения только этой сессии", "Yalnızca bu oturumdaki mesajları siler"},
	{"Session renamed", "会话已重命名", "सत्र का नाम बदला गया", "Sesión renombrada", "Session renommée", "تمت إعادة تسمية الجلسة", "সেশনের নাম পরিবর্তিত", "Sessão renomeada", "Сессия переименована", "Oturum yeniden adlandırıldı"},
	{"General Assistant", "通用助手", "सामान्य सहायक", "Asistente general", "Assistant général", "مساعد عام", "সাধারণ সহায়ক", "Assistente geral", "Общий ассистент", "Genel asistan"},
	{"Code Expert", "代码专家", "कोड विशेषज्ञ", "Experto en código", "Expert code", "خبير برمجة", "কোড বিশেষজ্ঞ", "Especialista em código", "Эксперт по коду", "Kod uzmanı"},
	{"Analyst", "分析师", "विश्लेषक", "Analista", "Analyste", "محلل", "বিশ্লেষক", "Analista", "Аналитик", "Analist"},
	{"Planner", "规划师", "योजनाकार", "Planificador", "Planificateur", "مخطط", "পরিকল্পক", "Planejador", "Планировщик", "Planlayıcı"},
	{"All tasks", "所有任务", "सभी कार्य", "Todas las tareas", "Toutes les tâches", "جميع المهام", "সব কাজ", "Todas as tarefas", "Все задачи", "Tüm görevler"},
	{"Code and tests", "代码与测试", "कोड और टेस्ट", "Código y pruebas", "Code et tests", "كود واختبارات", "কোড ও টেস্ট", "Código e testes", "Код и тесты", "Kod ve testler"},
	{"Project review", "项目检查", "प्रोजेक्ट समीक्षा", "Revisión del proyecto", "Revue du projet", "مراجعة المشروع", "প্রজেক্ট পর্যালোচনা", "Revisão do projeto", "Обзор проекта", "Proje inceleme"},
	{"Plan only", "仅规划", "केवल योजना", "Solo planificación", "Planification seule", "تخطيط فقط", "শুধু পরিকল্পনা", "Apenas planejamento", "Только план", "Yalnızca plan"},
	{"List folder entries", "列出文件夹内容", "फ़ोल्डर प्रविष्टियाँ सूचीबद्ध करें", "Listar entradas de carpeta", "Lister le contenu du dossier", "عرض محتويات المجلد", "ফোল্ডারের তালিকা", "Listar itens da pasta", "Список содержимого папки", "Klasör girdilerini listele"},
	{"Read UTF-8 file", "读取 UTF-8 文件", "UTF-8 फ़ाइल पढ़ें", "Leer archivo UTF-8", "Lire un fichier UTF-8", "قراءة ملف UTF-8", "UTF-8 ফাইল পড়ুন", "Ler arquivo UTF-8", "Читать файл UTF-8", "UTF-8 dosyası oku"},
	{"Write UTF-8 file", "写入 UTF-8 文件", "UTF-8 फ़ाइल लिखें", "Escribir archivo UTF-8", "Écrire un fichier UTF-8", "كتابة ملف UTF-8", "UTF-8 ফাইল লিখুন", "Gravar arquivo UTF-8", "Записать файл UTF-8", "UTF-8 dosyası yaz"},
	{"Run shell command", "运行 Shell 命令", "शेल कमांड चलाएँ", "Ejecutar comando de shell", "Exécuter une commande shell", "تشغيل أمر شل", "শেল কমান্ড চালান", "Executar comando de shell", "Выполнить shell-команду", "Kabuk komutu çalıştır"},
	{"Inspect project", "检查项目", "प्रोजेक्ट जांचें", "Inspeccionar proyecto", "Analyser le projet", "فحص المشروع", "প্রজেক্ট দেখুন", "Inspecionar projeto", "Анализ проекта", "Projeyi incele"},
	{"Debug issue", "调试问题", "बग ठीक करें", "Depurar error", "Déboguer", "إصلاح خطأ", "ডিবাগ করুন", "Depurar erro", "Отладка", "Hata ayıkla"},
	{"Write code", "编写代码", "कोड लिखें", "Escribir código", "Écrire du code", "كتابة كود", "কোড লিখুন", "Escrever código", "Написать код", "Kod yaz"},
	{"Inspect the project structure and summarize the key files.", "检查项目结构并总结关键文件。", "प्रोजेक्ट संरचना जांचें और मुख्य फ़ाइलों का सारांश दें।", "Inspecciona la estructura del proyecto y resume los archivos clave.", "Inspecte la structure du projet et résume les fichiers clés.", "افحص بنية المشروع ولخّص الملفات المهمة.", "প্রজেক্টের গঠন দেখে মূল ফাইলগুলো সংক্ষেপে বলুন।", "Inspecione a estrutura do projeto e resuma os arquivos principais.", "Изучи структуру проекта и опиши ключевые файлы.", "Proje yapısını incele ve önemli dosyaları özetle."},
	{"Run the tests and identify the root cause of any failure.", "运行测试并找出失败的根本原因。", "टेस्ट चलाएँ और किसी भी विफलता का मूल कारण खोजें।", "Ejecuta las pruebas e identifica la causa raíz de cualquier fallo.", "Lance les tests et identifie la cause racine de tout échec.", "شغّل الاختبارات وحدّد السبب الجذري لأي فشل.", "টেস্ট চালিয়ে যেকোনো ব্যর্থতার মূল কারণ খুঁজুন।", "Execute os testes e identifique a causa raiz de qualquer falha.", "Запусти тесты и найди первопричину любой ошибки.", "Testleri çalıştır ve hatanın kök nedenini bul."},
	{"Write a simple function that adds two numbers in Go.", "用 Go 编写一个两数相加的简单函数。", "Go में दो संख्याएँ जोड़ने वाला सरल फ़ंक्शन लिखें।", "Escribe una función simple en Go que sume dos números.", "Écris une fonction Go simple qui additionne deux nombres.", "اكتب دالة بسيطة بلغة Go لجمع رقمين.", "Go-তে দুটি সংখ্যা যোগ করার সহজ ফাংশন লিখুন।", "Escreva uma função simples em Go que some dois números.", "Напиши простую функцию на Go для сложения двух чисел.", "Go ile iki sayıyı toplayan basit bir fonksiyon yaz."},
	{"Export session", "导出会话", "सत्र निर्यात करें", "Exportar sesión", "Exporter la session", "تصدير الجلسة", "সেশন এক্সপোর্ট", "Exportar sessão", "Экспорт сессии", "Oturumu dışa aktar"},
	{"All files", "所有文件", "सभी फ़ाइलें", "Todos los archivos", "Tous les fichiers", "كل الملفات", "সব ফাইল", "Todos os arquivos", "Все файлы", "Tüm dosyalar"},
	{"Language", "语言", "भाषा", "Idioma", "Langue", "اللغة", "ভাষা", "Idioma", "Язык", "Dil"},
	{"Check for Updates", "检查更新", "अपडेट जांचें", "Buscar actualizaciones", "Vérifier les mises à jour", "التحقق من التحديثات", "আপডেট খুঁজুন", "Verificar atualizações", "Проверить обновления", "Güncellemeleri kontrol et"},
	{"Updates", "更新", "अपडेट", "Actualizaciones", "Mises à jour", "التحديثات", "আপডেট", "Atualizações", "Обновления", "Güncellemeler"},
	{"Checking for updates…", "正在检查更新…", "अपडेट की जांच हो रही है…", "Buscando actualizaciones…", "Recherche de mises à jour…", "جارٍ التحقق من التحديثات…", "আপডেট খোঁজা হচ্ছে…", "Verificando atualizações…", "Проверка обновлений…", "Güncellemeler kontrol ediliyor…"},
	{"You are up to date!", "已是最新版本！", "आप नवीनतम संस्करण पर हैं!", "¡Estás actualizado!", "Vous êtes à jour !", "أنت تستخدم أحدث إصدار!", "আপনার সংস্করণ হালনাগাদ আছে!", "Você está atualizado!", "У вас последняя версия!", "Güncelsiniz!"},
	{"New version available!", "发现新版本！", "नया संस्करण उपलब्ध है!", "¡Nueva versión disponible!", "Nouvelle version disponible !", "إصدار جديد متاح!", "নতুন সংস্করণ উপলব্ধ!", "Nova versão disponível!", "Доступна новая версия!", "Yeni sürüm mevcut!"},
	{"Current version: ", "当前版本：", "वर्तमान संस्करण: ", "Versión actual: ", "Version actuelle : ", "الإصدار الحالي: ", "বর্তমান সংস্করণ: ", "Versão atual: ", "Текущая версия: ", "Mevcut sürüm: "},
	{"Latest version: ", "最新版本：", "नवीनतम संस्करण: ", "Última versión: ", "Dernière version : ", "أحدث إصدار: ", "সর্বশেষ সংস্করণ: ", "Última versão: ", "Последняя версия: ", "En son sürüm: "},
	{"Download & Install", "下载并安装", "डाउनलोड और इंस्टॉल", "Descargar e instalar", "Télécharger et installer", "تنزيل وتثبيت", "ডাউনলোড ও ইনস্টল", "Baixar e instalar", "Скачать и установить", "İndir ve Kur"},
	{"Open Download Page", "打开下载页面", "डाउनलोड पेज खोलें", "Abrir página de descarga", "Ouvrir la page de téléchargement", "فتح صفحة التنزيل", "ডাউনলোড পেজ খুলুন", "Abrir página de download", "Открыть страницу загрузки", "İndirme Sayfasını Aç"},
	{"Downloading update…", "正在下载更新…", "अपडेट डाउनलोड हो रहा है…", "Descargando actualización…", "Téléchargement de la mise à jour…", "جارٍ تنزيل التحديث…", "আপডেট ডাউনলোড হচ্ছে…", "Baixando atualização…", "Загрузка обновления…", "Güncelleme indiriliyor…"},
	{"Opened download page in browser.", "已在浏览器中打开下载页面。", "ब्राउज़र में डाउनलोड पेज खोला गया।", "Página de descarga abierta en el navegador.", "Page de téléchargement ouverte dans le navigateur.", "تم فتح صفحة التنزيل في المتصفح.", "ব্রাউজারে ডাউনলোড পেজ খোলা হয়েছে।", "Página de download aberta no navegador.", "Страница загрузки открыта в браузере.", "İndirme sayfası tarayıcıda açıldı."},
	{"Download failed. Opened release page in browser.", "下载失败，已在浏览器中打开下载页面。", "डाउनलोड विफल। ब्राउज़र में रिलीज़ पेज खोला गया।", "Descarga fallida. Se abrió la página de versiones.", "Échec du téléchargement. Page de téléchargement ouverte.", "فشل التنزيل. تم فتح صفحة الإصدار في المتصفح.", "ডাউনলোড ব্যর্থ। ব্রাউজারে রিলিজ পেজ খোলা হয়েছে।", "Falha no download. Página de lançamento aberta.", "Ошибка загрузки. Открыта страница релизов.", "İndirme başarısız. Sürüm sayfası tarayıcıda açıldı."},
	{"Could not save file. Opened release page in browser.", "无法保存文件，已在浏览器中打开下载页面。", "फ़ाइल सहेजी नहीं जा सकी। रिलीज़ पेज खोला गया।", "No se pudo guardar. Se abrió la página de versiones.", "Impossible d’enregistrer. Page de téléchargement ouverte.", "تعذّر حفظ الملف. تم فتح صفحة الإصدار في المتصفح.", "ফাইল সংরক্ষণ করা যায়নি। রিলিজ পেজ খোলা হয়েছে।", "Não foi possível salvar. Página aberta no navegador.", "Не удалось сохранить файл. Открыта страница релизов.", "Dosya kaydedilemedi. Sürüm sayfası tarayıcıda açıldı."},
	{"Update installed! Restart Vaio Agent to use the new version.", "更新已安装！请重启 Vaio Agent 以使用新版本。", "अपडेट इंस्टॉल हो गया! नया संस्करण उपयोग करने के लिए Vaio Agent पुनः प्रारंभ करें।", "¡Actualización instalada! Reinicia Vaio Agent.", "Mise à jour installée ! Redémarrez Vaio Agent.", "تم تثبيت التحديث! أعد تشغيل Vaio Agent.", "আপডেট ইনস্টল হয়েছে! Vaio Agent পুনরায় চালু করুন।", "Atualização instalada! Reinicie o Vaio Agent.", "Обновление установлено! Перезапустите Vaio Agent.", "Güncelleme kuruldu! Yeni sürüm için Vaio Agent'ı yeniden başlatın."},
	{"Downloaded to: ", "已下载到：", "यहाँ डाउनलोड हुआ: ", "Descargado en: ", "Téléchargé dans : ", "تم التنزيل إلى: ", "ডাউনলোড হয়েছে: ", "Baixado em: ", "Загружено в: ", "İndirildi: "},
	{"Update check failed: ", "检查更新失败：", "अपडेट जांच विफल: ", "Error al buscar actualizaciones: ", "Échec de la vérification : ", "فشل التحقق من التحديثات: ", "আপডেট যাচাই ব্যর্থ: ", "Falha ao verificar atualizações: ", "Ошибка проверки обновлений: ", "Güncelleme kontrolü başarısız: "},
	{"Key saved locally (~/.config/vaio-agent/api_key, 0600). Enter a new key to replace it.", "密钥已本地保存 (~/.config/vaio-agent/api_key, 0600)。输入新密钥可替换。", "कुंजी स्थानीय रूप से सहेजी गई (~/.config/vaio-agent/api_key, 0600)। बदलने के लिए नई कुंजी दर्ज करें।", "Clave guardada localmente (~/.config/vaio-agent/api_key, 0600). Introduce una nueva para reemplazarla.", "Clé enregistrée localement (~/.config/vaio-agent/api_key, 0600). Saisissez-en une nouvelle pour la remplacer.", "تم حفظ المفتاح محلياً (~/.config/vaio-agent/api_key, 0600). أدخل مفتاحاً جديداً للاستبدال.", "কী লোকালি সংরক্ষিত (~/.config/vaio-agent/api_key, 0600)। বদলাতে নতুন কী দিন।", "Chave salva localmente (~/.config/vaio-agent/api_key, 0600). Digite uma nova para substituir.", "Ключ сохранён локально (~/.config/vaio-agent/api_key, 0600). Введите новый для замены.", "Anahtar yerelde kaydedildi (~/.config/vaio-agent/api_key, 0600). Değiştirmek için yenisini gir."},
	{"Open in File Manager", "在文件管理器中打开", "फ़ाइल प्रबंधक में खोलें", "Abrir en el gestor de archivos", "Ouvrir dans le gestionnaire de fichiers", "فتح في مدير الملفات", "ফাইল ম্যানেজারে খুলুন", "Abrir no gerenciador de arquivos", "Открыть в файловом менеджере", "Dosya Yöneticisi'nde aç"},
	{"Write a task or type / for commands", "输入任务或输入 / 查看命令", "कार्य लिखें या कमांड के लिए / टाइप करें", "Escribe una tarea o / para comandos", "Écrivez une tâche ou / pour les commandes", "اكتب مهمة أو / للأوامر", "কাজ লিখুন বা কমান্ডের জন্য / চাপুন", "Escreva uma tarefa ou / para comandos", "Введите задачу или / для команд", "Bir görev yaz veya komutlar için / kullan"},
	{"Updating and restarting Vaio Agent…", "正在更新并重启 Vaio Agent…", "Vaio Agent अपडेट और पुनः प्रारंभ हो रहा है…", "Actualizando y reiniciando Vaio Agent…", "Mise à jour et redémarrage de Vaio Agent…", "جارٍ تحديث وإعادة تشغيل Vaio Agent…", "Vaio Agent আপডেট ও রিস্টার্ট হচ্ছে…", "Atualizando e reiniciando o Vaio Agent…", "Обновление и перезапуск Vaio Agent…", "Vaio Agent güncelleniyor ve yeniden başlatılıyor…"},
	{"Gemini API Key (Google AI Studio)", "Gemini API 密钥 (Google AI Studio)", "Gemini API कुंजी (Google AI Studio)", "Clave API de Gemini (Google AI Studio)", "Clé API Gemini (Google AI Studio)", "مفتاح Gemini API (Google AI Studio)", "Gemini API কী (Google AI Studio)", "Chave API do Gemini (Google AI Studio)", "API-ключ Gemini (Google AI Studio)", "Gemini API Anahtarı (Google AI Studio)"},
	{"Gemini API key", "Gemini API 密钥", "Gemini API कुंजी", "Clave API de Gemini", "Clé API Gemini", "مفتاح Gemini API", "Gemini API কী", "Chave API do Gemini", "API-ключ Gemini", "Gemini API anahtarı"},
	{"Fetch Gemini models", "获取 Gemini 模型", "Gemini मॉडल लाएँ", "Obtener modelos Gemini", "Charger les modèles Gemini", "جلب نماذج Gemini", "Gemini মডেল আনুন", "Buscar modelos Gemini", "Загрузить модели Gemini", "Gemini modellerini çek"},
	{"Fetching Gemini models…", "正在获取 Gemini 模型…", "Gemini मॉडल लोड हो रहे हैं…", "Cargando modelos Gemini…", "Chargement des modèles Gemini…", "جارٍ جلب نماذج Gemini…", "Gemini মডেল লোড হচ্ছে…", "Buscando modelos Gemini…", "Загрузка моделей Gemini…", "Gemini modelleri çekiliyor…"},
	{"Gemini key saved", "Gemini 密钥已保存", "Gemini कुंजी सहेजी गई", "Clave de Gemini guardada", "Clé Gemini enregistrée", "تم حفظ مفتاح Gemini", "Gemini কী সংরক্ষিত", "Chave Gemini salva", "Ключ Gemini сохранён", "Gemini anahtarı kaydedildi"},
	{"Gemini key removed", "Gemini 密钥已移除", "Gemini कुंजी हटाई गई", "Clave de Gemini eliminada", "Clé Gemini supprimée", "تمت إزالة مفتاح Gemini", "Gemini কী সরানো হয়েছে", "Chave Gemini removida", "Ключ Gemini удалён", "Gemini anahtarı kaldırıldı"},
	{"Gemini models loaded: %d", "已加载 Gemini 模型：%d", "Gemini मॉडल लोड हुए: %d", "Modelos Gemini cargados: %d", "Modèles Gemini chargés : %d", "تم تحميل نماذج Gemini: %d", "Gemini মডেল লোড হয়েছে: %d", "Modelos Gemini carregados: %d", "Загружено моделей Gemini: %d", "Gemini modelleri yüklendi: %d"},
	{"Fetch Free Models", "获取免费模型", "मुफ़्त मॉडल लाएँ", "Obtener modelos gratis", "Charger modèles gratuits", "جلب النماذج المجانية", "ফ্রি মডেল আনুন", "Buscar modelos grátis", "Загрузить бесплатные", "Ücretsiz modelleri çek"},
	{"Free models loaded: %d", "已加载免费模型：%d", "मुफ़्त मॉडल लोड हुए: %d", "Modelos gratis cargados: %d", "Modèles gratuits chargés : %d", "تم تحميل النماذج المجانية: %d", "ফ্রি মডেল লোড হয়েছে: %d", "Modelos grátis carregados: %d", "Загружено бесплатных: %d", "Ücretsiz modeller yüklendi: %d"},
	{"Synthetic Go • API Key", "Synthetic Go • API 密钥", "Synthetic Go • API कुंजी", "Synthetic Go • Clave API", "Synthetic Go • Clé API", "Synthetic Go • مفتاح API", "Synthetic Go • API কী", "Synthetic Go • Chave API", "Synthetic Go • API-ключ", "Synthetic Go • API Anahtarı"},
	{"Synthetic API key", "Synthetic API 密钥", "Synthetic API कुंजी", "Clave API de Synthetic", "Clé API Synthetic", "مفتاح Synthetic API", "Synthetic API কী", "Chave API do Synthetic", "API-ключ Synthetic", "Synthetic API anahtarı"},
	{"Fetch Synthetic models", "获取 Synthetic 模型", "Synthetic मॉडल लाएँ", "Obtener modelos Synthetic", "Charger modèles Synthetic", "جلب نماذج Synthetic", "Synthetic মডেল আনুন", "Buscar modelos Synthetic", "Загрузить Synthetic", "Synthetic modellerini çek"},
	{"Synthetic key saved", "Synthetic 密钥已保存", "Synthetic कुंजी सहेजी गई", "Clave de Synthetic guardada", "Clé Synthetic enregistrée", "تم حفظ مفتاح Synthetic", "Synthetic কী সংরক্ষিত", "Chave Synthetic salva", "Ключ Synthetic сохранён", "Synthetic anahtarı kaydedildi"},
	{"Synthetic key removed", "Synthetic 密钥已移除", "Synthetic कुंजी हटाई गई", "Clave de Synthetic eliminada", "Clé Synthetic supprimée", "تمت إزالة مفتاح Synthetic", "Synthetic কী সরানো হয়েছে", "Chave Synthetic removida", "Ключ Synthetic удалён", "Synthetic anahtarı kaldırıldı"},
}
