package com.tayfuntuna.vaioagent;

import android.content.Context;
import android.content.SharedPreferences;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.UUID;

public final class VaioState {
    public static final String APP_VERSION = "1.5.1";
    public static final String API_BASE = "https://opencode.ai/zen/go/v1";
    public static final String SYNTHETIC_OPENAI_BASE = "https://api.synthetic.new/openai/v1";
    public static final String SYNTHETIC_MODELS_API = "https://api.synthetic.new/openai/v1/models";
    public static final String OPENCODE_ZEN_MODELS_API = "https://opencode.ai/zen/v1/models";
    public static final String OPENCODE_FREE_BASE = "https://opencode.ai/inference/openai/v1";
    public static final int DEFAULT_MAX_STEPS = 100;

    public static final String[] AGENTS = {"General Assistant", "Code Expert", "Analyst", "Planner"};
    public static final String[] AGENT_DESCS = {"All tasks", "Code and tests", "Project review", "Plan only"};
    public static final String[] TOOLS = {"list_dir", "read_file", "write_file", "run_shell"};
    public static final String[] TOOL_DESCS = {"List folder entries", "Read UTF-8 file", "Write UTF-8 file", "Run shell command"};
    public static final String[] PRESET_TITLES = {"Inspect project", "Debug issue", "Write code"};
    public static final String[] PRESET_PROMPTS = {
        "Inspect the project structure and summarize the key files.",
        "Run the tests and identify the root cause of any failure.",
        "Write a simple function that adds two numbers in Go."
    };

    public static final class UiMsg {
        public String user = "";
        public String agent = AGENTS[0];
        public String provider = "";
        public String reply = "";
        public List<String> calls = new ArrayList<>();
        public boolean err = false;

        public JSONObject toJson() throws Exception {
            JSONObject o = new JSONObject();
            o.put("user", user);
            o.put("agent", agent);
            if (provider != null && !provider.isEmpty()) o.put("provider", provider);
            o.put("reply", reply);
            o.put("err", err);
            JSONArray ca = new JSONArray();
            for (String c : calls) ca.put(c);
            o.put("calls", ca);
            return o;
        }

        public static UiMsg fromJson(JSONObject o) {
            UiMsg m = new UiMsg();
            m.user = o.optString("user", "");
            m.agent = o.optString("agent", AGENTS[0]);
            m.provider = o.optString("provider", "");
            m.reply = o.optString("reply", "");
            m.err = o.optBoolean("err", false);
            JSONArray ca = o.optJSONArray("calls");
            if (ca != null) {
                for (int i = 0; i < ca.length(); i++) m.calls.add(ca.optString(i, ""));
            }
            return m;
        }
    }

    public static final class Session {
        public String sid = newSid();
        public String name = "New session";
        public List<UiMsg> log = new ArrayList<>();
        public JSONArray history = new JSONArray();
        public int steps = 0;
        public String draft = "";
        public int agent = 0;
        public int model = 1; // deepseek-v4.1-flash

        public static String newSid() {
            return UUID.randomUUID().toString().replace("-", "").substring(0, 16);
        }

        public JSONObject toJson() throws Exception {
            JSONObject o = new JSONObject();
            o.put("sid", sid);
            o.put("name", name);
            o.put("steps", steps);
            o.put("draft", draft);
            o.put("agent", agent);
            o.put("model", model);
            JSONArray la = new JSONArray();
            for (UiMsg m : log) la.put(m.toJson());
            o.put("log", la);
            o.put("history", history != null ? history : new JSONArray());
            return o;
        }

        public static Session fromJson(JSONObject o, int modelCount) {
            Session s = new Session();
            s.sid = o.optString("sid", newSid());
            s.name = o.optString("name", "New session");
            if (s.name.isEmpty()) s.name = "New session";
            s.steps = o.optInt("steps", 0);
            s.draft = o.optString("draft", "");
            s.agent = Math.max(0, Math.min(AGENTS.length - 1, o.optInt("agent", 0)));
            s.model = Math.max(0, Math.min(Math.max(0, modelCount - 1), o.optInt("model", 1)));
            JSONArray la = o.optJSONArray("log");
            if (la != null) {
                for (int i = 0; i < la.length(); i++) {
                    JSONObject mo = la.optJSONObject(i);
                    if (mo != null) s.log.add(UiMsg.fromJson(mo));
                }
            }
            JSONArray ha = o.optJSONArray("history");
            s.history = ha != null ? ha : new JSONArray();
            return s;
        }
    }

