package com.tayfuntuna.vaioagent;

import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Color;
import android.graphics.LinearGradient;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.Shader;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.widget.EditText;
import android.widget.TextView;

public final class UiKit {
    public static final int COL_BG         = Color.parseColor("#08070D");
    public static final int COL_SIDE       = Color.parseColor("#111119");
    public static final int COL_INPUT      = Color.parseColor("#191921");
    public static final int COL_CARD       = Color.parseColor("#21202D");
    public static final int COL_HOVER      = Color.parseColor("#242131");
    public static final int COL_TAB_ON     = Color.parseColor("#13121C");
    public static final int COL_LINE       = Color.parseColor("#2D2C39");
    public static final int COL_LINE_INPUT = Color.parseColor("#5E5B6B");
    public static final int COL_PURPLE     = Color.parseColor("#C8A4FF");
    public static final int COL_PURPLE_HI  = Color.parseColor("#D5BEFF");
    public static final int COL_PURPLE_INK = Color.parseColor("#10091B");
    public static final int COL_TEXT       = Color.parseColor("#F6F5FC");
    public static final int COL_DIM        = Color.parseColor("#A9A7BA");
    public static final int COL_GREEN      = Color.parseColor("#76EFAD");
    public static final int COL_AMBER      = Color.parseColor("#EDBD72");
    public static final int COL_RED        = Color.parseColor("#FF8090");
    public static final int COL_USER_BG    = Color.parseColor("#252236");
    public static final int COL_USER_LINE  = Color.parseColor("#3C3754");
    public static final int COL_BOT_BG     = Color.parseColor("#14131D");
    public static final int COL_BOT_LINE   = Color.parseColor("#2B2938");

    public static int dp(Context ctx, float v) {
        return Math.round(TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, ctx.getResources().getDisplayMetrics()));
    }

    public static GradientDrawable roundBox(Context ctx, int fill, int stroke, float radiusDp) {
        GradientDrawable d = new GradientDrawable();
        d.setColor(fill);
        d.setCornerRadius(dp(ctx, radiusDp));
        if (stroke != Color.TRANSPARENT) {
            d.setStroke(Math.max(1, dp(ctx, 1)), stroke);
        }
        return d;
    }

    public static TextView makeButton(Context ctx, String label, boolean primary, float textSp, int padH, int padV) {
        TextView tv = new TextView(ctx);
        tv.setText(label);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, textSp);
        tv.setGravity(Gravity.CENTER);
        tv.setSingleLine(true);
        tv.setPadding(dp(ctx, padH), dp(ctx, padV), dp(ctx, padH), dp(ctx, padV));
        if (primary) {
            tv.setTextColor(COL_PURPLE_INK);
            tv.setTypeface(Typeface.DEFAULT_BOLD);
            tv.setBackground(roundBox(ctx, COL_PURPLE, Color.TRANSPARENT, 8));
        } else {
            tv.setTextColor(COL_TEXT);
            tv.setBackground(roundBox(ctx, COL_CARD, COL_LINE_INPUT, 8));
        }
        tv.setClickable(true);
        tv.setFocusable(true);
        return tv;
    }

    public static TextView makeGhostButton(Context ctx, String label, int color, float textSp, int padH, int padV) {
        TextView tv = new TextView(ctx);
        tv.setText(label);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, textSp);
        tv.setTextColor(color);
        tv.setGravity(Gravity.CENTER_VERTICAL | Gravity.START);
        tv.setSingleLine(true);
        tv.setPadding(dp(ctx, padH), dp(ctx, padV), dp(ctx, padH), dp(ctx, padV));
        tv.setClickable(true);
        tv.setFocusable(true);
        return tv;
    }

    public static EditText makeInput(Context ctx, String hint, String initial, float textSp) {
        EditText et = new EditText(ctx);
        et.setHint(hint);
        et.setHintTextColor(COL_DIM);
        et.setText(initial != null ? initial : "");
        et.setTextColor(COL_TEXT);
        et.setTextSize(TypedValue.COMPLEX_UNIT_SP, textSp);
        et.setBackground(roundBox(ctx, COL_INPUT, COL_LINE_INPUT, 8));
        et.setPadding(dp(ctx, 10), dp(ctx, 8), dp(ctx, 10), dp(ctx, 8));
        return et;
    }

    public static View makeDivider(Context ctx, boolean horizontal) {
        View v = new View(ctx);
        v.setBackgroundColor(COL_LINE);
        if (horizontal) {
            v.setMinimumHeight(Math.max(1, dp(ctx, 1)));
        } else {
            v.setMinimumWidth(Math.max(1, dp(ctx, 1)));
        }
        return v;
    }

    public static final class VaioLogoView extends View {
        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Path path = new Path();

        public VaioLogoView(Context ctx) {
            super(ctx);
        }

        @Override
        protected void onDraw(Canvas canvas) {
            float w = getWidth();
            float h = getHeight();
            if (w <= 0 || h <= 0) return;
            paint.setShader(new LinearGradient(0, 0, w, h,
                Color.parseColor("#E9CEFF"), Color.parseColor("#A771E7"), Shader.TileMode.CLAMP));
            path.reset();
            path.moveTo(0, 0);
            path.lineTo(w * 0.29f, 0);
            path.lineTo(w * 0.50f, h * 0.64f);
            path.lineTo(w * 0.72f, 0);
            path.lineTo(w, 0);
            path.lineTo(w * 0.64f, h);
            path.lineTo(w * 0.36f, h);
            path.close();
            canvas.drawPath(path, paint);
        }
    }
}
