package com.tayfuntuna.vaioagent;

import android.graphics.Color;
import android.graphics.Typeface;
import android.text.SpannableStringBuilder;
import android.text.Spanned;
import android.text.style.BackgroundColorSpan;
import android.text.style.ForegroundColorSpan;
import android.text.style.RelativeSizeSpan;
import android.text.style.StyleSpan;
import android.text.style.TypefaceSpan;
import android.text.style.URLSpan;

public final class MarkdownFormatter {
    private static final int COL_HEADING = Color.parseColor("#EADBFF");
    private static final int COL_CODE_BG = Color.parseColor("#232032");
    private static final int COL_CODE_FG = Color.parseColor("#D8BAFF");
    private static final int COL_PRE_BG  = Color.parseColor("#090911");
    private static final int COL_PRE_FG  = Color.parseColor("#E6E3F5");
    private static final int COL_QUOTE   = Color.parseColor("#C8C4DB");
    private static final int COL_PURPLE  = Color.parseColor("#C8A4FF");

    public static CharSequence format(String src) {
        if (src == null || src.isEmpty()) return "";
        String norm = src.replace("\r\n", "\n").replace("\r", "\n");
        String[] lines = norm.split("\n", -1);
        SpannableStringBuilder out = new SpannableStringBuilder();
        boolean inFence = false;

        for (int i = 0; i < lines.length; i++) {
            String line = lines[i];
            String trimmed = line.trim();
            if (trimmed.startsWith("```")) {
                inFence = !inFence;
                continue;
            }
            if (out.length() > 0) out.append('\n');

            if (inFence) {
                int s = out.length();
                out.append("  ").append(line);
                int e = out.length();
                out.setSpan(new TypefaceSpan("monospace"), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new BackgroundColorSpan(COL_PRE_BG), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new ForegroundColorSpan(COL_PRE_FG), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new RelativeSizeSpan(0.92f), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                continue;
            }

            if (line.startsWith("### ") || line.startsWith("## ") || line.startsWith("# ")) {
                int sp = line.indexOf(' ');
                float scale = sp == 1 ? 1.22f : (sp == 2 ? 1.12f : 1.05f);
                int s = out.length();
                out.append(line.substring(sp + 1).trim());
                int e = out.length();
                out.setSpan(new StyleSpan(Typeface.BOLD), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new ForegroundColorSpan(COL_HEADING), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new RelativeSizeSpan(scale), s, e, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                continue;
            }

            if (trimmed.startsWith("> ")) {
                int bs = out.length();
                out.append("▎ ");
                out.setSpan(new ForegroundColorSpan(COL_PURPLE), bs, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                int qs = out.length();
                appendInline(out, trimmed.substring(2));
                out.setSpan(new ForegroundColorSpan(COL_QUOTE), qs, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                continue;
            }

            int lead = 0;
            while (lead < line.length() && (line.charAt(lead) == ' ' || line.charAt(lead) == '\t')) lead++;
            String rest = line.substring(lead);
            if (rest.startsWith("- ") || rest.startsWith("* ")) {
                if (lead > 0) out.append(line.substring(0, lead));
                int bs = out.length();
                out.append("• ");
                out.setSpan(new StyleSpan(Typeface.BOLD), bs, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                out.setSpan(new ForegroundColorSpan(COL_PURPLE), bs, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                appendInline(out, rest.substring(2));
                continue;
            }

            appendInline(out, line);
        }
        return out;
    }

    private static void appendInline(SpannableStringBuilder out, String s) {
        int n = s.length();
        int i = 0;
        while (i < n) {
            char c = s.charAt(i);
            if (c == '[') {
                int closeB = s.indexOf("](", i + 1);
                if (closeB > i + 1) {
                    int closeP = s.indexOf(')', closeB + 2);
                    if (closeP > closeB + 2) {
                        String label = s.substring(i + 1, closeB);
                        String url = s.substring(closeB + 2, closeP).trim();
                        if (url.startsWith("http://") || url.startsWith("https://")) {
                            int st = out.length();
                            out.append(label);
                            int en = out.length();
                            out.setSpan(new URLSpan(url), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                            out.setSpan(new ForegroundColorSpan(COL_PURPLE), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                            i = closeP + 1;
                            continue;
                        }
                    }
                }
            }
            if (s.startsWith("https://", i) || s.startsWith("http://", i)) {
                int end = i;
                while (end < n) {
                    char ch = s.charAt(end);
                    if (Character.isWhitespace(ch) || ch == '<' || ch == '>' || ch == '"' || ch == '\'' || ch == ')' || ch == ']') break;
                    end++;
                }
                String url = s.substring(i, end);
                while (url.length() > 8 && ".,;:!?".indexOf(url.charAt(url.length() - 1)) >= 0) {
                    url = url.substring(0, url.length() - 1);
                    end--;
                }
                if (url.length() > 10) {
                    int st = out.length();
                    out.append(url);
                    int en = out.length();
                    out.setSpan(new URLSpan(url), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    out.setSpan(new ForegroundColorSpan(COL_PURPLE), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    i = end;
                    continue;
                }
            }
            if (c == '`') {
                int end = s.indexOf('`', i + 1);
                if (end > i) {
                    int st = out.length();
                    out.append(' ').append(s.substring(i + 1, end)).append(' ');
                    int en = out.length();
                    out.setSpan(new TypefaceSpan("monospace"), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    out.setSpan(new BackgroundColorSpan(COL_CODE_BG), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    out.setSpan(new ForegroundColorSpan(COL_CODE_FG), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    out.setSpan(new RelativeSizeSpan(0.92f), st, en, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    i = end + 1;
                    continue;
                }
            }
            if (s.startsWith("***", i)) {
                int end = s.indexOf("***", i + 3);
                if (end > i + 3) {
                    int st = out.length();
                    out.append(s.substring(i + 3, end));
                    out.setSpan(new StyleSpan(Typeface.BOLD_ITALIC), st, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    i = end + 3;
                    continue;
                }
            }
            if (s.startsWith("**", i)) {
                int end = s.indexOf("**", i + 2);
                if (end > i + 2) {
                    int st = out.length();
                    out.append(s.substring(i + 2, end));
                    out.setSpan(new StyleSpan(Typeface.BOLD), st, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    i = end + 2;
                    continue;
                }
            }
            if (c == '*' && i + 1 < n && s.charAt(i + 1) != ' ' && s.charAt(i + 1) != '*') {
                int end = s.indexOf('*', i + 1);
                if (end > i + 1 && s.charAt(end - 1) != ' ') {
                    int st = out.length();
                    out.append(s.substring(i + 1, end));
                    out.setSpan(new StyleSpan(Typeface.ITALIC), st, out.length(), Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
                    i = end + 1;
                    continue;
                }
            }
            out.append(c);
            i++;
        }
    }
}
