package com.tayfuntuna.vaioagent;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.res.Configuration;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.os.Handler;
import android.os.Looper;
import android.database.Cursor;
import android.provider.OpenableColumns;
import android.provider.Settings;
import android.util.Base64;
import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import android.text.Editable;
import android.text.InputType;
import android.text.TextUtils;
import android.text.TextWatcher;
import android.util.DisplayMetrics;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowManager;
import android.view.inputmethod.EditorInfo;
import android.widget.EditText;
import android.widget.FrameLayout;
import android.widget.HorizontalScrollView;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.File;
import java.io.FileOutputStream;
import java.nio.charset.StandardCharsets;
import java.text.SimpleDateFormat;
import java.util.ArrayList;
import java.util.Date;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public final class MainActivity extends Activity {
    private VaioState state;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService pool = Executors.newCachedThreadPool();

    private FrameLayout rootFrame;
    private LinearLayout mainSplit;
    private LinearLayout sidebarContainer;
    private View drawerScrim;
    private boolean drawerOpen = false;

    private LinearLayout mainColumn;
    private LinearLayout navBar;
    private LinearLayout tabsRow;
    private ScrollView stageScroll;
    private LinearLayout stageContent;
    private LinearLayout inputCard;
    private EditText promptInput;
    private TextView sendBtn;
    private TextView modelChip;
    private TextView folderChip;
    private TextView attachChip;
    private LinearLayout slashPopup;
    private LinearLayout footerBar;

    private final ArrayList<String> pendingImages = new ArrayList<>();
    private final ArrayList<String> pendingDocs = new ArrayList<>();
    private final ArrayList<String> pendingNames = new ArrayList<>();
    private static final int REQ_PICK_ATTACH = 4103;

    // Responsive screen class flags (recomputed on every resize / orientation change)
    private int screenWdp = 400;
    private int screenHdp = 700;
    private boolean isTablet = false;
    private boolean isTinyWidth = false;
    private boolean isShortHeight = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        requestWindowFeature(Window.FEATURE_NO_TITLE);

        state = new VaioState(this);
        computeScreenClass();
        buildRootUi();
        renderAll();

        if (state.isSyntheticReady()) fetchSyntheticModelsAsync(true);
        fetchFreeModelsAsync(true);

        if (!state.anyProviderReady()) {
            toast(I18n.t("Enter your OpenCode Go API key to get started."));
            ui.post(this::openSettingsDialog);
        } else if (!hasStoragePermission()) {
            ui.post(this::promptStoragePermissionDialog);
        }
    }

    private static final int REQ_STORAGE_PERM = 4102;

    private boolean hasStoragePermission() {
        if (Build.VERSION.SDK_INT >= 30) {
            return Environment.isExternalStorageManager();
        }
        return checkSelfPermission(Manifest.permission.WRITE_EXTERNAL_STORAGE) == PackageManager.PERMISSION_GRANTED;
    }

    private void requestStoragePermission() {
        if (Build.VERSION.SDK_INT >= 30) {
            try {
                Intent i = new Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION);
                i.setData(Uri.parse("package:" + getPackageName()));
                startActivity(i);
            } catch (Exception e) {
                try {
                    startActivity(new Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION));
                } catch (Exception ex) {
                    toast("Open Settings → Apps → Vaio Agent → Permissions");
                }
            }
        } else {
            requestPermissions(new String[]{
                Manifest.permission.READ_EXTERNAL_STORAGE,
                Manifest.permission.WRITE_EXTERNAL_STORAGE
            }, REQ_STORAGE_PERM);
        }
    }

    private void promptStoragePermissionDialog() {
        if (hasStoragePermission()) return;
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        TextView desc = new TextView(this);
        desc.setText("To create folders and read/write files in shared storage (/sdcard), Vaio Agent needs file access permission.");
        desc.setTextColor(UiKit.COL_TEXT);
        desc.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13));
        box.addView(desc, lpMatch(0, 12));
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        TextView allowBtn = UiKit.makeButton(this, "Grant file access", true, sp(12.5f), 14, 8);
        row.addView(allowBtn);
        box.addView(row);
        AlertDialog dlg = showCardDialog("File access permission", box);
        allowBtn.setOnClickListener(v -> {
            dlg.dismiss();
            requestStoragePermission();
        });
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions, int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_STORAGE_PERM) {
            toast(hasStoragePermission() ? "File access granted" : "File access denied");
        }
    }

    @Override
    public void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        syncDraftFromInput();
        computeScreenClass();
        buildRootUi();
        renderAll();
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (state != null) {
            renderAll();
        }
    }

    @Override
    protected void onPause() {
        super.onPause();
        syncDraftFromInput();
        state.savePrefs();
        state.saveSessions();
    }

    @Override
    public boolean dispatchKeyEvent(KeyEvent event) {
        if (event.getAction() == KeyEvent.ACTION_DOWN && stageScroll != null) {
            int kc = event.getKeyCode();
            if (kc == KeyEvent.KEYCODE_PAGE_UP) {
                stageScroll.smoothScrollBy(0, -Math.max(dp(160), Math.round(stageScroll.getHeight() * 0.85f)));
                return true;
            }
            if (kc == KeyEvent.KEYCODE_PAGE_DOWN) {
                stageScroll.smoothScrollBy(0, Math.max(dp(160), Math.round(stageScroll.getHeight() * 0.85f)));
                return true;
            }
            if (event.isCtrlPressed() && kc == KeyEvent.KEYCODE_MOVE_HOME) {
                stageScroll.fullScroll(View.FOCUS_UP);
                return true;
            }
            if (event.isCtrlPressed() && kc == KeyEvent.KEYCODE_MOVE_END) {
                stageScroll.fullScroll(View.FOCUS_DOWN);
                return true;
            }
        }
        return super.dispatchKeyEvent(event);
    }

    @Override
    public void onBackPressed() {
        if (drawerOpen && !isTablet) {
            drawerOpen = false;
            updateSidebarVisibility();
            return;
        }
        if (state.focusMode) {
            state.focusMode = false;
            applyFullscreen(false);
            renderAll();
            return;
        }
        super.onBackPressed();
    }

    private void computeScreenClass() {
        DisplayMetrics dm = getResources().getDisplayMetrics();
        screenWdp = Math.round(dm.widthPixels / dm.density);
        screenHdp = Math.round(dm.heightPixels / dm.density);
        isTablet = screenWdp >= 640;
        isTinyWidth = screenWdp <= 360;
        isShortHeight = screenHdp <= 480;
    }

    private float sp(float base) {
        float compact = isTinyWidth ? 0.88f : 1.0f;
        return Math.max(9.5f, base * state.fontScale() * compact);
    }

    private int dp(float v) {
        return UiKit.dp(this, v);
    }

    private void applyFullscreen(boolean enable) {
        Window w = getWindow();
        if (enable) {
            w.addFlags(WindowManager.LayoutParams.FLAG_FULLSCREEN);
        } else {
            w.clearFlags(WindowManager.LayoutParams.FLAG_FULLSCREEN);
        }
    }

    private void buildRootUi() {
        rootFrame = new FrameLayout(this);
        rootFrame.setBackgroundColor(UiKit.COL_BG);
        rootFrame.setLayoutDirection(I18n.isRtl() ? View.LAYOUT_DIRECTION_RTL : View.LAYOUT_DIRECTION_LTR);

        mainSplit = new LinearLayout(this);
        mainSplit.setOrientation(LinearLayout.HORIZONTAL);
        rootFrame.addView(mainSplit, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        // Sidebar container (persistent on tablet, overlay drawer on phone/tiny screen)
        sidebarContainer = new LinearLayout(this);
        sidebarContainer.setOrientation(LinearLayout.VERTICAL);
        sidebarContainer.setBackgroundColor(UiKit.COL_SIDE);

        mainColumn = new LinearLayout(this);
        mainColumn.setOrientation(LinearLayout.VERTICAL);
        mainColumn.setBackgroundColor(UiKit.COL_BG);

        if (isTablet) {
            int sideW = dp(Math.min(250, Math.max(200, Math.round(230 * state.fontScale()))));
            mainSplit.addView(sidebarContainer, new LinearLayout.LayoutParams(sideW, ViewGroup.LayoutParams.MATCH_PARENT));
            mainSplit.addView(mainColumn, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.MATCH_PARENT, 1f));
        } else {
            mainSplit.addView(mainColumn, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

            drawerScrim = new View(this);
            drawerScrim.setBackgroundColor(Color.argb(165, 0, 0, 0));
            drawerScrim.setVisibility(View.GONE);
            drawerScrim.setOnClickListener(v -> {
                drawerOpen = false;
                updateSidebarVisibility();
            });
            rootFrame.addView(drawerScrim, new FrameLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

            int drawerW = Math.min(dp(260), Math.round(getResources().getDisplayMetrics().widthPixels * 0.84f));
            FrameLayout.LayoutParams dlp = new FrameLayout.LayoutParams(drawerW, ViewGroup.LayoutParams.MATCH_PARENT);
            dlp.gravity = Gravity.START;
            sidebarContainer.setVisibility(View.GONE);
            rootFrame.addView(sidebarContainer, dlp);
        }

        // Top nav bar
        navBar = new LinearLayout(this);
        navBar.setOrientation(LinearLayout.HORIZONTAL);
        navBar.setGravity(Gravity.CENTER_VERTICAL);
        navBar.setBackgroundColor(UiKit.COL_BG);
        int navPad = isTinyWidth ? dp(4) : dp(8);
        navBar.setPadding(navPad, dp(3), navPad, dp(3));
        mainColumn.addView(navBar, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, dp(isShortHeight ? 38 : 44)));
        mainColumn.addView(UiKit.makeDivider(this, true), new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1))));

        // Stage (Hero or Chat)
        stageScroll = new ScrollView(this);
        stageScroll.setFillViewport(true);
        stageScroll.setVerticalScrollBarEnabled(true);
        stageScroll.setScrollbarFadingEnabled(false);
        stageScroll.setScrollBarStyle(View.SCROLLBARS_OUTSIDE_OVERLAY);
        stageContent = new LinearLayout(this);
        stageContent.setOrientation(LinearLayout.VERTICAL);
        stageScroll.addView(stageContent, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        mainColumn.addView(stageScroll, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));

        // Input box
        inputCard = new LinearLayout(this);
        inputCard.setOrientation(LinearLayout.VERTICAL);
        inputCard.setBackground(UiKit.roundBox(this, UiKit.COL_INPUT, UiKit.COL_LINE_INPUT, 14));
        int inPad = isTinyWidth ? dp(7) : dp(10);
        inputCard.setPadding(inPad, dp(6), inPad, dp(6));

        promptInput = new EditText(this);
        promptInput.setBackgroundColor(Color.TRANSPARENT);
        promptInput.setTextColor(UiKit.COL_TEXT);
        promptInput.setHintTextColor(UiKit.COL_DIM);
        promptInput.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(14));
        promptInput.setMaxLines(isShortHeight ? 3 : 5);
        promptInput.setMinLines(1);
        promptInput.setHorizontallyScrolling(false);
        promptInput.setGravity(Gravity.TOP | Gravity.START);
        promptInput.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_MULTI_LINE | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
        promptInput.setImeOptions(EditorInfo.IME_ACTION_SEND | EditorInfo.IME_FLAG_NO_EXTRACT_UI);
        promptInput.setOnEditorActionListener((v, actionId, event) -> {
            if (actionId == EditorInfo.IME_ACTION_SEND ||
                (event != null && event.getKeyCode() == KeyEvent.KEYCODE_ENTER && !event.isShiftPressed() && event.getAction() == KeyEvent.ACTION_DOWN)) {
                submitInput();
                return true;
            }
            return false;
        });
        promptInput.addTextChangedListener(new TextWatcher() {
            @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
            @Override public void onTextChanged(CharSequence s, int start, int before, int count) {}
            @Override public void afterTextChanged(Editable s) {
                String txt = s.toString();
                state.current().draft = txt;
                updateSlashPopup(txt);
            }
        });
        inputCard.addView(promptInput, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        // Input action bar
        LinearLayout inBar = new LinearLayout(this);
        inBar.setOrientation(LinearLayout.HORIZONTAL);
        inBar.setGravity(Gravity.CENTER_VERTICAL);
        inBar.setPadding(0, dp(4), 0, 0);

        folderChip = UiKit.makeButton(this, "", false, sp(11.5f), isTinyWidth ? 6 : 9, 4);
        folderChip.setEllipsize(TextUtils.TruncateAt.END);
        folderChip.setMaxWidth(dp(isTinyWidth ? 82 : 135));
        folderChip.setOnClickListener(v -> openFilesDialog());
        inBar.addView(folderChip);

        attachChip = UiKit.makeButton(this, "📎", false, sp(11.5f), isTinyWidth ? 6 : 8, 4);
        attachChip.setOnClickListener(v -> openAttachPicker());
        LinearLayout.LayoutParams alp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        alp.setMarginStart(dp(5));
        inBar.addView(attachChip, alp);

        View spacer = new View(this);
        inBar.addView(spacer, new LinearLayout.LayoutParams(0, 1, 1f));

        modelChip = UiKit.makeButton(this, "", false, sp(11.5f), isTinyWidth ? 6 : 9, 4);
        modelChip.setEllipsize(TextUtils.TruncateAt.END);
        modelChip.setMaxWidth(dp(isTinyWidth ? 105 : 180));
        modelChip.setOnClickListener(v -> openModelsDialog());
        LinearLayout.LayoutParams mlp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        mlp.setMarginEnd(dp(6));
        inBar.addView(modelChip, mlp);

        sendBtn = UiKit.makeButton(this, I18n.t("Send"), true, sp(12.5f), isTinyWidth ? 10 : 14, 5);
        sendBtn.setOnClickListener(v -> submitInput());
        inBar.addView(sendBtn);

        inputCard.addView(inBar, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        LinearLayout.LayoutParams iclp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        int mH = isTinyWidth ? dp(6) : dp(12);
        iclp.setMargins(mH, dp(4), mH, dp(6));

        slashPopup = new LinearLayout(this);
        slashPopup.setOrientation(LinearLayout.VERTICAL);
        slashPopup.setBackground(UiKit.roundBox(this, UiKit.COL_SIDE, UiKit.COL_PURPLE, 10));
        slashPopup.setPadding(dp(6), dp(4), dp(6), dp(4));
        slashPopup.setVisibility(View.GONE);
        LinearLayout.LayoutParams slp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        slp.setMargins(mH, 0, mH, 0);
        mainColumn.addView(slashPopup, slp);

        mainColumn.addView(inputCard, iclp);

        // Footer bar
        footerBar = new LinearLayout(this);
        footerBar.setOrientation(LinearLayout.HORIZONTAL);
        footerBar.setGravity(Gravity.CENTER_VERTICAL);
        footerBar.setBackgroundColor(UiKit.COL_BG);
        footerBar.setPadding(mH, dp(2), mH, dp(2));
        mainColumn.addView(UiKit.makeDivider(this, true), new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1))));
        mainColumn.addView(footerBar, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, dp(isShortHeight ? 28 : 34)));

        setContentView(rootFrame);
    }

    private void updateSidebarVisibility() {
        if (state.focusMode) {
            sidebarContainer.setVisibility(View.GONE);
            if (drawerScrim != null) drawerScrim.setVisibility(View.GONE);
            navBar.setVisibility(View.GONE);
            footerBar.setVisibility(View.GONE);
            return;
        }
        navBar.setVisibility(View.VISIBLE);
        footerBar.setVisibility(View.VISIBLE);
        if (isTablet) {
            sidebarContainer.setVisibility(state.sidebarOpen ? View.VISIBLE : View.GONE);
        } else {
            sidebarContainer.setVisibility(drawerOpen ? View.VISIBLE : View.GONE);
            if (drawerScrim != null) drawerScrim.setVisibility(drawerOpen ? View.VISIBLE : View.GONE);
        }
    }

    private void renderAll() {
        rootFrame.setLayoutDirection(I18n.isRtl() ? View.LAYOUT_DIRECTION_RTL : View.LAYOUT_DIRECTION_LTR);
        updateSidebarVisibility();
        renderSidebar();
        renderNavBar();
        renderStage();
        renderInputBar();
        renderFooter();
    }

    private void renderSidebar() {
        sidebarContainer.removeAllViews();
        int pad = dp(10);

        // Header: V logo + Vaio Agent + collapse
        LinearLayout hdr = new LinearLayout(this);
        hdr.setOrientation(LinearLayout.HORIZONTAL);
        hdr.setGravity(Gravity.CENTER_VERTICAL);
        hdr.setPadding(pad, dp(10), pad, dp(8));

        UiKit.VaioLogoView logo = new UiKit.VaioLogoView(this);
        hdr.addView(logo, new LinearLayout.LayoutParams(dp(24), dp(18)));

        LinearLayout titleCol = new LinearLayout(this);
        titleCol.setOrientation(LinearLayout.VERTICAL);
        titleCol.setPadding(dp(8), 0, dp(4), 0);
        TextView appTitle = new TextView(this);
        appTitle.setText("Vaio Agent");
        appTitle.setTextColor(UiKit.COL_TEXT);
        appTitle.setTypeface(Typeface.DEFAULT_BOLD);
        appTitle.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(15));
        TextView author = new TextView(this);
        author.setText("by Tayfun Tuna");
        author.setTextColor(UiKit.COL_DIM);
        author.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(10.5f));
        titleCol.addView(appTitle);
        titleCol.addView(author);
        hdr.addView(titleCol, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        TextView closeBtn = UiKit.makeGhostButton(this, "«", UiKit.COL_DIM, sp(16), 8, 4);
        closeBtn.setOnClickListener(v -> {
            if (isTablet) {
                state.sidebarOpen = false;
                state.savePrefs();
            } else {
                drawerOpen = false;
            }
            updateSidebarVisibility();
            renderNavBar();
        });
        hdr.addView(closeBtn);
        sidebarContainer.addView(hdr);

        // + New session
        TextView newBtn = UiKit.makeButton(this, I18n.t("+  New session"), true, sp(13), 10, 8);
        newBtn.setOnClickListener(v -> {
            syncDraftFromInput();
            state.fresh();
            state.saveSessions();
            drawerOpen = false;
            renderAll();
        });
        LinearLayout.LayoutParams nlp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        nlp.setMargins(pad, dp(2), pad, dp(8));
        sidebarContainer.addView(newBtn, nlp);

        // Scrollable middle (nav + recent sessions)
        ScrollView sv = new ScrollView(this);
        LinearLayout sc = new LinearLayout(this);
        sc.setOrientation(LinearLayout.VERTICAL);
        sc.setPadding(pad, 0, pad, dp(8));

        addSideNavItem(sc, I18n.t("Search"), this::openSearchDialog);
        addSideNavItem(sc, I18n.t("Agents"), this::openAgentsDialog);
        addSideNavItem(sc, I18n.t("Tools"), this::openToolsDialog);
        addSideNavItem(sc, I18n.t("Skills"), this::openSkillsDialog);
        addSideNavItem(sc, I18n.t("Scheduler"), this::openSchedulerDialog);
        addSideNavItem(sc, I18n.t("Files"), this::openFilesDialog);

        View div1 = UiKit.makeDivider(this, true);
        LinearLayout.LayoutParams dlp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1)));
        dlp.setMargins(0, dp(6), 0, dp(6));
        sc.addView(div1, dlp);

        TextView recHdr = new TextView(this);
        recHdr.setText(I18n.t("Recent sessions"));
        recHdr.setTextColor(UiKit.COL_DIM);
        recHdr.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11.5f));
        recHdr.setPadding(dp(4), dp(2), dp(4), dp(6));
        sc.addView(recHdr);

        List<Integer> recent = state.filterSessions("");
        if (recent.isEmpty()) {
            TextView empty = new TextView(this);
            empty.setText(I18n.t("No sessions yet"));
            empty.setTextColor(UiKit.COL_DIM);
            empty.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11.5f));
            empty.setPadding(dp(4), dp(2), dp(4), dp(6));
            sc.addView(empty);
        } else {
            for (int idx : recent) {
                VaioState.Session sess = state.items.get(idx);
                TextView row = UiKit.makeGhostButton(this, I18n.displayName(sess.name), UiKit.COL_TEXT, sp(12.5f), 8, 7);
                row.setEllipsize(TextUtils.TruncateAt.END);
                if (idx == state.active) {
                    row.setBackground(UiKit.roundBox(this, UiKit.COL_CARD, UiKit.COL_LINE, 7));
                }
                row.setOnClickListener(v -> {
                    syncDraftFromInput();
                    state.selectTab(idx);
                    state.saveSessions();
                    drawerOpen = false;
                    renderAll();
                });
                row.setOnLongClickListener(v -> {
                    showSessionContextDialog(idx);
                    return true;
                });
                sc.addView(row, new LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
            }
        }
        sv.addView(sc);
        sidebarContainer.addView(sv, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));

        // Bottom: Check for Updates + Settings
        sidebarContainer.addView(UiKit.makeDivider(this, true), new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1))));

        LinearLayout bot = new LinearLayout(this);
        bot.setOrientation(LinearLayout.VERTICAL);
        bot.setPadding(pad, dp(6), pad, dp(8));

        TextView updBtn = UiKit.makeGhostButton(this, "↻  " + I18n.t("Check for Updates"), UiKit.COL_PURPLE, sp(12.5f), 8, 7);
        updBtn.setOnClickListener(v -> {
            drawerOpen = false;
            updateSidebarVisibility();
            openUpdatesDialog();
        });
        bot.addView(updBtn, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        TextView setBtn = UiKit.makeGhostButton(this, "⚙  " + I18n.t("Settings"), UiKit.COL_TEXT, sp(13), 8, 7);
        setBtn.setTypeface(Typeface.DEFAULT_BOLD);
        setBtn.setOnClickListener(v -> {
            drawerOpen = false;
            updateSidebarVisibility();
            openSettingsDialog();
        });
        bot.addView(setBtn, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        sidebarContainer.addView(bot);
    }

    private void addSideNavItem(LinearLayout parent, String label, Runnable action) {
        TextView tv = UiKit.makeGhostButton(this, label, UiKit.COL_TEXT, sp(13), 8, 7);
        tv.setOnClickListener(v -> {
            drawerOpen = false;
            updateSidebarVisibility();
            action.run();
        });
        parent.addView(tv, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
    }

    private void renderNavBar() {
        navBar.removeAllViews();

        // Menu / sidebar toggle button
        if (!isTablet || !state.sidebarOpen) {
            TextView menuBtn = UiKit.makeGhostButton(this, "≡", UiKit.COL_TEXT, sp(17), 8, 2);
            menuBtn.setOnClickListener(v -> {
                if (isTablet) {
                    state.sidebarOpen = true;
                    state.savePrefs();
                } else {
                    drawerOpen = true;
                }
                updateSidebarVisibility();
                renderNavBar();
            });
            navBar.addView(menuBtn);
        }

        // Scrollable tabs
        HorizontalScrollView hsv = new HorizontalScrollView(this);
        hsv.setHorizontalScrollBarEnabled(false);
        tabsRow = new LinearLayout(this);
        tabsRow.setOrientation(LinearLayout.HORIZONTAL);
        tabsRow.setGravity(Gravity.CENTER_VERTICAL);

        for (int idx : state.tabs) {
            if (idx < 0 || idx >= state.items.size()) continue;
            boolean active = idx == state.active;
            LinearLayout tab = new LinearLayout(this);
            tab.setOrientation(LinearLayout.HORIZONTAL);
            tab.setGravity(Gravity.CENTER_VERTICAL);
            tab.setPadding(dp(8), dp(4), dp(4), dp(4));
            if (active) {
                tab.setBackground(UiKit.roundBox(this, UiKit.COL_TAB_ON, UiKit.COL_PURPLE, 7));
            } else {
                tab.setBackground(UiKit.roundBox(this, Color.TRANSPARENT, UiKit.COL_LINE, 7));
            }
            TextView title = new TextView(this);
            title.setText(I18n.displayName(state.items.get(idx).name));
            title.setTextColor(active ? UiKit.COL_TEXT : UiKit.COL_DIM);
            title.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11.5f));
            title.setSingleLine(true);
            title.setEllipsize(TextUtils.TruncateAt.END);
            title.setMaxWidth(dp(isTinyWidth ? 78 : 120));
            title.setOnClickListener(v -> {
                syncDraftFromInput();
                state.selectTab(idx);
                state.saveSessions();
                renderAll();
            });
            tab.addView(title);

            TextView x = new TextView(this);
            x.setText(" ×");
            x.setTextColor(UiKit.COL_DIM);
            x.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(12.5f));
            x.setPadding(dp(4), 0, dp(4), 0);
            x.setOnClickListener(v -> {
                syncDraftFromInput();
                state.closeTab(idx);
                state.saveSessions();
                renderAll();
            });
            tab.addView(x);

            LinearLayout.LayoutParams tlp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            tlp.setMarginEnd(dp(4));
            tabsRow.addView(tab, tlp);
        }

        TextView plusBtn = UiKit.makeGhostButton(this, "+", UiKit.COL_TEXT, sp(15), 8, 2);
        plusBtn.setOnClickListener(v -> {
            syncDraftFromInput();
            state.fresh();
            state.saveSessions();
            renderAll();
        });
        tabsRow.addView(plusBtn);

        hsv.addView(tabsRow);
        navBar.addView(hsv, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        // Status pill (dot only on tiny screens, full text on tablet)
        LinearLayout statusPill = new LinearLayout(this);
        statusPill.setOrientation(LinearLayout.HORIZONTAL);
        statusPill.setGravity(Gravity.CENTER_VERTICAL);
        statusPill.setPadding(dp(5), dp(3), dp(5), dp(3));
        View dot = new View(this);
        GradientDrawable dd = new GradientDrawable();
        dd.setShape(GradientDrawable.OVAL);
        dd.setColor(state.activeProviderReady() ? UiKit.COL_GREEN : UiKit.COL_AMBER);
        dot.setBackground(dd);
        statusPill.addView(dot, new LinearLayout.LayoutParams(dp(8), dp(8)));
        if (isTablet) {
            TextView stTxt = new TextView(this);
            stTxt.setText(" " + state.activeProviderName() + " · " + I18n.t(state.activeProviderReady() ? "Ready" : "Key required"));
            stTxt.setTextColor(UiKit.COL_DIM);
            stTxt.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11.5f));
            statusPill.addView(stTxt);
        }
        statusPill.setOnClickListener(v -> openSettingsDialog());
        navBar.addView(statusPill);

        // Language selector
        TextView langBtn = UiKit.makeGhostButton(this, I18n.getLang().toUpperCase(Locale.US) + "▾", UiKit.COL_DIM, sp(11.5f), 5, 3);
        langBtn.setOnClickListener(v -> openLanguageDialog());
        navBar.addView(langBtn);

        // Focus mode toggle
        TextView focusBtn = UiKit.makeGhostButton(this, "⛶", UiKit.COL_DIM, sp(13.5f), 5, 3);
        focusBtn.setOnClickListener(v -> {
            state.focusMode = true;
            applyFullscreen(true);
            renderAll();
        });
        navBar.addView(focusBtn);

        // Session details
        TextView sessBtn = UiKit.makeGhostButton(this, isTinyWidth ? "⋮" : I18n.t("Session"), UiKit.COL_DIM, sp(11.5f), 6, 3);
        sessBtn.setOnClickListener(v -> openSessionDialog());
        navBar.addView(sessBtn);
    }

    private void renderStage() {
        stageContent.removeAllViews();
        VaioState.Session cur = state.current();

        if (state.focusMode) {
            LinearLayout topFocus = new LinearLayout(this);
            topFocus.setGravity(Gravity.END);
            topFocus.setPadding(dp(8), dp(4), dp(8), 0);
            TextView exitBtn = UiKit.makeButton(this, I18n.t("Exit Focus"), false, sp(11), 8, 4);
            exitBtn.setOnClickListener(v -> {
                state.focusMode = false;
                applyFullscreen(false);
                renderAll();
            });
            topFocus.addView(exitBtn);
            stageContent.addView(topFocus);
        }

        if (cur.log.isEmpty()) {
            renderHero();
            return;
        }

        int padH = isTinyWidth ? dp(8) : dp(isTablet ? 24 : 12);
        stageContent.setPadding(padH, dp(10), padH, dp(12));

        for (int i = 0; i < cur.log.size(); i++) {
            final int msgIdx = i;
            VaioState.UiMsg m = cur.log.get(i);

            // User bubble (right aligned)
            LinearLayout uWrap = new LinearLayout(this);
            uWrap.setGravity(Gravity.END);
            TextView uBubble = new TextView(this);
            uBubble.setText(m.user);
            uBubble.setTextColor(UiKit.COL_TEXT);
            uBubble.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13.5f));
            uBubble.setTextIsSelectable(true);
            uBubble.setBackground(UiKit.roundBox(this, UiKit.COL_USER_BG, UiKit.COL_USER_LINE, 12));
            uBubble.setPadding(dp(12), dp(8), dp(12), dp(8));
            uBubble.setMaxWidth(Math.round(getResources().getDisplayMetrics().widthPixels * (isTablet ? 0.62f : 0.84f)));
            uWrap.addView(uBubble);
            LinearLayout.LayoutParams uwlp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            uwlp.bottomMargin = dp(8);
            stageContent.addView(uWrap, uwlp);

            // Assistant header
            LinearLayout hdr = new LinearLayout(this);
            hdr.setOrientation(LinearLayout.HORIZONTAL);
            TextView vName = new TextView(this);
            vName.setText("Vaio");
            vName.setTextColor(UiKit.COL_PURPLE);
            vName.setTypeface(Typeface.DEFAULT_BOLD);
            vName.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13));
            TextView sub = new TextView(this);
            String prov = (m.provider != null && !m.provider.isEmpty()) ? m.provider : state.activeProviderName();
            sub.setText("  ·  " + I18n.t(m.agent) + "  ·  " + prov);
            sub.setTextColor(UiKit.COL_DIM);
            sub.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11));
            sub.setSingleLine(true);
            sub.setEllipsize(TextUtils.TruncateAt.END);
            hdr.addView(vName);
            hdr.addView(sub);
            stageContent.addView(hdr);

            if (!m.calls.isEmpty()) {
                TextView callsTv = new TextView(this);
                callsTv.setText(TextUtils.join(" → ", m.calls));
                callsTv.setTextColor(UiKit.COL_PURPLE_HI);
                callsTv.setTypeface(Typeface.MONOSPACE);
                callsTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11));
                callsTv.setPadding(0, dp(2), 0, dp(3));
                stageContent.addView(callsTv);
            }

            // Reply card (native selectable Markdown)
            LinearLayout botCard = new LinearLayout(this);
            botCard.setOrientation(LinearLayout.VERTICAL);
            botCard.setBackground(UiKit.roundBox(this, UiKit.COL_BOT_BG, UiKit.COL_BOT_LINE, 12));
            botCard.setPadding(dp(12), dp(10), dp(12), dp(8));

            boolean isLiveWorking = state.working && msgIdx == cur.log.size() - 1;
            TextView replyTv = new TextView(this);
            if (isLiveWorking) {
                replyTv.setText(m.reply);
                replyTv.setTextColor(UiKit.COL_DIM);
                replyTv.setTypeface(Typeface.MONOSPACE);
                replyTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(10.5f));
                replyTv.setLineSpacing(dp(1.5f), 1.1f);
            } else {
                replyTv.setText(m.err ? m.reply : MarkdownFormatter.format(m.reply));
                replyTv.setTextColor(m.err ? UiKit.COL_RED : UiKit.COL_TEXT);
                replyTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13.5f));
                replyTv.setLineSpacing(dp(2), 1.05f);
                replyTv.setLinksClickable(true);
                replyTv.setLinkTextColor(UiKit.COL_PURPLE_HI);
                replyTv.setMovementMethod(android.text.method.LinkMovementMethod.getInstance());
            }
            replyTv.setTextIsSelectable(true);
            botCard.addView(replyTv);

            LinearLayout actRow = new LinearLayout(this);
            actRow.setOrientation(LinearLayout.HORIZONTAL);
            actRow.setPadding(0, dp(6), 0, 0);

            TextView cpBtn = UiKit.makeGhostButton(this, I18n.t("Copy"), UiKit.COL_DIM, sp(11.5f), 8, 4);
            cpBtn.setOnClickListener(v -> {
                copyText(cur.log.get(msgIdx).reply);
                toast(I18n.t("Copied"));
            });
            TextView edBtn = UiKit.makeGhostButton(this, I18n.t("Edit"), UiKit.COL_DIM, sp(11.5f), 8, 4);
            edBtn.setOnClickListener(v -> {
                promptInput.setText(cur.log.get(msgIdx).user);
                promptInput.setSelection(promptInput.getText().length());
                promptInput.requestFocus();
            });
            actRow.addView(cpBtn);
            actRow.addView(edBtn);
            botCard.addView(actRow);

            LinearLayout.LayoutParams bclp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            bclp.topMargin = dp(4);
            bclp.bottomMargin = dp(14);
            stageContent.addView(botCard, bclp);
        }

        stageScroll.post(() -> stageScroll.fullScroll(View.FOCUS_DOWN));
    }

    private void renderHero() {
        stageContent.setPadding(dp(12), dp(8), dp(12), dp(8));
        LinearLayout hero = new LinearLayout(this);
        hero.setOrientation(LinearLayout.VERTICAL);
        hero.setGravity(Gravity.CENTER);

        // Hide large hero banner on very short screens (e.g. 640x480 landscape with keyboard) so title & presets fit cleanly
        if (screenHdp >= 380) {
            ImageView iv = new ImageView(this);
            iv.setImageResource(R.drawable.vaio_hero);
            iv.setScaleType(ImageView.ScaleType.FIT_CENTER);
            int maxH = dp(isShortHeight ? 72 : (isTablet ? 140 : 100));
            LinearLayout.LayoutParams ilp = new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, maxH);
            ilp.bottomMargin = dp(6);
            hero.addView(iv, ilp);
        }

        TextView title = new TextView(this);
        title.setText(I18n.t("What should we do today?"));
        title.setTextColor(UiKit.COL_TEXT);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        title.setGravity(Gravity.CENTER);
        title.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(isTinyWidth ? 18 : 22));
        LinearLayout.LayoutParams tlp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        tlp.bottomMargin = dp(isShortHeight ? 8 : 14);
        hero.addView(title, tlp);

        // Preset buttons: horizontal row on wide screens, vertical stack on tiny screens (480x640!)
        LinearLayout presetsBox = new LinearLayout(this);
        presetsBox.setOrientation(isTinyWidth ? LinearLayout.VERTICAL : LinearLayout.HORIZONTAL);
        presetsBox.setGravity(Gravity.CENTER);

        for (int i = 0; i < VaioState.PRESET_TITLES.length; i++) {
            final int idx = i;
            TextView b = UiKit.makeButton(this, I18n.t(VaioState.PRESET_TITLES[i]), false, sp(12.5f), 12, isShortHeight ? 6 : 9);
            b.setBackground(UiKit.roundBox(this, UiKit.COL_SIDE, UiKit.COL_LINE_INPUT, 9));
            b.setOnClickListener(v -> {
                String p = I18n.t(VaioState.PRESET_PROMPTS[idx]);
                promptInput.setText(p);
                promptInput.setSelection(p.length());
                promptInput.requestFocus();
            });
            LinearLayout.LayoutParams blp = new LinearLayout.LayoutParams(
                isTinyWidth ? ViewGroup.LayoutParams.MATCH_PARENT : ViewGroup.LayoutParams.WRAP_CONTENT,
                ViewGroup.LayoutParams.WRAP_CONTENT);
            if (isTinyWidth) {
                blp.bottomMargin = dp(6);
            } else {
                blp.setMargins(dp(5), 0, dp(5), 0);
            }
            presetsBox.addView(b, blp);
        }
        hero.addView(presetsBox, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        stageContent.addView(hero, new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
    }

    private void renderInputBar() {
        VaioState.Session cur = state.current();
        promptInput.setHint(I18n.t("Write a task or type / for commands"));
        if (!promptInput.getText().toString().equals(cur.draft)) {
            promptInput.setText(cur.draft);
            promptInput.setSelection(cur.draft.length());
        }
        String baseFolder = new File(state.cwd).getName();
        if (baseFolder.isEmpty()) baseFolder = state.cwd;
        folderChip.setText(baseFolder);

        String mName = (cur.model >= 0 && cur.model < state.models.size())
            ? state.models.get(cur.model) : I18n.t("Model");
        String mProv = (cur.model >= 0 && cur.model < state.modelIds.size())
            ? VaioState.modelProviderLabel(state.modelIds.get(cur.model)) : "";
        android.text.SpannableStringBuilder msb = new android.text.SpannableStringBuilder(mName);
        if (!mProv.isEmpty()) {
            int ps = msb.length();
            msb.append(" · ").append(mProv);
            msb.setSpan(new android.text.style.ForegroundColorSpan(UiKit.COL_DIM), ps, msb.length(), android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
            msb.setSpan(new android.text.style.RelativeSizeSpan(0.82f), ps, msb.length(), android.text.Spanned.SPAN_EXCLUSIVE_EXCLUSIVE);
        }
        msb.append(" ▾");
        modelChip.setText(msb);

        if (attachChip != null) {
            attachChip.setText(pendingNames.isEmpty() ? "📎" : ("📎 " + pendingNames.size()));
        }
        sendBtn.setText(state.working ? "…" : I18n.t("Send"));
    }

    private void updateSlashPopup(String txt) {
        if (slashPopup == null) return;
        if (txt == null || !txt.startsWith("/") || txt.contains(" ") || txt.contains("\n")) {
            slashPopup.setVisibility(View.GONE);
            return;
        }
        List<VaioState.Skill> hits = state.filterSkills(txt.substring(1));
        if (hits.isEmpty()) {
            slashPopup.setVisibility(View.GONE);
            return;
        }
        slashPopup.removeAllViews();
        int maxShow = Math.min(6, hits.size());
        for (int i = 0; i < maxShow; i++) {
            final VaioState.Skill sk = hits.get(i);
            LinearLayout row = new LinearLayout(this);
            row.setOrientation(LinearLayout.HORIZONTAL);
            row.setGravity(Gravity.CENTER_VERTICAL);
            row.setPadding(dp(8), dp(6), dp(8), dp(6));
            TextView nm = new TextView(this);
            nm.setText("/" + sk.name + (sk.builtin ? "" : " · learned"));
            nm.setTextColor(UiKit.COL_PURPLE_HI);
            nm.setTypeface(Typeface.DEFAULT_BOLD);
            nm.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(12));
            TextView ds = new TextView(this);
            ds.setText("  " + sk.description);
            ds.setTextColor(UiKit.COL_DIM);
            ds.setSingleLine(true);
            ds.setEllipsize(TextUtils.TruncateAt.END);
            ds.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11));
            row.addView(nm);
            row.addView(ds, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));
            row.setOnClickListener(v -> {
                String insert = "/" + sk.name + " ";
                promptInput.setText(insert);
                promptInput.setSelection(insert.length());
                slashPopup.setVisibility(View.GONE);
                promptInput.requestFocus();
            });
            slashPopup.addView(row);
        }
        slashPopup.setVisibility(View.VISIBLE);
    }

    private void openAttachPicker() {
        try {
            Intent i = new Intent(Intent.ACTION_GET_CONTENT);
            i.addCategory(Intent.CATEGORY_OPENABLE);
            i.setType("*/*");
            i.putExtra(Intent.EXTRA_MIME_TYPES, new String[]{"image/*", "text/*", "application/json", "application/pdf", "application/xml"});
            startActivityForResult(Intent.createChooser(i, "Attach photo or document"), REQ_PICK_ATTACH);
        } catch (Exception e) {
            toast("No file picker available");
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode != REQ_PICK_ATTACH || resultCode != RESULT_OK || data == null || data.getData() == null) return;
        final Uri uri = data.getData();
        pool.execute(() -> {
            try {
                String name = "attachment";
                Cursor c = getContentResolver().query(uri, null, null, null, null);
                if (c != null) {
                    int idx = c.getColumnIndex(OpenableColumns.DISPLAY_NAME);
                    if (idx >= 0 && c.moveToFirst()) name = c.getString(idx);
                    c.close();
                }
                String mime = getContentResolver().getType(uri);
                InputStream is = getContentResolver().openInputStream(uri);
                if (is == null) return;
                ByteArrayOutputStream baos = new ByteArrayOutputStream();
                byte[] buf = new byte[8192];
                int r;
                int limit = (mime != null && mime.startsWith("image/")) ? (6 * 1024 * 1024) : (512 * 1024);
                while (baos.size() < limit && (r = is.read(buf, 0, Math.min(buf.length, limit - baos.size()))) != -1) {
                    baos.write(buf, 0, r);
                }
                is.close();
                byte[] bytes = baos.toByteArray();
                final String finalName = name;
                if (mime != null && mime.startsWith("image/")) {
                    String dataUrl = "data:" + mime + ";base64," + Base64.encodeToString(bytes, Base64.NO_WRAP);
                    ui.post(() -> {
                        pendingImages.add(dataUrl);
                        pendingNames.add(finalName);
                        renderInputBar();
                        toast("Attached image: " + finalName);
                    });
                } else {
                    String txt = new String(bytes, StandardCharsets.UTF_8);
                    if (txt.length() > 24000) txt = txt.substring(0, 24000) + "\n… [truncated]";
                    final String docBlock = "[Attached document: " + finalName + "]\n```\n" + txt + "\n```";
                    ui.post(() -> {
                        pendingDocs.add(docBlock);
                        pendingNames.add(finalName);
                        renderInputBar();
                        toast("Attached: " + finalName);
                    });
                }
            } catch (Exception e) {
                ui.post(() -> toast("Attach failed: " + e.getMessage()));
            }
        });
    }

    private void renderFooter() {
        footerBar.removeAllViews();
        VaioState.Session cur = state.current();

        TextView modeBtn = UiKit.makeGhostButton(this, I18n.t("Full access"), UiKit.COL_GREEN, sp(11), 4, 2);
        modeBtn.setOnClickListener(v -> showInfoDialog(I18n.t("Full access"),
            "File writes and shell commands run without per-action confirmation. File contents and command outputs may be sent to OpenCode Go."));
        footerBar.addView(modeBtn);

        if (!isTinyWidth) {
            TextView agBtn = UiKit.makeGhostButton(this, "· " + I18n.t(VaioState.AGENTS[cur.agent]), UiKit.COL_DIM, sp(11), 4, 2);
            agBtn.setOnClickListener(v -> openAgentsDialog());
            footerBar.addView(agBtn);
        }

        footerBar.addView(new View(this), new LinearLayout.LayoutParams(0, 1, 1f));

        // Zoom controls
        TextView zMinus = UiKit.makeGhostButton(this, "A−", UiKit.COL_TEXT, sp(11), 5, 2);
        zMinus.setOnClickListener(v -> adjustZoom(-10, false));
        TextView zPct = UiKit.makeGhostButton(this, state.zoom + "%", UiKit.COL_DIM, sp(11), 4, 2);
        zPct.setOnClickListener(v -> adjustZoom(0, true));
        TextView zPlus = UiKit.makeGhostButton(this, "A+", UiKit.COL_TEXT, sp(11), 5, 2);
        zPlus.setOnClickListener(v -> adjustZoom(10, false));
        footerBar.addView(zMinus);
        footerBar.addView(zPct);
        footerBar.addView(zPlus);

        TextView stepTv = new TextView(this);
        stepTv.setText(" " + cur.steps + "/" + state.maxSteps);
        stepTv.setTextColor(UiKit.COL_DIM);
        stepTv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11));
        footerBar.addView(stepTv);
    }

    private void adjustZoom(int delta, boolean reset) {
        int next = reset ? 100 : state.zoom + delta;
        state.setZoom(next);
        state.savePrefs();
        syncDraftFromInput();
        buildRootUi();
        renderAll();
    }

    private void syncDraftFromInput() {
        if (promptInput != null) {
            state.current().draft = promptInput.getText().toString();
        }
    }

    private void submitInput() {
        String v = promptInput.getText().toString().trim();
        if (v.isEmpty() && pendingImages.isEmpty() && pendingDocs.isEmpty()) return;
        if (slashPopup != null) slashPopup.setVisibility(View.GONE);

        String fullText = v;
        if (v.startsWith("/")) {
            String expanded = state.expandSkillInput(v);
            if (expanded != null) {
                fullText = expanded;
            } else {
                promptInput.setText("");
                state.current().draft = "";
                String[] parts = v.split("\\s+", 2);
                String cmd = parts[0];
                String arg = parts.length > 1 ? parts[1].trim() : "";
                switch (cmd) {
                    case "/clear":
                        if (!state.working) {
                            state.clearSession(state.active);
                            state.saveSessions();
                            toast(I18n.t("Session cleared"));
                            renderAll();
                        }
                        break;
                    case "/exit":
                    case "/quit":
                        state.closeTab(state.active);
                        state.saveSessions();
                        renderAll();
                        break;
                    case "/save":
                        exportSession(true);
                        break;
                    case "/model":
                        if (!arg.isEmpty()) {
                            int idx = state.ensureModel(arg);
                            state.current().model = idx;
                            state.savePrefs();
                            renderAll();
                        } else {
                            openModelsDialog();
                        }
                        break;
                    case "/skills":
                        openSkillsDialog();
                        break;
                    case "/learn": {
                        String[] lp = arg.split("\\s+", 2);
                        if (lp.length < 2) {
                            toast("Usage: /learn <name> <instructions>");
                        } else {
                            VaioState.Skill sk = state.saveSkill(lp[0], "", lp[1]);
                            toast(sk != null ? ("Learned /" + sk.name) : "Invalid skill");
                        }
                        break;
                    }
                    case "/auto":
                        showInfoDialog(I18n.t("Full access"), "Full access enabled (unattended tool execution).");
                        break;
                    default:
                        showInfoDialog("Commands & Skills", state.formatSkillsSummary());
                        break;
                }
                return;
            }
        }

        if (!state.activeProviderReady()) {
            openSettingsDialog();
            return;
        }
        if (state.working) {
            toast(I18n.t("A task is already running"));
            return;
        }

        final ArrayList<String> imgsCopy = new ArrayList<>(pendingImages);
        final ArrayList<String> docsCopy = new ArrayList<>(pendingDocs);
        final ArrayList<String> namesCopy = new ArrayList<>(pendingNames);
        pendingImages.clear();
        pendingDocs.clear();
        pendingNames.clear();

        if (!docsCopy.isEmpty()) {
            StringBuilder sb = new StringBuilder(fullText);
            if (sb.length() > 0) sb.append("\n\n");
            for (int i = 0; i < docsCopy.size(); i++) {
                if (i > 0) sb.append("\n\n");
                sb.append(docsCopy.get(i));
            }
            fullText = sb.toString();
        }
        if (fullText.isEmpty() && !imgsCopy.isEmpty()) {
            fullText = "Inspect the attached image(s).";
        }
        String displayUser = v.isEmpty() ? "(attachment)" : v;
        if (!namesCopy.isEmpty()) {
            displayUser += "\n📎 " + TextUtils.join(", ", namesCopy);
        }

        VaioState.Session cur = state.current();
        if (cur.log.isEmpty()) {
            cur.name = VaioState.titleFromPrompt(v.isEmpty() ? "Attachment" : v);
        }
        VaioState.UiMsg msg = new VaioState.UiMsg();
        msg.user = displayUser;
        msg.agent = VaioState.AGENTS[cur.agent];
        msg.provider = state.activeProviderName();
        msg.reply = I18n.t("Working…");
        cur.log.add(msg);
        final int msgIdx = cur.log.size() - 1;
        cur.draft = "";
        cur.steps = 0;
        promptInput.setText("");
        state.working = true;
        renderAll();

        final String apiKey = state.apiKey;
        final String synKey = state.syntheticApiKey;
        final String modelId = (cur.model >= 0 && cur.model < state.modelIds.size())
            ? state.modelIds.get(cur.model) : "deepseek-v4.1-flash";
        final String sid = cur.sid;
        final String cwd = state.cwd;
        final int maxSteps = state.maxSteps;
        final Set<String> disCopy = new HashSet<>(state.disabledTools);
        final String profile = VaioState.AGENTS[cur.agent] + " Reply in " + I18n.langAIName()
            + " unless the user writes in another language. " + state.memory;

        JSONArray histCopy;
        try {
            histCopy = new JSONArray(cur.history.toString());
            if (histCopy.length() == 0) {
                JSONObject sys = new JSONObject();
                sys.put("role", "system");
                sys.put("content", AgentEngine.INSTRUCTIONS + " " + profile);
                histCopy.put(sys);
            }
            JSONObject usr = new JSONObject();
            usr.put("role", "user");
            usr.put("content", fullText);
            if (!imgsCopy.isEmpty()) {
                JSONArray ia = new JSONArray();
                for (String im : imgsCopy) ia.put(im);
                usr.put("images", ia);
            }
            histCopy.put(usr);
        } catch (Exception e) {
            state.working = false;
            return;
        }
        final JSONArray reqHist = histCopy;
        final ArrayList<String> liveLog = new ArrayList<>();
        AgentService.startWork(getApplicationContext(), "Running task in background…");

        pool.execute(() -> {
            AgentEngine.TurnResult res = AgentEngine.runTurn(
                apiKey, synKey, modelId, sid, cwd, reqHist, maxSteps, disCopy,
                (name, desc, pr) -> {
                    VaioState.Skill sk = state.saveSkill(name, desc, pr);
                    return sk != null ? ("Skill saved as /" + sk.name + " — " + sk.description) : "Tool error: invalid skill";
                },
                (step, max, desc) -> ui.post(() -> {
                    if (msgIdx < cur.log.size()) {
                        if (desc != null && !desc.isEmpty()) {
                            liveLog.add("#" + step + " " + desc);
                            while (liveLog.size() > 5) liveLog.remove(0);
                        }
                        cur.log.get(msgIdx).reply = TextUtils.join("\n", liveLog);
                        renderStage();
                    }
                })
            );
            AgentService.stopWork(getApplicationContext());
            ui.post(() -> {
                state.working = false;
                if (msgIdx < cur.log.size()) {
                    VaioState.UiMsg target = cur.log.get(msgIdx);
                    if (res.error != null) {
                        target.reply = "Error · " + res.error;
                        target.err = true;
                    } else {
                        target.reply = res.reply;
                        target.calls = res.calls;
                        cur.history = res.history;
                        cur.steps = res.calls.size();
                    }
                }
                state.saveSessions();
                renderAll();
            });
        });
    }

    // ---------- Dialog Helpers (100% scrollable for 480x640!) ----------

    private AlertDialog showCardDialog(String title, View body) {
        LinearLayout card = new LinearLayout(this);
        card.setOrientation(LinearLayout.VERTICAL);
        card.setBackground(UiKit.roundBox(this, UiKit.COL_SIDE, UiKit.COL_LINE_INPUT, 14));
        int p = isTinyWidth ? dp(12) : dp(16);
        card.setPadding(p, dp(12), p, dp(12));

        LinearLayout hdr = new LinearLayout(this);
        hdr.setOrientation(LinearLayout.HORIZONTAL);
        hdr.setGravity(Gravity.CENTER_VERTICAL);
        TextView tv = new TextView(this);
        tv.setText(title);
        tv.setTextColor(UiKit.COL_TEXT);
        tv.setTypeface(Typeface.DEFAULT_BOLD);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(15));
        hdr.addView(tv, new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        TextView closeX = UiKit.makeGhostButton(this, "×", UiKit.COL_DIM, sp(18), 8, 2);
        hdr.addView(closeX);
        card.addView(hdr);

        View div = UiKit.makeDivider(this, true);
        LinearLayout.LayoutParams dlp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, Math.max(1, dp(1)));
        dlp.setMargins(0, dp(8), 0, dp(10));
        card.addView(div, dlp);

        ScrollView sv = new ScrollView(this);
        sv.addView(body, new FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        card.addView(sv, new LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        AlertDialog dlg = new AlertDialog.Builder(this, R.style.VaioDialogTheme)
            .setView(card)
            .create();
        closeX.setOnClickListener(v -> dlg.dismiss());
        dlg.show();
        if (dlg.getWindow() != null) {
            int maxW = Math.min(dp(560), Math.round(getResources().getDisplayMetrics().widthPixels * 0.94f));
            dlg.getWindow().setLayout(maxW, ViewGroup.LayoutParams.WRAP_CONTENT);
        }
        return dlg;
    }

    private void showInfoDialog(String title, String text) {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        TextView tv = new TextView(this);
        tv.setText(text);
        tv.setTextColor(UiKit.COL_TEXT);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13));
        box.addView(tv);
        showCardDialog(title, box);
    }

    // ---------- Settings Dialog ----------

    private void openSettingsDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);

        // API Key
        box.addView(sectionLabel("OpenCode Go • API Key"));
        EditText edKey = UiKit.makeInput(this, state.isReady() ? "•••••••• (saved)" : "sk-...", "", sp(13));
        edKey.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        box.addView(edKey, lpMatch(0, 6));

        LinearLayout keyRow = new LinearLayout(this);
        keyRow.setOrientation(LinearLayout.HORIZONTAL);
        TextView saveKeyBtn = UiKit.makeButton(this, I18n.t("Save key"), true, sp(12), 12, 7);
        TextView delKeyBtn = UiKit.makeButton(this, I18n.t("Remove"), false, sp(12), 10, 7);
        LinearLayout.LayoutParams klp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        klp.setMarginEnd(dp(8));
        keyRow.addView(saveKeyBtn, klp);
        if (state.isReady()) keyRow.addView(delKeyBtn);
        box.addView(keyRow, lpMatch(0, 12));

        // Synthetic Go API Key
        box.addView(sectionLabel("Synthetic Go • API Key"));
        EditText edSynKey = UiKit.makeInput(this, state.isSyntheticReady() ? "•••••••• (saved)" : "syn_…", "", sp(13));
        edSynKey.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        box.addView(edSynKey, lpMatch(0, 6));

        LinearLayout synRow = new LinearLayout(this);
        synRow.setOrientation(LinearLayout.HORIZONTAL);
        TextView saveSynBtn = UiKit.makeButton(this, I18n.t("Save key"), true, sp(12), 10, 7);
        TextView delSynBtn = UiKit.makeButton(this, I18n.t("Remove"), false, sp(12), 8, 7);
        TextView fetchSynBtn = UiKit.makeButton(this, "↻ Synthetic models", false, sp(11.5f), 8, 7);
        LinearLayout.LayoutParams glp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        glp.setMarginEnd(dp(6));
        synRow.addView(saveSynBtn, glp);
        if (state.isSyntheticReady()) {
            synRow.addView(delSynBtn, glp);
            synRow.addView(fetchSynBtn);
        }
        box.addView(synRow, lpMatch(0, 12));

        // Storage Permission
        boolean hasPerm = hasStoragePermission();
        box.addView(sectionLabel("Storage access: " + (hasPerm ? "Granted ✓" : "Required")));
        TextView permBtn = UiKit.makeButton(this, hasPerm ? "Manage file access" : "Grant file access", !hasPerm, sp(12), 12, 7);
        permBtn.setOnClickListener(v -> requestStoragePermission());
        box.addView(permBtn, lpMatch(0, 12));

        // Model ID
        VaioState.Session cur = state.current();
        String curMod = (cur.model >= 0 && cur.model < state.modelIds.size()) ? state.modelIds.get(cur.model) : "deepseek-v4.1-flash";
        box.addView(sectionLabel(I18n.t("Model")));
        EditText edModel = UiKit.makeInput(this, I18n.t("Custom model ID…"), curMod, sp(13));
        box.addView(edModel, lpMatch(0, 12));

        // UI Scale + Max Steps
        box.addView(sectionLabel("UI Scale: " + state.zoom + "%   ·   Max steps: " + state.maxSteps));
        LinearLayout limRow = new LinearLayout(this);
        limRow.setOrientation(LinearLayout.HORIZONTAL);
        TextView bZm = UiKit.makeButton(this, "A−", false, sp(12), 10, 6);
        TextView bZr = UiKit.makeButton(this, "100%", false, sp(12), 10, 6);
        TextView bZp = UiKit.makeButton(this, "A+", false, sp(12), 10, 6);
        TextView bSm = UiKit.makeButton(this, "−5", false, sp(12), 10, 6);
        TextView bSp = UiKit.makeButton(this, "+5", false, sp(12), 10, 6);
        for (TextView b : new TextView[]{bZm, bZr, bZp, bSm, bSp}) {
            LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            p.setMarginEnd(dp(6));
            limRow.addView(b, p);
        }
        box.addView(limRow, lpMatch(0, 12));

        // Working folder
        box.addView(sectionLabel(I18n.t("Working folder")));
        EditText edCwd = UiKit.makeInput(this, state.cwd, state.cwd, sp(12.5f));
        box.addView(edCwd, lpMatch(0, 12));

        // Memory note
        box.addView(sectionLabel(I18n.t("Memory / Local Note (system prompt)")));
        EditText edMem = UiKit.makeInput(this, "", state.memory, sp(12.5f));
        edMem.setMinLines(2);
        edMem.setMaxLines(4);
        box.addView(edMem, lpMatch(0, 12));

        // Action buttons (Check Updates + Save & Close)
        LinearLayout foot = new LinearLayout(this);
        foot.setOrientation(isTinyWidth ? LinearLayout.VERTICAL : LinearLayout.HORIZONTAL);
        TextView updBtn = UiKit.makeButton(this, "↻ " + I18n.t("Check for Updates"), false, sp(12), 10, 8);
        TextView saveAll = UiKit.makeButton(this, I18n.t("Save & Close"), true, sp(12.5f), 14, 8);
        if (isTinyWidth) {
            foot.addView(updBtn, lpMatch(0, 8));
            foot.addView(saveAll, lpMatch(0, 0));
        } else {
            LinearLayout.LayoutParams u = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            u.setMarginEnd(dp(8));
            foot.addView(updBtn, u);
            foot.addView(new View(this), new LinearLayout.LayoutParams(0, 1, 1f));
            foot.addView(saveAll);
        }
        box.addView(foot);

        AlertDialog dlg = showCardDialog(I18n.t("Settings") + " • v" + VaioState.APP_VERSION, box);

        saveKeyBtn.setOnClickListener(v -> {
            String k = edKey.getText().toString().trim();
            if (k.isEmpty()) return;
            state.saveKey(k);
            edKey.setText("");
            toast(I18n.t("API key saved"));
            renderNavBar();
        });
        delKeyBtn.setOnClickListener(v -> {
            state.saveKey("");
            toast(I18n.t("API key removed"));
            dlg.dismiss();
            renderAll();
        });
        saveSynBtn.setOnClickListener(v -> {
            String k = edSynKey.getText().toString().trim();
            if (k.isEmpty()) return;
            state.saveSyntheticKey(k);
            state.addDefaultSyntheticModels();
            edSynKey.setText("");
            toast("Synthetic key saved");
            fetchSyntheticModelsAsync(false);
            dlg.dismiss();
            renderAll();
        });
        delSynBtn.setOnClickListener(v -> {
            state.saveSyntheticKey("");
            toast("Synthetic key removed");
            dlg.dismiss();
            renderAll();
        });
        fetchSynBtn.setOnClickListener(v -> fetchSyntheticModelsAsync(false));
        bZm.setOnClickListener(v -> { dlg.dismiss(); adjustZoom(-10, false); openSettingsDialog(); });
        bZr.setOnClickListener(v -> { dlg.dismiss(); adjustZoom(0, true); openSettingsDialog(); });
        bZp.setOnClickListener(v -> { dlg.dismiss(); adjustZoom(10, false); openSettingsDialog(); });
        bSm.setOnClickListener(v -> { state.maxSteps = Math.max(10, state.maxSteps - 5); state.savePrefs(); dlg.dismiss(); openSettingsDialog(); });
        bSp.setOnClickListener(v -> { state.maxSteps = Math.min(200, state.maxSteps + 5); state.savePrefs(); dlg.dismiss(); openSettingsDialog(); });
        updBtn.setOnClickListener(v -> { dlg.dismiss(); openUpdatesDialog(); });
        saveAll.setOnClickListener(v -> {
            String k = edKey.getText().toString().trim();
            if (!k.isEmpty()) state.saveKey(k);
            String sk = edSynKey.getText().toString().trim();
            if (!sk.isEmpty()) {
                state.saveSyntheticKey(sk);
                state.addDefaultSyntheticModels();
                fetchSyntheticModelsAsync(false);
            }
            String m = edModel.getText().toString().trim();
            if (!m.isEmpty()) {
                int idx = state.ensureModel(m);
                state.current().model = idx;
            }
            String d = edCwd.getText().toString().trim();
            if (!d.isEmpty() && new File(d).isDirectory()) state.cwd = d;
            state.memory = edMem.getText().toString().trim();
            state.savePrefs();
            state.saveSessions();
            toast(I18n.t("Settings saved"));
            dlg.dismiss();
            renderAll();
        });
    }

    // ---------- Check for Updates Dialog ----------

    private void openUpdatesDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);

        TextView status = new TextView(this);
        status.setText(I18n.t("Current version: ") + "v" + VaioState.APP_VERSION + "\n" + I18n.t("Checking for updates…"));
        status.setTextColor(UiKit.COL_TEXT);
        status.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13));
        box.addView(status, lpMatch(0, 10));

        TextView notes = new TextView(this);
        notes.setTextColor(UiKit.COL_DIM);
        notes.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(12));
        notes.setVisibility(View.GONE);
        box.addView(notes, lpMatch(0, 10));

        LinearLayout btnRow = new LinearLayout(this);
        btnRow.setOrientation(isTinyWidth ? LinearLayout.VERTICAL : LinearLayout.HORIZONTAL);
        TextView dlBtn = UiKit.makeButton(this, I18n.t("Download APK"), true, sp(12.5f), 12, 8);
        dlBtn.setVisibility(View.GONE);
        TextView openBtn = UiKit.makeButton(this, I18n.t("Open Download Page"), false, sp(12.5f), 12, 8);
        openBtn.setOnClickListener(v -> openUrl(UpdateChecker.RELEASES_URL));

        if (isTinyWidth) {
            btnRow.addView(dlBtn, lpMatch(0, 8));
            btnRow.addView(openBtn, lpMatch(0, 0));
        } else {
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            lp.setMarginEnd(dp(8));
            btnRow.addView(dlBtn, lp);
            btnRow.addView(openBtn);
        }
        box.addView(btnRow);

        showCardDialog(I18n.t("Updates") + " • v" + VaioState.APP_VERSION, box);

        pool.execute(() -> {
            UpdateChecker.Result res = UpdateChecker.check();
            ui.post(() -> {
                if (res.error != null) {
                    status.setText(I18n.t("Current version: ") + "v" + res.currentVersion + "\nError: " + res.error);
                    status.setTextColor(UiKit.COL_RED);
                    return;
                }
                StringBuilder sb = new StringBuilder();
                sb.append(I18n.t("Current version: ")).append("v").append(res.currentVersion).append('\n');
                sb.append(I18n.t("Latest version: ")).append("v").append(res.latestVersion).append("\n\n");
                sb.append(res.updateAvailable ? I18n.t("New version available!") : I18n.t("You are up to date!"));
                status.setText(sb.toString());
                status.setTextColor(res.updateAvailable ? UiKit.COL_GREEN : UiKit.COL_TEXT);

                if (!res.releaseNotes.isEmpty()) {
                    notes.setText(res.releaseNotes);
                    notes.setVisibility(View.VISIBLE);
                }
                openBtn.setOnClickListener(v -> openUrl(res.releaseUrl));
                if (res.updateAvailable) {
                    dlBtn.setVisibility(View.VISIBLE);
                    String target = !res.apkUrl.isEmpty() ? res.apkUrl : res.releaseUrl;
                    dlBtn.setOnClickListener(v -> openUrl(target));
                }
            });
        });
    }

    // ---------- Other Dialogs ----------

    private void openSearchDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        EditText q = UiKit.makeInput(this, I18n.t("Search") + "…", "", sp(13));
        box.addView(q, lpMatch(0, 10));
        LinearLayout list = new LinearLayout(this);
        list.setOrientation(LinearLayout.VERTICAL);
        box.addView(list);

        AlertDialog dlg = showCardDialog(I18n.t("Search"), box);
        Runnable fill = () -> {
            list.removeAllViews();
            List<Integer> res = state.filterSessions(q.getText().toString());
            if (res.isEmpty()) {
                TextView em = new TextView(this);
                em.setText(I18n.t("No sessions yet"));
                em.setTextColor(UiKit.COL_DIM);
                list.addView(em);
                return;
            }
            for (int idx : res) {
                VaioState.Session s = state.items.get(idx);
                list.addView(makeListItem(I18n.displayName(s.name), s.log.size() + " msgs", idx == state.active, () -> {
                    syncDraftFromInput();
                    state.selectTab(idx);
                    state.saveSessions();
                    dlg.dismiss();
                    renderAll();
                }), lpMatch(0, 6));
            }
        };
        fill.run();
        q.addTextChangedListener(new TextWatcher() {
            @Override public void beforeTextChanged(CharSequence s, int start, int count, int after) {}
            @Override public void onTextChanged(CharSequence s, int start, int before, int count) {}
            @Override public void afterTextChanged(Editable s) { fill.run(); }
        });
    }

    private void openAgentsDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        AlertDialog dlg = showCardDialog(I18n.t("Agents"), box);
        VaioState.Session cur = state.current();
        for (int i = 0; i < VaioState.AGENTS.length; i++) {
            final int idx = i;
            box.addView(makeListItem(I18n.t(VaioState.AGENTS[i]), I18n.t(VaioState.AGENT_DESCS[i]), cur.agent == i, () -> {
                cur.agent = idx;
                state.saveSessions();
                dlg.dismiss();
                renderAll();
            }), lpMatch(0, 6));
        }
    }

    private void openToolsDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        AlertDialog dlg = showCardDialog(I18n.t("Tools"), box);
        for (int i = 0; i < VaioState.TOOLS.length; i++) {
            final String name = VaioState.TOOLS[i];
            boolean on = !state.disabledTools.contains(name);
            box.addView(makeListItem(name, I18n.t(on ? "Enabled" : "Disabled") + " · " + VaioState.TOOL_DESCS[i], on, () -> {
                state.toggleTool(name);
                state.savePrefs();
                dlg.dismiss();
                openToolsDialog();
            }), lpMatch(0, 6));
        }
    }

    private void openSkillsDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);

        List<VaioState.Skill> custom = state.userSkillsList();
        box.addView(sectionLabel("Custom skills"));
        if (custom.isEmpty()) {
            TextView em = new TextView(this);
            em.setText(I18n.t("No custom skills yet"));
            em.setTextColor(UiKit.COL_DIM);
            em.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(12));
            box.addView(em, lpMatch(0, 10));
        }

        AlertDialog[] dlgRef = new AlertDialog[1];
        for (VaioState.Skill sk : custom) {
            LinearLayout row = new LinearLayout(this);
            row.setOrientation(LinearLayout.HORIZONTAL);
            row.setGravity(Gravity.CENTER_VERTICAL);
            View item = makeListItem("/" + sk.name, sk.description, false, () -> {
                String ins = "/" + sk.name + " ";
                promptInput.setText(ins);
                promptInput.setSelection(ins.length());
                if (dlgRef[0] != null) dlgRef[0].dismiss();
                promptInput.requestFocus();
            });
            LinearLayout.LayoutParams ilp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            ilp.setMarginEnd(dp(5));
            row.addView(item, ilp);

            TextView renBtn = UiKit.makeButton(this, I18n.t("Rename"), false, sp(11), 8, 6);
            renBtn.setOnClickListener(v -> {
                if (dlgRef[0] != null) dlgRef[0].dismiss();
                openRenameSkillDialog(sk.name);
            });
            LinearLayout.LayoutParams rlp = new LinearLayout.LayoutParams(ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            rlp.setMarginEnd(dp(4));
            row.addView(renBtn, rlp);

            TextView delBtn = UiKit.makeButton(this, I18n.t("Del"), false, sp(11), 8, 6);
            delBtn.setOnClickListener(v -> {
                state.deleteSkill(sk.name);
                toast("Removed /" + sk.name);
                if (dlgRef[0] != null) dlgRef[0].dismiss();
                openSkillsDialog();
            });
            row.addView(delBtn);
            box.addView(row, lpMatch(0, 6));
        }

        box.addView(sectionLabel("Built-in skills"), lpMatch(8, 4));
        for (VaioState.Skill sk : state.allSkills()) {
            if (!sk.builtin) continue;
            box.addView(makeListItem("/" + sk.name, sk.description, false, () -> {
                String ins = "/" + sk.name + " ";
                promptInput.setText(ins);
                promptInput.setSelection(ins.length());
                if (dlgRef[0] != null) dlgRef[0].dismiss();
                promptInput.requestFocus();
            }), lpMatch(0, 5));
        }

        dlgRef[0] = showCardDialog(I18n.t("Skills"), box);
    }

    private void openRenameSkillDialog(String oldName) {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        EditText ed = UiKit.makeInput(this, "New skill name", oldName, sp(13));
        box.addView(ed, lpMatch(0, 10));
        TextView saveBtn = UiKit.makeButton(this, I18n.t("Save & Close"), true, sp(12), 12, 8);
        box.addView(saveBtn);
        AlertDialog dlg = showCardDialog(I18n.t("Rename") + " /" + oldName, box);
        saveBtn.setOnClickListener(v -> {
            String err = state.renameSkill(oldName, ed.getText().toString());
            if (err != null) {
                toast(err);
                return;
            }
            toast("Renamed /" + oldName);
            dlg.dismiss();
            openSkillsDialog();
        });
    }

    private void fetchSyntheticModelsAsync(boolean silent) {
        if (!state.isSyntheticReady()) return;
        if (!silent) toast(I18n.t("Working…"));
        final String k = state.syntheticApiKey;
        pool.execute(() -> {
            try {
                List<String[]> list = AgentEngine.fetchSyntheticModels(k);
                ui.post(() -> {
                    state.mergeModels(list);
                    if (!silent) toast("Synthetic: " + list.size() + " models");
                    renderInputBar();
                });
            } catch (Exception e) {
                if (!silent) ui.post(() -> toast("Synthetic: " + e.getMessage()));
            }
        });
    }

    private void fetchFreeModelsAsync(boolean silent) {
        if (!silent) toast(I18n.t("Working…"));
        pool.execute(() -> {
            try {
                List<String[]> list = AgentEngine.fetchFreeOpenCodeModels();
                ui.post(() -> {
                    state.mergeModels(list);
                    if (!silent) toast("Free: " + list.size() + " models");
                    renderInputBar();
                });
            } catch (Exception e) {
                if (!silent) ui.post(() -> toast("Free models: " + e.getMessage()));
            }
        });
    }

    private void openModelsDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);

        TextView bFree = UiKit.makeButton(this, "↻ " + I18n.t("Fetch Free Models"), false, sp(11.5f), 8, 6);
        box.addView(bFree, lpMatch(0, 10));

        AlertDialog dlg = showCardDialog(I18n.t("Model"), box);
        bFree.setOnClickListener(v -> { dlg.dismiss(); fetchFreeModelsAsync(false); });
        VaioState.Session cur = state.current();
        for (int i = 0; i < state.models.size(); i++) {
            final int idx = i;
            String id = state.modelIds.get(i);
            String prov = VaioState.modelProviderLabel(id);
            box.addView(makeListItem(state.models.get(i) + "  ·  " + prov, id, cur.model == i, () -> {
                cur.model = idx;
                state.savePrefs();
                state.saveSessions();
                dlg.dismiss();
                renderAll();
            }), lpMatch(0, 6));
        }
        LinearLayout customRow = new LinearLayout(this);
        customRow.setOrientation(LinearLayout.HORIZONTAL);
        EditText ed = UiKit.makeInput(this, I18n.t("Custom model ID…"), "", sp(12.5f));
        TextView useBtn = UiKit.makeButton(this, I18n.t("Use"), true, sp(12), 12, 8);
        useBtn.setOnClickListener(v -> {
            String id = ed.getText().toString().trim();
            if (id.isEmpty()) return;
            cur.model = state.ensureModel(id);
            state.savePrefs();
            state.saveSessions();
            dlg.dismiss();
            renderAll();
        });
        LinearLayout.LayoutParams elp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        elp.setMarginEnd(dp(8));
        customRow.addView(ed, elp);
        customRow.addView(useBtn);
        box.addView(customRow, lpMatch(8, 0));
    }

    private void openSchedulerDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        EditText edTask = UiKit.makeInput(this, "Task prompt…", "", sp(12.5f));
        EditText edTime = UiKit.makeInput(this, "09:00", "09:00", sp(12.5f));
        TextView addBtn = UiKit.makeButton(this, I18n.t("Add"), true, sp(12), 12, 8);

        box.addView(edTask, lpMatch(0, 6));
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        LinearLayout.LayoutParams tlp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        tlp.setMarginEnd(dp(8));
        row.addView(edTime, tlp);
        row.addView(addBtn);
        box.addView(row, lpMatch(0, 10));

        AlertDialog dlg = showCardDialog(I18n.t("Scheduler"), box);
        addBtn.setOnClickListener(v -> {
            String txt = edTask.getText().toString().trim();
            String tm = edTime.getText().toString().trim();
            if (txt.isEmpty() || tm.isEmpty()) return;
            VaioState.Job j = new VaioState.Job();
            j.text = txt;
            j.time = tm;
            state.jobs.add(j);
            state.savePrefs();
            dlg.dismiss();
            openSchedulerDialog();
        });

        for (int i = 0; i < state.jobs.size(); i++) {
            final int idx = i;
            VaioState.Job j = state.jobs.get(i);
            LinearLayout jRow = new LinearLayout(this);
            jRow.setOrientation(LinearLayout.HORIZONTAL);
            jRow.setGravity(Gravity.CENTER_VERTICAL);
            View item = makeListItem(j.text, j.time, false, () -> {
                promptInput.setText(j.text);
                promptInput.setSelection(j.text.length());
                dlg.dismiss();
            });
            LinearLayout.LayoutParams ilp = new LinearLayout.LayoutParams(0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
            ilp.setMarginEnd(dp(6));
            jRow.addView(item, ilp);
            TextView del = UiKit.makeButton(this, I18n.t("Del"), false, sp(11.5f), 8, 6);
            del.setOnClickListener(v -> {
                state.jobs.remove(idx);
                state.savePrefs();
                dlg.dismiss();
                openSchedulerDialog();
            });
            jRow.addView(del);
            box.addView(jRow, lpMatch(0, 6));
        }
    }

    private void openFilesDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        boolean hasPerm = hasStoragePermission();
        box.addView(sectionLabel("Storage access: " + (hasPerm ? "Granted ✓" : "Required")));
        TextView permBtn = UiKit.makeButton(this, hasPerm ? "Manage file access" : "Grant file access", !hasPerm, sp(12), 12, 7);
        permBtn.setOnClickListener(v -> requestStoragePermission());
        box.addView(permBtn, lpMatch(0, 10));
        box.addView(sectionLabel(I18n.t("Working folder")));
        EditText ed = UiKit.makeInput(this, state.cwd, state.cwd, sp(12.5f));
        box.addView(ed, lpMatch(0, 8));
        TextView applyBtn = UiKit.makeButton(this, I18n.t("Save & Close"), true, sp(12), 12, 8);
        box.addView(applyBtn, lpMatch(0, 10));

        AlertDialog dlg = showCardDialog(I18n.t("Files"), box);
        applyBtn.setOnClickListener(v -> {
            String p = ed.getText().toString().trim();
            File f = new File(p);
            if (f.isDirectory()) {
                state.cwd = f.getAbsolutePath();
                state.savePrefs();
                renderInputBar();
                dlg.dismiss();
            } else {
                toast("Invalid folder");
            }
        });
        box.addView(makeListItem(I18n.t("List folder with agent"), state.cwd, false, () -> {
            String prompt = I18n.t("List the files in the current working directory.");
            promptInput.setText(prompt);
            promptInput.setSelection(prompt.length());
            dlg.dismiss();
        }), lpMatch(0, 6));
    }

    private void openSessionDialog() {
        VaioState.Session cur = state.current();
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        EditText ed = UiKit.makeInput(this, I18n.t("Session"), I18n.displayName(cur.name), sp(13));
        box.addView(ed, lpMatch(0, 8));
        TextView renBtn = UiKit.makeButton(this, I18n.t("Rename"), true, sp(12), 12, 8);
        box.addView(renBtn, lpMatch(0, 10));

        AlertDialog dlg = showCardDialog(I18n.t("Session details"), box);
        renBtn.setOnClickListener(v -> {
            String n = ed.getText().toString().trim();
            if (!n.isEmpty()) {
                cur.name = n;
                state.saveSessions();
                renderAll();
            }
            dlg.dismiss();
        });
        box.addView(makeListItem(I18n.t("Export Markdown (.md)"), cur.log.size() + " msgs", false, () -> {
            dlg.dismiss();
            exportSession(true);
        }), lpMatch(0, 6));
        box.addView(makeListItem(I18n.t("Export JSON (.json)"), "", false, () -> {
            dlg.dismiss();
            exportSession(false);
        }), lpMatch(0, 6));
        box.addView(makeListItem(I18n.t("Share chat"), "", false, () -> {
            dlg.dismiss();
            Intent send = new Intent(Intent.ACTION_SEND);
            send.setType("text/plain");
            send.putExtra(Intent.EXTRA_TEXT, state.exportMarkdown(state.active));
            startActivity(Intent.createChooser(send, I18n.t("Share chat")));
        }), lpMatch(0, 6));
        box.addView(makeListItem(I18n.t("Clear session"), "", false, () -> {
            if (!state.working) {
                state.clearSession(state.active);
                state.saveSessions();
                toast(I18n.t("Session cleared"));
                dlg.dismiss();
                renderAll();
            }
        }), lpMatch(0, 6));
    }

    private void showSessionContextDialog(int idx) {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        AlertDialog dlg = showCardDialog(I18n.displayName(state.items.get(idx).name), box);
        box.addView(makeListItem(I18n.t("Rename"), "", false, () -> {
            state.selectTab(idx);
            dlg.dismiss();
            openSessionDialog();
        }), lpMatch(0, 6));
        box.addView(makeListItem(I18n.t("Clear session"), "", false, () -> {
            if (!state.working) {
                state.clearSession(idx);
                state.saveSessions();
                toast(I18n.t("Session cleared"));
                dlg.dismiss();
                renderAll();
            }
        }), lpMatch(0, 6));
        box.addView(makeListItem(I18n.t("Delete session"), "", false, () -> {
            if (!state.working) {
                state.deleteSession(idx);
                state.saveSessions();
                toast(I18n.t("Session deleted"));
                dlg.dismiss();
                renderAll();
            }
        }), lpMatch(0, 6));
    }

    private void openLanguageDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        AlertDialog dlg = showCardDialog(I18n.t("Language"), box);
        for (int i = 0; i < I18n.LANG_CODES.length; i++) {
            final String code = I18n.LANG_CODES[i];
            box.addView(makeListItem(I18n.LANG_NAMES[i], code.toUpperCase(Locale.US), code.equals(I18n.getLang()), () -> {
                I18n.setLang(code);
                state.savePrefs();
                dlg.dismiss();
                renderAll();
            }), lpMatch(0, 5));
        }
    }

    private void exportSession(boolean md) {
        try {
            String ts = new SimpleDateFormat("yyyyMMdd-HHmmss", Locale.US).format(new Date());
            String name = "vaio-" + ts + (md ? ".md" : ".json");
            File dir = getExternalFilesDir(null);
            if (dir == null) dir = getFilesDir();
            File out = new File(dir, name);
            String data = md ? state.exportMarkdown(state.active) : state.exportJson(state.active);
            try (FileOutputStream fos = new FileOutputStream(out)) {
                fos.write(data.getBytes(StandardCharsets.UTF_8));
            }
            toast(I18n.t("Saved: ") + out.getName());
        } catch (Exception e) {
            toast("Export failed: " + e.getMessage());
        }
    }

    private TextView sectionLabel(String s) {
        TextView tv = new TextView(this);
        tv.setText(s);
        tv.setTextColor(UiKit.COL_PURPLE);
        tv.setTypeface(Typeface.DEFAULT_BOLD);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(12));
        tv.setPadding(0, dp(2), 0, dp(4));
        return tv;
    }

    private LinearLayout makeListItem(String title, String sub, boolean selected, Runnable onClick) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.VERTICAL);
        row.setBackground(UiKit.roundBox(this, selected ? UiKit.COL_CARD : UiKit.COL_BG,
            selected ? UiKit.COL_PURPLE : UiKit.COL_LINE, 8));
        row.setPadding(dp(12), dp(8), dp(12), dp(8));
        TextView t = new TextView(this);
        t.setText(title);
        t.setTextColor(UiKit.COL_TEXT);
        t.setTypeface(Typeface.DEFAULT_BOLD);
        t.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(13));
        row.addView(t);
        if (sub != null && !sub.isEmpty()) {
            TextView s = new TextView(this);
            s.setText(sub);
            s.setTextColor(UiKit.COL_DIM);
            s.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp(11.5f));
            row.addView(s);
        }
        row.setOnClickListener(v -> onClick.run());
        return row;
    }

    private LinearLayout.LayoutParams lpMatch(int topDp, int botDp) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(topDp);
        lp.bottomMargin = dp(botDp);
        return lp;
    }

    private void copyText(String txt) {
        ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
        if (cm != null) cm.setPrimaryClip(ClipData.newPlainText("Vaio Agent", txt));
    }

    private void openUrl(String url) {
        try {
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
        } catch (Exception e) {
            toast("Cannot open link: " + url);
        }
    }

    private void toast(String msg) {
        Toast.makeText(this, msg, Toast.LENGTH_SHORT).show();
    }
}
