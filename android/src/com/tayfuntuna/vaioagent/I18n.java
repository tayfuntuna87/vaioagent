package com.tayfuntuna.vaioagent;

import java.util.HashMap;
import java.util.Map;

public final class I18n {
    public static final String[] LANG_CODES = {"en", "zh", "hi", "es", "fr", "ar", "bn", "pt", "ru", "tr"};
    public static final String[] LANG_NAMES = {"English", "中文", "हिन्दी", "Español", "Français", "العربية", "বাংলা", "Português", "Русский", "Türkçe"};
    public static final String[] LANG_AI    = {"English", "Simplified Chinese", "Hindi", "Spanish", "French", "Arabic", "Bengali", "Portuguese", "Russian", "Turkish"};

    private static String curLang = "en";
    private static Map<String, Map<String, String>> table;

    public static String getLang() { return curLang; }

    public static boolean isRtl() { return "ar".equals(curLang); }

    public static int langIndex(String code) {
        for (int i = 0; i < LANG_CODES.length; i++) {
            if (LANG_CODES[i].equals(code)) return i;
        }
        return 0;
    }

    public static void setLang(String code) {
        for (String c : LANG_CODES) {
            if (c.equals(code)) {
                curLang = code;
                return;
            }
        }
    }

    public static String langAIName() {
        return LANG_AI[langIndex(curLang)];
    }

    public static String t(String key) {
        if ("en".equals(curLang)) return key;
        if (table == null) buildTable();
        Map<String, String> m = table.get(curLang);
        if (m != null) {
            String v = m.get(key);
            if (v != null && !v.isEmpty()) return v;
        }
        return key;
    }

    public static String displayName(String name) {
        return "New session".equals(name) ? t(name) : name;
    }

    private static void buildTable() {
        table = new HashMap<>();
        for (String code : LANG_CODES) {
            table.put(code, new HashMap<>());
        }
        for (String[] row : ROWS) {
            for (int i = 1; i < LANG_CODES.length && i < row.length; i++) {
                if (row[i] != null && !row[i].isEmpty()) {
                    table.get(LANG_CODES[i]).put(row[0], row[i]);
                }
            }
        }
    }

