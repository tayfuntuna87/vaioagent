# Vaio Agent — Android (Android 10+ / API 29–34) — by Tayfun Tuna

Android telefon, tablet ve minik ekranlı cihazlar (**480×640** dahil, dikey ve yatay) için **saf yerel Android** (WebView yok, Electron yok) Vaio Agent sürümüdür.

## Özellikler
- **Android 10 ve ötesi (`minSdk 29`, `targetSdk 34`)**
- **Tam Uyarlanabilir Arayüz**:
  - **Tablet (≥ 640dp):** Kalıcı açılır/kapanır sol kenar çubuğu, tam sekme çubuğu, yatay preset düğmeleri.
  - **Telefon (dikey/yatay):** Kaydırmalı çekmece kenar çubuğu, kompakt üst bar, klavye açılınca otomatik yeniden boyutlanma (`adjustResize`), döndürmede sohbeti kaybetmeyen canlı reflow.
  - **480×640 Minik Ekran (dikey ve yatay):** Otomatik kompakt mod — dar ekranlarda dikey preset dizilimi, kısa ekranlarda yer açmak için hero görselini otomatik gizleme, tüm diyaloglarda kaydırılabilir kart yapısı.
- **Tam Özellik Eşitliği:** OpenCode Go API + yerel araçlar (`list_dir`, `read_file`, `write_file`, `run_shell`), çoklu sekmeler, kalıcı oturumlar, seçilebilir yerel Markdown biçimlendirme, Odak Modu, 10 dil (Arapça RTL dahil), `75%–175%` arayüz ölçekleme, Markdown/JSON dışa aktarma + Android Paylaşım menüsü ve **Güncellemeleri kontrol et** (GitHub Releases).

## Derleme (Windows)
`C:\Antigravity\jdk-17` ve `C:\Antigravity\android-sdk` (API 34 + build-tools 34.0.0) ile:
```powershell
powershell -ExecutionPolicy Bypass -File .\android\build-android.ps1
```
Çıktı: `android\vaio-agent-android-v1.1.0.apk`