    public static final class Job {
        public String text = "";
        public String time = "09:00";
    }

    public static final class Skill {
        public String name = "";
        public String description = "";
        public String prompt = "";
        public boolean builtin = false;

        public Skill(String name, String description, String prompt, boolean builtin) {
            this.name = name;
            this.description = description;
            this.prompt = prompt;
            this.builtin = builtin;
        }
    }

    private final List<Skill> userSkills = new ArrayList<>();

    public static String normalizeSkillName(String name) {
        if (name == null) return "";
        String s = name.trim();
        while (s.startsWith("/")) s = s.substring(1);
        s = s.replaceAll("\\s+", "-").toLowerCase(java.util.Locale.ROOT);
        return s;
    }

    public List<Skill> allSkills() {
        List<Skill> out = new ArrayList<>();
        out.add(new Skill("goal", "Thorough mode — do not stop until the goal is fully achieved and verified",
            "GOAL MODE: Be extra thorough and do not stop until the entire goal is completely achieved and verified. Check edge cases, test your changes, and report the final verified result clearly.", true));
        out.add(new Skill("learn", "Teach Vaio a new /skill (usage: /learn name instructions)", "", true));
        out.add(new Skill("skills", "List all built-in and learned skills", "", true));
        out.add(new Skill("model", "Switch model", "", true));
        out.add(new Skill("clear", "Clear current session", "", true));
        out.add(new Skill("save", "Export session to Markdown/JSON", "", true));
        out.add(new Skill("auto", "Full access mode info", "", true));
        out.add(new Skill("exit", "Close tab", "", true));
        synchronized (userSkills) {
            out.addAll(userSkills);
        }
        return out;
    }

    public List<Skill> filterSkills(String prefix) {
        String p = normalizeSkillName(prefix);
        List<Skill> all = allSkills();
        if (p.isEmpty()) return all;
        List<Skill> out = new ArrayList<>();
        for (Skill s : all) {
            if (s.name.contains(p) || s.description.toLowerCase(java.util.Locale.ROOT).contains(p)) {
                out.add(s);
            }
        }
        return out;
    }

    public Skill saveSkill(String name, String desc, String prompt) {
        String n = normalizeSkillName(name);
        if (n.isEmpty() || prompt == null || prompt.trim().isEmpty()) return null;
        String pr = prompt.trim();
        String ds = (desc == null || desc.trim().isEmpty()) ? pr : desc.trim();
        if (ds.length() > 64) ds = ds.substring(0, 64) + "…";
        Skill sk = new Skill(n, ds, pr, false);
        synchronized (userSkills) {
            boolean replaced = false;
            for (int i = 0; i < userSkills.size(); i++) {
                if (userSkills.get(i).name.equals(n)) {
                    userSkills.set(i, sk);
                    replaced = true;
                    break;
                }
            }
            if (!replaced) userSkills.add(sk);
            saveSkills();
        }
        return sk;
    }

    public List<Skill> userSkillsList() {
        synchronized (userSkills) {
            return new ArrayList<>(userSkills);
        }
    }

    public boolean deleteSkill(String name) {
        String n = normalizeSkillName(name);
        synchronized (userSkills) {
            for (int i = 0; i < userSkills.size(); i++) {
                if (userSkills.get(i).name.equals(n)) {
                    userSkills.remove(i);
                    saveSkills();
                    return true;
                }
            }
        }
        return false;
    }