    // Columns: en, zh, hi, es, fr, ar, bn, pt, ru, tr
    private static final String[][] ROWS = {
        {"+  New session", "+  新建会话", "+  नया सत्र", "+  Nueva sesión", "+  Nouvelle session", "+  جلسة جديدة", "+  নতুন সেশন", "+  Nova sessão", "+  Новая сессия", "+  Yeni oturum"},
        {"New session", "新建会话", "नया सत्र", "Nueva sesión", "Nouvelle session", "جلسة جديدة", "নতুন সেশন", "Nova sessão", "Новая сессия", "Yeni oturum"},
        {"Search", "搜索", "खोजें", "Buscar", "Rechercher", "بحث", "অনুসন্ধান", "Pesquisar", "Поиск", "Ara"},
        {"Agents", "智能体", "एजेंट", "Agentes", "Agents", "الوكلاء", "এজেন্ট", "Agentes", "Агенты", "Ajanlar"},
        {"Tools", "工具", "टूल्स", "Herramientas", "Outils", "الأدوات", "টুলস", "Ferramentas", "Инструменты", "Araçlar"},
        {"Scheduler", "计划任务", "शेड्यूलर", "Programador", "Planificateur", "المجدول", "শিডিউলার", "Agendador", "Планировщик", "Zamanlayıcı"},
        {"Files", "文件", "फ़ाइलें", "Archivos", "Fichiers", "الملفات", "ফাইল", "Arquivos", "Файлы", "Dosyalar"},
        {"Skills", "技能", "कौशल", "Habilidades", "Compétences", "المهارات", "দক্ষতা", "Habilidades", "Навыки", "Yetenekler"},
        {"No custom skills yet", "暂无自定义技能", "अभी कोई कस्टम कौशल नहीं", "Aún no hay habilidades", "Aucune compétence personnalisée", "لا توجد مهارات مخصصة بعد", "এখনো কোনো কাস্টম দক্ষতা নেই", "Nenhuma habilidade ainda", "Пока нет пользовательских навыков", "Henüz özel yetenek yok"},
        {"Recent sessions", "最近会话", "हालिया सत्र", "Sesiones recientes", "Sessions récentes", "الجلسات الأخيرة", "সাম্প্রতিক সেশন", "Sessões recentes", "Недавние сессии", "Son oturumlar"},
        {"No sessions yet", "暂无会话", "अभी कोई सत्र नहीं", "Aún no hay sesiones", "Aucune session", "لا توجد جلسات بعد", "এখনও কোনো সেশন নেই", "Nenhuma sessão ainda", "Сессий пока нет", "Henüz oturum yok"},
        {"Settings", "设置", "सेटिंग्स", "Ajustes", "Paramètres", "الإعدادات", "সেটিংস", "Configurações", "Настройки", "Ayarlar"},
        {"Session", "会话", "सत्र", "Sesión", "Session", "الجلسة", "সেশন", "Sessão", "Сессия", "Oturum"},
        {"Key required", "需要密钥", "कुंजी आवश्यक", "Falta clave", "Clé requise", "المفتاح مطلوب", "কী প্রয়োজন", "Chave necessária", "Нужен ключ", "Anahtar gerekli"},
        {"Ready", "就绪", "तैयार", "Listo", "Prêt", "جاهز", "প্রস্তুত", "Pronto", "Готово", "Hazır"},
        {"What should we do today?", "今天做什么？", "आज क्या करें?", "¿Qué hacemos hoy?", "Que faisons-nous aujourd’hui ?", "ماذا سنفعل اليوم؟", "আজ কী করব?", "O que vamos fazer hoje?", "Чем займёмся сегодня?", "Bugün ne yapalım?"},
        {"Full access", "完全权限", "पूर्ण पहुँच", "Acceso total", "Accès complet", "وصول كامل", "সম্পূর্ণ অ্যাক্সেস", "Acesso total", "Полный доступ", "Tam yetki"},
        {"Send", "发送", "भेजें", "Enviar", "Envoyer", "إرسال", "পাঠান", "Enviar", "Отправить", "Gönder"},
        {"Model", "模型", "मॉडल", "Modelo", "Modèle", "النموذج", "মডেল", "Modelo", "Модель", "Model"},
        {"Exit Focus", "退出专注模式", "फ़ोकस से बाहर", "Salir foco", "Quitter focus", "إنهاء التركيز", "ফোকাস বন্ধ", "Sair foco", "Выйти из фокуса", "Odaktan çık"},
        {"Focus Mode", "专注模式", "फ़ोकस मोड", "Modo foco", "Mode focus", "وضع التركيز", "ফোকাস মোড", "Modo foco", "Режим фокуса", "Odak Modu"},
        {"Copy", "复制", "कॉपी", "Copiar", "Copier", "نسخ", "কপি", "Copiar", "Копировать", "Kopyala"},
        {"Edit", "编辑", "संपादित करें", "Editar", "Modifier", "تعديل", "সম্পাদনা", "Editar", "Изменить", "Düzenle"},
        {"Copied", "已复制", "कॉपी हुआ", "Copiado", "Copié", "تم النسخ", "কপি হয়েছে", "Copiado", "Скопировано", "Kopyalandı"},
        {"Write a task or type / for commands", "输入任务或输入 / 查看命令", "कार्य लिखें या कमांड के लिए / टाइप करें", "Escribe una tarea o / para comandos", "Écrivez une tâche ou / pour les commandes", "اكتب مهمة أو / للأوامر", "কাজ লিখুন বা কমান্ডের জন্য / চাপুন", "Escreva uma tarefa ou / para comandos", "Введите задачу или / для команд", "Bir görev yaz veya komutlar için / kullan"},
        {"Working…", "处理中…", "चल रहा है…", "Trabajando…", "En cours…", "جارٍ العمل…", "চলছে…", "Trabalhando…", "Выполняется…", "Çalışıyor…"},
        {"A task is already running", "已有任务正在运行", "एक कार्य पहले से चल रहा है", "Ya hay una tarea en curso", "Une tâche est déjà en cours", "هناك مهمة قيد التنفيذ", "একটি কাজ ইতিমধ্যে চলছে", "Já há uma tarefa em andamento", "Задача уже выполняется", "Bir işlem zaten çalışıyor"},
        {"Enter your OpenCode Go API key to get started.", "请输入 OpenCode Go API 密钥以开始使用。", "शुरू करने के लिए अपनी OpenCode Go API कुंजी दर्ज करें।", "Introduce tu clave API de OpenCode Go para empezar.", "Saisissez votre clé API OpenCode Go pour commencer.", "أدخل مفتاح OpenCode Go API للبدء.", "শুরু করতে আপনার OpenCode Go API কী দিন।", "Digite sua chave API do OpenCode Go para começar.", "Введите API-ключ OpenCode Go, чтобы начать.", "Başlamak için OpenCode Go API anahtarını gir."},
        {"Save key", "保存密钥", "कुंजी सहेजें", "Guardar clave", "Enregistrer", "حفظ المفتاح", "কী সংরক্ষণ", "Salvar chave", "Сохранить ключ", "Anahtarı kaydet"},
        {"Remove", "移除", "हटाएँ", "Quitar", "Supprimer", "إزالة", "সরান", "Remover", "Удалить", "Kaldır"},
        {"Save & Close", "保存并关闭", "सहेजें और बंद करें", "Guardar y cerrar", "Enregistrer et fermer", "حفظ وإغلاق", "সংরক্ষণ ও বন্ধ", "Salvar e fechar", "Сохранить и закрыть", "Kaydet ve kapat"},
        {"Close", "关闭", "बंद करें", "Cerrar", "Fermer", "إغلاق", "বন্ধ করুন", "Fechar", "Закрыть", "Kapat"},
        {"Check for Updates", "检查更新", "अपडेट जांचें", "Buscar actualizaciones", "Vérifier les mises à jour", "التحقق من التحديثات", "আপডেট খুঁজুন", "Verificar atualizações", "Проверить обновления", "Güncellemeleri kontrol et"},
        {"Updates", "更新", "अपडेट", "Actualizaciones", "Mises à jour", "التحديثات", "আপডেট", "Atualizações", "Обновления", "Güncellemeler"},
        {"Checking for updates…", "正在检查更新…", "अपडेट की जांच हो रही है…", "Buscando actualizaciones…", "Recherche de mises à jour…", "جارٍ التحقق من التحديثات…", "আপডেট খোঁজা হচ্ছে…", "Verificando atualizações…", "Проверка обновлений…", "Güncellemeler kontrol ediliyor…"},
        {"You are up to date!", "已是最新版本！", "आप नवीनतम संस्करण पर हैं!", "¡Estás actualizado!", "Vous êtes à jour !", "أنت تستخدم أحدث إصدار!", "আপনার সংস্করণ হালনাগাদ আছে!", "Você está atualizado!", "У вас последняя версия!", "Güncelsiniz!"},
        {"New version available!", "发现新版本！", "नया संस्करण उपलब्ध है!", "¡Nueva versión disponible!", "Nouvelle version disponible !", "إصدار جديد متاح!", "নতুন সংস্করণ উপলব্ধ!", "Nova versão disponível!", "Доступна новая версия!", "Yeni sürüm mevcut!"},
        {"Current version: ", "当前版本：", "वर्तमान संस्करण: ", "Versión actual: ", "Version actuelle : ", "الإصدار الحالي: ", "বর্তমান সংস্করণ: ", "Versão atual: ", "Текущая версия: ", "Mevcut sürüm: "},
        {"Latest version: ", "最新版本：", "नवीनतम संस्करण: ", "Última versión: ", "Dernière version : ", "أحدث إصدار: ", "সর্বশেষ সংস্করণ: ", "Última versão: ", "Последняя версия: ", "En son sürüm: "},
        {"Open Download Page", "打开下载页面", "डाउनलोड पेज खोलें", "Abrir página de descarga", "Ouvrir la page de téléchargement", "فتح صفحة التنزيل", "ডাউনলোড পেজ খুলুন", "Abrir página de download", "Открыть страницу загрузки", "İndirme Sayfasını Aç"},
        {"Download APK", "下载 APK", "APK डाउनलोड करें", "Descargar APK", "Télécharger APK", "تنزيل APK", "APK ডাউনলোড", "Baixar APK", "Скачать APK", "APK İndir"},
        {"Language", "语言", "भाषा", "Idioma", "Langue", "اللغة", "ভাষা", "Idioma", "Язык", "Dil"},
        {"Working folder", "工作文件夹", "कार्य फ़ोल्डर", "Carpeta de trabajo", "Dossier de travail", "مجلد العمل", "ওয়ার্কিং ফোল্ডার", "Pasta de trabalho", "Рабочая папка", "Çalışma klasörü"},
        {"Memory / Local Note (system prompt)", "记忆 / 本地备注（系统提示）", "मेमोरी / स्थानीय नोट (सिस्टम प्रॉम्प्ट)", "Memoria / nota local (prompt del sistema)", "Mémoire / note locale (prompt système)", "الذاكرة / ملاحظة محلية (موجّه النظام)", "মেমোরি / লোকাল নোট (সিস্টেম প্রম্পট)", "Memória / nota local (prompt do sistema)", "Память / локальная заметка (системный промпт)", "Hafıza / yerel not (sistem istemi)"},
        {"Inspect project", "检查项目", "प्रोजेक्ट जांचें", "Inspeccionar proyecto", "Analyser le projet", "فحص المشروع", "প্রজেক্ট দেখুন", "Inspecionar projeto", "Анализ проекта", "Projeyi incele"},
        {"Debug issue", "调试问题", "बग ठीक करें", "Depurar error", "Déboguer", "إصلاح خطأ", "ডিবাগ করুন", "Depurar erro", "Отладка", "Hata ayıkla"},
        {"Write code", "编写代码", "कोड लिखें", "Escribir código", "Écrire du code", "كتابة كود", "কোড লিখুন", "Escrever código", "Написать код", "Kod yaz"},
        {"Inspect the project structure and summarize the key files.", "检查项目结构并总结关键文件。", "प्रोजेक्ट संरचना जांचें और मुख्य फ़ाइलों का सारांश दें।", "Inspecciona la estructura del proyecto y resume los archivos clave.", "Inspecte la structure du projet et résume les fichiers clés.", "افحص بنية المشروع ولخّص الملفات المهمة.", "প্রজেক্টের গঠন দেখে মূল ফাইলগুলো সংক্ষেপে বলুন।", "Inspecione a estrutura do projeto e resuma os arquivos principais.", "Изучи структуру проекта и опиши ключевые файлы.", "Proje yapısını incele ve önemli dosyaları özetle."},
        {"Run the tests and identify the root cause of any failure.", "运行测试并找出失败的根本原因。", "टेस्ट चलाएँ और किसी भी विफलता का मूल कारण खोजें।", "Ejecuta las pruebas e identifica la causa raíz de cualquier fallo.", "Lance les tests et identifie la cause racine de tout échec.", "شغّل الاختبارات وحدّد السبب الجذري لأي فشل.", "টেস্ট চালিয়ে যেকোনো ব্যর্থতার মূল কারণ খুঁজুন।", "Execute os testes e identifique a causa raiz de qualquer falha.", "Запусти тесты и найди первопричину любой ошибки.", "Testleri çalıştır ve hatanın kök nedenini bul."},
        {"Write a simple function that adds two numbers in Go.", "用 Go 编写一个两数相加的简单函数。", "Go में दो संख्याएँ जोड़ने वाला सरल फ़ंक्शन लिखें।", "Escribe una función simple en Go que sume dos números.", "Écris une fonction Go simple qui additionne deux nombres.", "اكتب دالة بسيطة بلغة Go لجمع رقمين.", "Go-তে দুটি সংখ্যা যোগ করার সহজ ফাংশন লিখুন।", "Escreva uma função simples em Go que some dois números.", "Напиши простую функцию на Go для сложения двух чисел.", "Go ile iki sayıyı toplayan basit bir fonksiyon yaz."},
        {"General Assistant", "通用助手", "सामान्य सहायक", "Asistente general", "Assistant général", "مساعد عام", "সাধারণ সহায়ক", "Assistente geral", "Общий ассистент", "Genel asistan"},
        {"Code Expert", "代码专家", "कोड विशेषज्ञ", "Experto en código", "Expert code", "خبير برمجة", "কোড বিশেষজ্ঞ", "Especialista em código", "Эксперт по коду", "Kod uzmanı"},
        {"Analyst", "分析师", "विश्लेषक", "Analista", "Analyste", "محلل", "বিশ্लेষক", "Analista", "Аналитик", "Analist"},
        {"Planner", "规划师", "योजनाकार", "Planificador", "Planificateur", "مخطط", "পরিকল্পক", "Planejador", "Планировщик", "Planlayıcı"},
        {"All tasks", "所有任务", "सभी कार्य", "Todas las tareas", "Toutes les tâches", "جميع المهام", "সব কাজ", "Todas as tarefas", "Все задачи", "Tüm görevler"},
        {"Code and tests", "代码与测试", "कोड और टेस्ट", "Código y pruebas", "Code et tests", "كود واختبارات", "কোড ও টেস্ট", "Código e testes", "Код и тесты", "Kod ve testler"},
        {"Project review", "项目检查", "प्रोजेक्ट समीक्षा", "Revisión del proyecto", "Revue du projet", "مراجعة المشروع", "প্রজেক্ট পর্যালোচনা", "Revisão do projeto", "Обзор проекта", "Proje inceleme"},
        {"Plan only", "仅规划", "केवल योजना", "Solo planificación", "Planification seule", "تخطيط فقط", "শুধু পরিকল্পনা", "Apenas planejamento", "Только план", "Yalnızca plan"},
        {"Rename", "重命名", "नाम बदलें", "Renombrar", "Renommer", "إعادة تسمية", "নাম পরিবর্তন", "Renomear", "Переименовать", "Yeniden adlandır"},
        {"Clear session", "清空会话", "सत्र साफ़ करें", "Limpiar sesión", "Effacer la session", "مسح الجلسة", "সেশন পরিষ্কার করুন", "Limpar sessão", "Очистить сессию", "Oturumu temizle"},
        {"Delete session", "删除会话", "सत्र हटाएँ", "Eliminar sesión", "Supprimer la session", "حذف الجلسة", "সেশন মুছুন", "Excluir sessão", "Удалить сессию", "Oturumu sil"},
        {"Export Markdown (.md)", "导出 Markdown (.md)", "Markdown निर्यात (.md)", "Exportar Markdown (.md)", "Exporter Markdown (.md)", "تصدير Markdown (.md)", "Markdown এক্সপোর্ট (.md)", "Exportar Markdown (.md)", "Экспорт Markdown (.md)", "Markdown dışa aktar (.md)"},
        {"Export JSON (.json)", "导出 JSON (.json)", "JSON निर्यात (.json)", "Exportar JSON (.json)", "Exporter JSON (.json)", "تصدير JSON (.json)", "JSON এক্সপোর্ট (.json)", "Exportar JSON (.json)", "Экспорт JSON (.json)", "JSON dışa aktar (.json)"},
        {"Share chat", "分享对话", "चैट साझा करें", "Compartir chat", "Partager le chat", "مشاركة المحادثة", "চ্যাট শেয়ার করুন", "Compartilhar chat", "Поделиться чатом", "Sohbeti paylaş"},
        {"Session details", "会话详情", "सत्र विवरण", "Detalles de sesión", "Détails de session", "تفاصيل الجلسة", "সেশন বিবরণ", "Detalhes da sessão", "Детали сессии", "Oturum ayrıntıları"},
        {"Enabled", "已启用", "चालू", "Activado", "Activé", "مفعّل", "চালু", "Ativado", "Включено", "Açık"},
        {"Disabled", "已禁用", "बंद", "Desactivado", "Désactivé", "معطّل", "বন্ধ", "Desativado", "Выключено", "Kapalı"},
        {"Add", "添加", "जोड़ें", "Añadir", "Ajouter", "إضافة", "যোগ করুন", "Adicionar", "Добавить", "Ekle"},
        {"Del", "删除", "हटाएँ", "Borrar", "Suppr.", "حذف", "মুছুন", "Excluir", "Удал.", "Sil"},
        {"Use", "使用", "उपयोग करें", "Usar", "Utiliser", "استخدام", "ব্যবহার করুন", "Usar", "Применить", "Kullan"},
        {"Settings saved", "设置已保存", "सेटिंग्स सहेजी गईं", "Ajustes guardados", "Paramètres enregistrés", "تم حفظ الإعدادات", "সেটিংস সংরক্ষিত", "Configurações salvas", "Настройки сохранены", "Ayarlar kaydedildi"},
        {"API key saved", "API 密钥已保存", "API कुंजी सहेजी गई", "Clave API guardada", "Clé API enregistrée", "تم حفظ مفتاح API", "API কী সংরক্ষিত", "Chave API salva", "API-ключ сохранён", "API anahtarı kaydedildi"},
        {"API key removed", "API 密钥已移除", "API कुंजी हटाई गई", "Clave API eliminada", "Clé API supprimée", "تمت إزالة مفتاح API", "API কী সরানো হয়েছে", "Chave API removida", "API-ключ удалён", "API anahtarı kaldırıldı"},
        {"Session cleared", "会话已清空", "सत्र साफ़ किया गया", "Sesión limpiada", "Session effacée", "تم مسح الجلسة", "সেশন পরিষ্কার করা হয়েছে", "Sessão limpa", "Сессия очищена", "Oturum temizlendi"},
        {"Session deleted", "会话已删除", "सत्र हटाया गया", "Sesión eliminada", "Session supprimée", "تم حذف الجلسة", "সেশন মুছে ফেলা হয়েছে", "Sessão excluída", "Сессия удалена", "Oturum silindi"},
        {"List folder with agent", "用智能体列出文件夹", "एजेंट से फ़ोल्डर सूचीबद्ध करें", "Listar carpeta con el agente", "Lister le dossier avec l’agent", "عرض المجلد عبر الوكيل", "এজেন্ট দিয়ে ফোল্ডার তালিকা", "Listar pasta com o agente", "Показать папку через агента", "Klasörü ajanla listele"},
        {"List the files in the current working directory.", "列出当前工作目录中的文件。", "वर्तमान कार्य निर्देशिका की फ़ाइलें सूचीबद्ध करें।", "Lista los archivos del directorio de trabajo actual.", "Liste les fichiers du dossier de travail actuel.", "اعرض الملفات في مجلد العمل الحالي.", "বর্তমান ওয়ার্কিং ডিরেক্টরির ফাইলগুলোর তালিকা দেখান।", "Liste os arquivos do diretório de trabalho atual.", "Покажи список файлов в текущей рабочей папке.", "Geçerli çalışma klasöründeki dosyaları listele."},
        {"Saved: ", "已保存：", "सहेजा गया: ", "Guardado: ", "Enregistré : ", "تم الحفظ: ", "সংরক্ষিত: ", "Salvo: ", "Сохранено: ", "Kaydedildi: "},
        {"Custom model ID…", "自定义模型 ID…", "कस्टम मॉडल ID…", "ID de modelo personalizado…", "ID de modèle personnalisé…", "معرّف نموذج مخصص…", "কাস্টম মডেল ID…", "ID de modelo personalizado…", "Свой ID модели…", "Özel model kimliği…"},
    };
}
