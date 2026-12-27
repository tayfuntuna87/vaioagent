package com.tayfuntuna.vaioagent;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

public final class UpdateChecker {
    public static final String API_URL = "https://api.github.com/repos/tayfuntuna87/vaioagent/releases/latest";
    public static final String RELEASES_URL = "https://github.com/tayfuntuna87/vaioagent/releases";

    public static final class Result {
        public String currentVersion = VaioState.APP_VERSION;
        public String latestVersion = VaioState.APP_VERSION;
        public boolean updateAvailable = false;
        public String releaseUrl = RELEASES_URL;
        public String apkUrl = "";
        public String releaseNotes = "";
        public String error = null;
    }

    public static Result check() {
        Result res = new Result();
        try {
            HttpURLConnection conn = (HttpURLConnection) new URL(API_URL).openConnection();
            conn.setRequestMethod("GET");
            conn.setConnectTimeout(15000);
            conn.setReadTimeout(15000);
            conn.setRequestProperty("Accept", "application/vnd.github+json");
            conn.setRequestProperty("User-Agent", "vaio-agent-android/" + VaioState.APP_VERSION);

            int code = conn.getResponseCode();
            if (code == 404) return res;
            if (code != 200) {
                res.error = "HTTP " + code;
                return res;
            }
            ByteArrayOutputStream baos = new ByteArrayOutputStream();
            try (InputStream is = conn.getInputStream()) {
                byte[] buf = new byte[4096];
                int r;
                while ((r = is.read(buf)) != -1) baos.write(buf, 0, r);
            }
            JSONObject rel = new JSONObject(baos.toString("UTF-8"));
            String tag = normalize(rel.optString("tag_name", VaioState.APP_VERSION));
            res.latestVersion = tag;
            String html = rel.optString("html_url", RELEASES_URL);
            if (!html.isEmpty()) res.releaseUrl = html;
            String body = rel.optString("body", "").trim();
            if (body.length() > 800) body = body.substring(0, 800) + "…";
            res.releaseNotes = body;
            res.updateAvailable = compare(res.currentVersion, res.latestVersion) < 0;

            JSONArray assets = rel.optJSONArray("assets");
            if (assets != null) {
                for (int i = 0; i < assets.length(); i++) {
                    JSONObject a = assets.optJSONObject(i);
                    if (a == null) continue;
                    String name = a.optString("name", "").toLowerCase();
                    String url = a.optString("browser_download_url", "");
                    if (name.endsWith(".apk") && url.startsWith("https://")) {
                        res.apkUrl = url;
                        break;
                    }
                }
            }
        } catch (Exception e) {
            res.error = e.getMessage() != null ? e.getMessage() : e.toString();
        }
        return res;
    }

    private static String normalize(String v) {
        if (v == null) return "0.0.0";
        v = v.trim();
        if (v.startsWith("v") || v.startsWith("V")) v = v.substring(1);
        int dash = v.indexOf('-');
        if (dash >= 0) v = v.substring(0, dash);
        return v;
    }

    private static int compare(String a, String b) {
        String[] pa = normalize(a).split("\\.");
        String[] pb = normalize(b).split("\\.");
        int n = Math.max(pa.length, pb.length);
        for (int i = 0; i < n; i++) {
            int na = i < pa.length ? parseIntSafe(pa[i]) : 0;
            int nb = i < pb.length ? parseIntSafe(pb[i]) : 0;
            if (na < nb) return -1;
            if (na > nb) return 1;
        }
        return 0;
    }

    private static int parseIntSafe(String s) {
        try { return Integer.parseInt(s); } catch (Exception e) { return 0; }
    }
}