    public String renameSkill(String oldName, String newName) {
        String oldN = normalizeSkillName(oldName);
        String newN = normalizeSkillName(newName);
        if (oldN.isEmpty() || newN.isEmpty()) return "Name is required";
        for (String b : new String[]{"goal", "learn", "skills", "model", "clear", "save", "auto", "exit"}) {
            if (b.equals(newN)) return "/" + newN + " is a built-in command";
        }
        synchronized (userSkills) {
            int idx = -1;
            for (int i = 0; i < userSkills.size(); i++) {
                if (userSkills.get(i).name.equals(oldN)) idx = i;
                else if (userSkills.get(i).name.equals(newN)) return "/" + newN + " already exists";
            }
            if (idx < 0) return "Skill not found";
            userSkills.get(idx).name = newN;
            saveSkills();
            return null;
        }
    }

    public String expandSkillInput(String input) {
        if (input == null) return null;
        String trimmed = input.trim();
        if (!trimmed.startsWith("/")) return null;
        int sp = trimmed.indexOf(' ');
        String first = sp >= 0 ? trimmed.substring(0, sp) : trimmed;
        String rest = sp >= 0 ? trimmed.substring(sp + 1).trim() : "";
        String n = normalizeSkillName(first);
        for (Skill s : allSkills()) {
            if (s.name.equals(n) && s.prompt != null && !s.prompt.isEmpty()) {
                return rest.isEmpty() ? s.prompt : (s.prompt + "\n\nUser request:\n" + rest);
            }
        }
        return null;
    }

    public String formatSkillsSummary() {
        StringBuilder sb = new StringBuilder("Available skills & commands:\n");
        for (Skill s : allSkills()) {
            sb.append("- /").append(s.name).append(s.builtin ? "" : " [learned]")
              .append(" — ").append(s.description).append('\n');
        }
        sb.append("\nTip: Tell Vaio naturally (\"bu işlemi /örnek olarak öğren\") or use /learn <name> <instructions>.");
        return sb.toString();
    }

    private void loadSkills() {
        File f = new File(ctx.getFilesDir(), "skills.json");
        if (!f.exists()) return;
        try (FileInputStream fis = new FileInputStream(f)) {
            byte[] buf = new byte[(int) Math.min(f.length(), 512 * 1024)];
            int r = fis.read(buf);
            if (r <= 0) return;
            JSONArray arr = new JSONArray(new String(buf, 0, r, StandardCharsets.UTF_8));
            synchronized (userSkills) {
                userSkills.clear();
                for (int i = 0; i < arr.length(); i++) {
                    JSONObject o = arr.optJSONObject(i);
                    if (o == null) continue;
                    String n = normalizeSkillName(o.optString("name", ""));
                    String p = o.optString("prompt", "").trim();
                    String d = o.optString("description", p).trim();
                    if (!n.isEmpty() && !p.isEmpty()) {
                        userSkills.add(new Skill(n, d, p, false));
                    }
                }
            }
        } catch (Exception ignored) {}
    }

    private void saveSkills() {
        try {
            JSONArray arr = new JSONArray();
            for (Skill s : userSkills) {
                JSONObject o = new JSONObject();
                o.put("name", s.name);
                o.put("description", s.description);
                o.put("prompt", s.prompt);
                arr.put(o);
            }
            File f = new File(ctx.getFilesDir(), "skills.json");
            try (FileOutputStream fos = new FileOutputStream(f)) {
                fos.write(arr.toString(2).getBytes(StandardCharsets.UTF_8));
            }
        } catch (Exception ignored) {}
    }

    private final Context ctx;
    public final List<Session> items = new ArrayList<>();
    public final List<Integer> tabs = new ArrayList<>();
    public int active = 0;

    public final List<String> models = new ArrayList<>();
    public final List<String> modelIds = new ArrayList<>();
    public final Set<String> disabledTools = new HashSet<>();
    public final List<Job> jobs = new ArrayList<>();

    public String apiKey = "";
    public String syntheticApiKey = "";
    public String memory = "";
    public String cwd;
    public int zoom = 100;
    public int maxSteps = DEFAULT_MAX_STEPS;
    public boolean sidebarOpen = true;
    public boolean focusMode = false;
    public volatile boolean working = false;

