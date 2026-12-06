# WP CLI: Fedora ve Ubuntu kurulumu

Updated: 2026-12-06T20:28:06+00:00

Tek seferlik APT/RPM depo kurulumu için [GitHub dağıtım rehberini](GITHUB.md) kullanın. Depo eklendikten sonra sudo apt install wp-cli veya sudo dnf install wp-cli yeterlidir.

Updated: 2026-12-06T20:04:21+00:00

Kurulum ve kaldırma Ubuntu 24.04 ve Fedora 44 konteynerlerinde doğrulandı. Taşınabilir kurulum ve verilen kaynaktan çevrimdışı derleme de geçti. GNOME görünümü ve gerçek WhatsApp hesabı davranışı kullanıcı testidir.

Updated: 2026-12-06T19:59:30+00:00

Paketler Linux x86_64 (Intel/AMD 64 bit) içindir. ARM cihazlarda bu binary kullanılamaz. Statik musl derlemesi sayesinde Fedora ve Ubuntu için aynı çalıştırılabilir dosya kullanılır. Go, Rust, Node veya tarayıcı kurmak gerekmez.

## Ubuntu

```sh
sudo apt install ./wp-cli_0.1.1-1_amd64.deb
wp-cli
```

## Fedora

```sh
sudo dnf install ./wp-cli-0.1.1-1.x86_64.rpm
wp-cli
```

Paket yöneticisi Wayland panosu için wl-clipboard, dosya açmak için xdg-utils yardımcılarını önerebilir. Uygulama mesajlaşmak için bu yardımcıları zorunlu tutmaz. Masaüstü bildirimleri mevcut kullanıcı D-Bus oturumunu kullanır.

## Sudo olmadan, iki dağıtımda da

```sh
tar -xzf wp-cli-0.1.1-linux-amd64.tar.gz
cd wp-cli-0.1.1-linux-amd64
./install.sh
wp-cli
```

Kurucu varsayılan olarak ~/.local/bin/wp-cli oluşturur. Bu klasör PATH içinde değilse kurucunun gösterdiği export satırını kabuk başlangıç dosyana ekle. Mevcut, kurucuya ait olmayan bir komutun üzerine yazılmaz. Tekrar kurulum yalnızca makbuzdaki özeti eşleşen önceki kurulumun üzerine yapılır. Kaldırmak için ~/.local/share/wp-cli/uninstall.sh kullan. Sistem paketini kaldırmak için apt remove wp-cli veya dnf remove wp-cli kullanılır. Kişisel veriler korunur.

## İlk açılış ve ekip kullanımı

`wp-cli` önce 1,3 saniyelik darkorchid Vural animasyonunu gösterir, ardından WhatsApp arayüzünü açar. Telefonda WhatsApp > Bağlı cihazlar > Cihaz bağla yolundan QR kodunu tara. Sonraki açılışlarda aynı kullanıcının kayıtlı oturumu kullanılır. Ctrl+G yardım, Ctrl+Q çıkış, Ctrl+F sohbet arama.

Her ekip üyesi kendi Linux kullanıcı hesabında kendi WhatsApp hesabını eşleştirir. Bir kişi farklı bilgisayarlarda aynı hesabı kullanmak isterse her bilgisayarı telefonundan ayrıca bağlar. Paket yalnızca programı içerir; oturum anahtarlarını, rehberi veya mesajları başka bilgisayara kopyalamaz. Ortak hesap, merkezi ekip sunucusu ve toplu mesaj özelliği yoktur.

```sh
wp-cli --intro-only    # yalnızca animasyonu önizle, hesap açılmaz
wp-cli --no-intro      # animasyonu bu açılışta atla
wp-cli --offline      # kaydedilmiş geçmişi bağlantı kurmadan aç
wp-cli doctor         # yerel yardımcıları kontrol et
wp-cli version
```

WP_CLI_NO_INTRO=1 animasyonu ortam değişkeniyle kapatır. NO_COLOR animasyon renklerini kapatır. Küçük veya yönlendirilmiş terminallerde animasyon atlanır. Yeni ayarlarda darkorchid vurgu kullanılır; mevcut kişisel renk ayarları korunur.

Program gayriresmî bir istemcidir. Canlı hesap davranışı kullanıcı tarafından doğrulanmalıdır; SECURITY.md içindeki kullanım koşulları ve düz metin yerel depolama açıklamasını okuyun. Ekip içinde dağıtırken lisansları ve eşleşen source.tar.gz arşivini koruyun. Sistem paketlerinde kaynak /usr/share/doc/wp-cli/source.tar.gz içindedir; taşınabilir dağıtımla birlikte de verilir.

## Kaynaktan yeniden üretme

Kaynak arşivini aç, Go 1.27.4 ve GCC hazırken `scripts/bootstrap-packaging.sh` çalıştır. Bu betik sistem paketleri kurmadan proje içinde sabitlenmiş musl 1.2.6 ve nFPM 2.49.0 araçlarını hazırlar. `GOPROXY=off GOFLAGS=-mod=vendor scripts/build-portable.sh` statik binary üretir. Kaynak içinde musl arşivi de verilir; bootstrap bunu yeniden indirmez. Paket üretmek için Git checkout içinde `WP_CLI_VERSION=0.1.1 scripts/package.py` çalıştır. Yayın paketleyicisi git ls-files yerine git archive HEAD kullanır; temiz ve commit edilmiş kaynak gerektirir. Rust yalnızca animasyon karelerini değiştirmek için gereklidir: `scripts/rebuild-intro.sh`.
