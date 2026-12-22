# Vaio Agent — Debian 12 / antiX (`i386`) Kurulum Notları — by Tayfun Tuna

Sony Vaio P (Intel Atom Z5xx, 32-bit `i386`, Debian 12 Bookworm tabanlı antiX) için statik olarak derlenmiş (`CGO_ENABLED=0`, `GOARCH=386`, `GO386=sse2`) Linux sürümüdür. Ek kütüphane gerektirmez.

## İçerik
- `vaio_agent` — Çalıştırılabilir statik Linux `i386` ikili dosyası
- `install.sh` — Sistemi kurma betiği (root ile `/usr/local/bin`, kullanıcı ile `~/.local/bin`)
- `uninstall.sh` — Kaldırma betiği
- `vaio-agent.desktop` — antiX uygulama menüsü kısayolu
- `vaio-icon.png` — Uygulama ikonu
- `config.example.json` — Örnek yapılandırma dosyası
- `build-debian.ps1` — Windows'tan tekrar Debian/antiX build alma betiği

## antiX Üzerinde Çalıştırma

Bu `debian` klasörünü (veya `vaio-agent-debian-i386-v*.tar.gz` arşivini) antiX'e kopyala:

```sh
tar -xzf vaio-agent-debian-i386-v1.0.4.tar.gz
chmod +x vaio_agent install.sh uninstall.sh
```

### Doğrudan çalıştırma
```sh
./vaio_agent --web   # Gömülü Web arayüzü (tarayıcıyı xdg-open ile açar)
./vaio_agent --cli   # Terminal modu
```

### Sisteme kurma (isteğe bağlı)
```sh
./install.sh         # Kullanıcı için ~/.local/bin içine kurar
# veya sistem geneli:
sudo ./install.sh    # /usr/local/bin içine kurar
```

## API Anahtarı ve Ayarlar
- API anahtarı `~/.config/vaio-agent/api_key` dosyasında `0600` (sadece kullanıcı okuyabilir) izniyle saklanır.
- İstersen `OPENCODE_API_KEY`, `OPENCODE_BASE_URL` ve `OPENCODE_MODEL` ortam değişkenlerini kullanabilir ya da `vaio_agent` dosyasının yanına `config.json` koyabilirsin.
- Web arayüzü yalnızca `127.0.0.1` üzerinde rastgele bir portta çalışır ve çıkış için terminalde `Ctrl+C` yapılır.

## Yeniden Build Alma (Windows)
```powershell
.\debian\build-debian.ps1
```