    public VaioState(Context context) {
        this.ctx = context.getApplicationContext();
        models.add("Kimi K3");
        models.add("DeepSeek V4.1 Flash");
        models.add("GLM 5.3");
        models.add("Qwen 3.8 Max");

        modelIds.add("kimi-k3");
        modelIds.add("deepseek-v4.1-flash");
        modelIds.add("glm-5.3");
        modelIds.add("qwen3.8-max");

        File ws = new File(ctx.getFilesDir(), "workspace");
        if (!ws.exists()) ws.mkdirs();
        this.cwd = ws.getAbsolutePath();

        loadPrefs();
        loadSkills();
        loadSessions();
        if (items.isEmpty()) {
            Session s = new Session();
            items.add(s);
            tabs.add(0);
            active = 0;
        }
    }

    public boolean isReady() {
        return apiKey != null && !apiKey.trim().isEmpty();
    }

    public boolean isSyntheticReady() {
        return syntheticApiKey != null && !syntheticApiKey.trim().isEmpty();
    }

    public static boolean isSyntheticModel(String id) {
        if (id == null) return false;
        String l = id.trim().toLowerCase();
        return l.startsWith("syn:") || l.startsWith("synthetic/");
    }

    public static String modelProviderLabel(String id) {
        if (isSyntheticModel(id)) return "Synthetic";
        if (AgentEngine.isFreeOpenCodeModel(id)) return "OpenCode Free";
        return "OpenCode Go";
    }

    public String activeModelId() {
        Session c = current();
        if (c.model >= 0 && c.model < modelIds.size()) return modelIds.get(c.model);
        return "";
    }

    public String activeProviderName() {
        return modelProviderLabel(activeModelId());
    }

    public boolean activeProviderReady() {
        String id = activeModelId();
        if (isSyntheticModel(id)) return isSyntheticReady();
        if (AgentEngine.isFreeOpenCodeModel(id)) return true;
        return isReady();
    }

    public boolean anyProviderReady() {
        return isReady() || isSyntheticReady();
    }

    public void addDefaultSyntheticModels() {
        List<String[]> defs = new ArrayList<>();
        defs.add(new String[]{"syn:large:text", "Synthetic Large Text"});
        defs.add(new String[]{"syn:small:text", "Synthetic Small Text"});
        defs.add(new String[]{"syn:large:vision", "Synthetic Large Vision"});
        defs.add(new String[]{"syn:small:vision", "Synthetic Small Vision"});
        mergeModels(defs);
    }

    public int mergeModels(List<String[]> pairs) {
        if (pairs == null) return 0;
        int added = 0;
        for (String[] p : pairs) {
            if (p == null || p.length < 2 || p[0] == null || p[0].trim().isEmpty()) continue;
            String id = p[0].trim();
            String name = (p[1] == null || p[1].trim().isEmpty()) ? id : p[1].trim();
            boolean found = false;
            for (int i = 0; i < modelIds.size(); i++) {
                if (modelIds.get(i).equalsIgnoreCase(id)) {
                    models.set(i, name);
                    found = true;
                    break;
                }
            }
            if (!found) {
                models.add(name);
                modelIds.add(id);
                added++;
            }
        }
        return added;
    }

    public Session current() {
        if (items.isEmpty()) {
            Session s = new Session();
            items.add(s);
            tabs.clear();
            tabs.add(0);
            active = 0;
        }
        if (active < 0 || active >= items.size()) active = 0;
        return items.get(active);
    }

    public int ensureModel(String id) {
        if (id == null) return 1;
        id = id.trim();
        if (id.isEmpty()) return 1;
        for (int i = 0; i < modelIds.size(); i++) {
            if (modelIds.get(i).equalsIgnoreCase(id)) return i;
        }
        models.add(id);
        modelIds.add(id);
        return modelIds.size() - 1;
    }

    public void fresh() {
        int m = current().model;
        Session s = new Session();
        s.model = m;
        items.add(s);
        int idx = items.size() - 1;
        tabs.add(idx);
        active = idx;
    }

    public void selectTab(int idx) {
        if (idx < 0 || idx >= items.size()) return;
        active = idx;
        if (!tabs.contains(idx)) tabs.add(idx);
    }

    public void closeTab(int idx) {
        tabs.remove(Integer.valueOf(idx));
        if (tabs.isEmpty()) {
            fresh();
            return;
        }
        if (active == idx) {
            active = tabs.get(tabs.size() - 1);
        }
    }

    public void clearSession(int idx) {
        if (idx < 0 || idx >= items.size()) return;
        Session s = items.get(idx);
        s.sid = Session.newSid();
        s.name = "New session";
        s.log.clear();
        s.history = new JSONArray();
        s.steps = 0;
    }

    public void deleteSession(int idx) {
        if (idx < 0 || idx >= items.size()) return;
        items.remove(idx);
        List<Integer> nextTabs = new ArrayList<>();
        for (int t : tabs) {
            if (t == idx) continue;
            nextTabs.add(t > idx ? t - 1 : t);
        }
        tabs.clear();
        tabs.addAll(nextTabs);
        if (items.isEmpty()) {
            items.add(new Session());
            tabs.add(0);
            active = 0;
            return;
        }
        if (active == idx) {
            active = tabs.isEmpty() ? 0 : tabs.get(0);
        } else if (active > idx) {
            active--;
        }
        if (!tabs.contains(active)) tabs.add(active);
    }

    public List<Integer> filterSessions(String query) {
        String q = query == null ? "" : query.trim().toLowerCase();
        List<Integer> out = new ArrayList<>();
        for (int i = items.size() - 1; i >= 0; i--) {
            Session s = items.get(i);
            if (s.log.isEmpty()) continue;
            if (q.isEmpty() || s.name.toLowerCase().contains(q)) {
                out.add(i);
            }
        }
        return out;
    }

    public void toggleTool(String name) {
        if (disabledTools.contains(name)) disabledTools.remove(name);
        else disabledTools.add(name);
    }

    public int setZoom(int z) {
        zoom = Math.max(75, Math.min(175, z));
        return zoom;
    }

    public float fontScale() {
        return zoom / 100f;
    }

    public String exportMarkdown(int idx) {
        if (idx < 0 || idx >= items.size()) return "";
        StringBuilder sb = new StringBuilder();
        for (UiMsg m : items.get(idx).log) {
            sb.append("## You\n\n").append(m.user).append("\n\n## Vaio\n\n");
            if (!m.calls.isEmpty()) {
                sb.append("_Tools: ");
                for (int i = 0; i < m.calls.size(); i++) {
                    if (i > 0) sb.append(" → ");
                    sb.append(m.calls.get(i));
                }
                sb.append("_\n\n");
            }
            sb.append(m.reply).append("\n\n");
        }
        return sb.toString();
    }

    public String exportJson(int idx) {
        if (idx < 0 || idx >= items.size()) return "[]";
        try {
            JSONArray arr = new JSONArray();
            for (UiMsg m : items.get(idx).log) arr.put(m.toJson());
            return arr.toString(2);
        } catch (Exception e) {
            return "[]";
        }
    }

    public static String titleFromPrompt(String p) {
        if (p == null) return "New session";
        p = p.replace('\n', ' ').trim();
        if (p.isEmpty()) return "New session";
        return p.length() > 42 ? p.substring(0, 42) : p;
    }

    private SharedPreferences sp() {
        return ctx.getSharedPreferences("vaio_agent_prefs", Context.MODE_PRIVATE);
    }

    public void saveKey(String k) {
        apiKey = k == null ? "" : k.trim();
        sp().edit().putString("api_key", apiKey).apply();
    }

    public void saveSyntheticKey(String k) {
        syntheticApiKey = k == null ? "" : k.trim();
        sp().edit().putString("synthetic_api_key", syntheticApiKey).apply();
    }

    public void loadPrefs() {
        SharedPreferences p = sp();
        apiKey = p.getString("api_key", "");
        syntheticApiKey = p.getString("synthetic_api_key", "");
        if (isSyntheticReady()) addDefaultSyntheticModels();
        zoom = Math.max(75, Math.min(175, p.getInt("zoom", 100)));
        maxSteps = Math.max(10, Math.min(200, p.getInt("max_steps", DEFAULT_MAX_STEPS)));
        sidebarOpen = p.getBoolean("sidebar", true);
        memory = p.getString("memory", "");
        String savedCwd = p.getString("cwd", "");
        if (!savedCwd.isEmpty() && new File(savedCwd).isDirectory()) {
            cwd = savedCwd;
        }
        I18n.setLang(p.getString("lang", "en"));
        String customModel = p.getString("model", "");
        if (!customModel.isEmpty()) ensureModel(customModel);

        disabledTools.clear();
        String disJson = p.getString("disabled_tools", "[]");
        try {
            JSONArray da = new JSONArray(disJson);
            for (int i = 0; i < da.length(); i++) disabledTools.add(da.optString(i, ""));
        } catch (Exception ignored) {}

        jobs.clear();
        String jobsJson = p.getString("jobs", "[]");
        try {
            JSONArray ja = new JSONArray(jobsJson);
            for (int i = 0; i < ja.length(); i++) {
                JSONObject jo = ja.optJSONObject(i);
                if (jo != null) {
                    Job j = new Job();
                    j.text = jo.optString("text", "");
                    j.time = jo.optString("time", "09:00");
                    if (!j.text.isEmpty()) jobs.add(j);
                }
            }
        } catch (Exception ignored) {}
    }

    public void savePrefs() {
        JSONArray da = new JSONArray();
        for (String d : disabledTools) da.put(d);
        JSONArray ja = new JSONArray();
        for (Job j : jobs) {
            try {
                JSONObject jo = new JSONObject();
                jo.put("text", j.text);
                jo.put("time", j.time);
                ja.put(jo);
            } catch (Exception ignored) {}
        }
        String curMod = "";
        Session cur = items.isEmpty() ? null : current();
        if (cur != null && cur.model >= 0 && cur.model < modelIds.size()) {
            curMod = modelIds.get(cur.model);
        }
        sp().edit()
            .putInt("zoom", zoom)
            .putInt("max_steps", maxSteps)
            .putBoolean("sidebar", sidebarOpen)
            .putString("memory", memory)
            .putString("cwd", cwd)
            .putString("lang", I18n.getLang())
            .putString("model", curMod)
            .putString("disabled_tools", da.toString())
            .putString("jobs", ja.toString())
            .apply();
    }

    public void saveSessions() {
        try {
            JSONObject root = new JSONObject();
            JSONArray ia = new JSONArray();
            for (Session s : items) ia.put(s.toJson());
            JSONArray ta = new JSONArray();
            for (int t : tabs) ta.put(t);
            root.put("items", ia);
            root.put("tabs", ta);
            root.put("active", active);

            File f = new File(ctx.getFilesDir(), "sessions.json");
            File tmp = new File(ctx.getFilesDir(), "sessions.json.tmp");
            try (FileOutputStream fos = new FileOutputStream(tmp)) {
                fos.write(root.toString().getBytes(StandardCharsets.UTF_8));
            }
            if (f.exists()) f.delete();
            tmp.renameTo(f);
        } catch (Exception ignored) {}
    }

    public void loadSessions() {
        File f = new File(ctx.getFilesDir(), "sessions.json");
        if (!f.exists()) return;
        try (FileInputStream fis = new FileInputStream(f)) {
            byte[] buf = new byte[(int) Math.min(f.length(), 4 * 1024 * 1024)];
            int read = fis.read(buf);
            if (read <= 0) return;
            JSONObject root = new JSONObject(new String(buf, 0, read, StandardCharsets.UTF_8));
            JSONArray ia = root.optJSONArray("items");
            if (ia == null || ia.length() == 0) return;
            items.clear();
            for (int i = 0; i < ia.length(); i++) {
                JSONObject so = ia.optJSONObject(i);
                if (so != null) items.add(Session.fromJson(so, modelIds.size()));
            }
            tabs.clear();
            JSONArray ta = root.optJSONArray("tabs");
            if (ta != null) {
                for (int i = 0; i < ta.length(); i++) {
                    int idx = ta.optInt(i, -1);
                    if (idx >= 0 && idx < items.size() && !tabs.contains(idx)) tabs.add(idx);
                }
            }
            if (tabs.isEmpty()) tabs.add(0);
            int act = root.optInt("active", tabs.get(0));
            active = (act >= 0 && act < items.size()) ? act : tabs.get(0);
            if (!tabs.contains(active)) tabs.add(active);
        } catch (Exception ignored) {}
    }
}
