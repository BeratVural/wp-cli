# PROJECT — Native WhatsApp Terminal Client

## 1. Projenin amacı

Linux üzerinde günlük kişisel kullanım için hızlı, hafif, güvenli, tamamen terminal tabanlı ve klavye öncelikli bir WhatsApp istemcisi geliştireceğiz.

Linux üzerinde resmî bir native WhatsApp masaüstü istemcisinin bulunmaması ve günlük iş akışımın büyük ölçüde terminal içerisinde gerçekleşmesi nedeniyle WhatsApp kullanımımı terminale taşımak istiyorum.

Bu proje ticari bir ürün, bot, mesaj otomasyon platformu veya SaaS olmayacaktır. Öncelikli hedef, tek kullanıcılı ve günlük kullanıma uygun bir WhatsApp istemcisi geliştirmektir.

## 2. Kaynak proje

Aşağıdaki açık kaynak projeyi temel al:

https://github.com/PalWorks/whatscli

Projeyi yerel çalışma dizinine klonla ve upstream bağlantısını koruyarak ayrı bir geliştirme branch'i oluştur.

- Mevcut lisansı ve kaynak kod atıflarını koru.
- Mevcut çalışan fonksiyonları yeniden yazma.
- WhatsApp protokol entegrasyonunu sıfırdan geliştirme.
- Mevcut mimariyi mümkün olduğunca koru.
- Çalışan bağımlılıkları gerekmedikçe değiştirme.
- Onay almadan GitHub üzerinde public repository oluşturma veya kod yükleme.
- Upstream güncellemelerinin gelecekte entegre edilebilmesini kolaylaştır.

## 3. Hedef ortam

- İşletim sistemi: Ubuntu Linux
- Masaüstü ortamı: GNOME
- Görüntü protokolü: Wayland
- Kullanım biçimi: Terminal ve klavye öncelikli
- Terminal renk şeması: Ağırlıklı olarak monokrom ve koyu tema
- Öncelikli mimari: Linux x86_64

İlk aşamada yalnızca mevcut cihazım için çalışması yeterlidir.

## 4. Teknik prensipler

Mevcut projenin Go, whatsmeow, tview ve SQLite altyapısını koru.

Kesinlikle kullanma:

- Electron
- Chromium
- Headless browser
- Playwright
- Selenium
- WebView
- Node.js tabanlı yardımcı servisler
- Haricî backend servisleri
- Telemetri ve analitik servisleri

Uygulama mümkün olduğunca tek bir executable binary olarak çalışmalıdır.

Event-driven, non-blocking ve düşük kaynak tüketimli bir çalışma modeli benimse. Sürekli polling yerine olay tabanlı mekanizmalar kullan.

Overengineering yapma. Kullanılmayacak özellikler için soyutlama katmanları oluşturma.

## 5. UI/UX tasarım sistemi

Uygulamanın görsel karakteri Codex CLI, Lazygit ve modern minimalist terminal uygulamalarından ilham almalıdır.

Tasarım prensipleri:

- Ultra minimalist
- Monokrom
- Klavye öncelikli
- Yüksek bilgi yoğunluğu
- Gereksiz animasyon içermeyen
- Düşük görsel gürültü
- Terminalin kendi renk şemasıyla uyumlu
- Responsive terminal yerleşimi
- Unicode ve Türkçe karakter desteği
- Gerekli yerlerde ASCII fallback

Yoğun renk kullanımından, büyük ASCII logolardan, kalın çerçevelerden ve gereksiz dekoratif bileşenlerden kaçın.

Renkleri yalnızca semantik anlam taşıdığında kullan:

- Yeşil: Başarılı bağlantı
- Kırmızı: Hata
- Sarı: Bağlantı veya senkronizasyon uyarısı
- Gri: İkincil bilgiler

Terminal temasının foreground ve background renklerini mümkün olduğunca miras al.

### Ana arayüz

İki panelli bir yapı oluştur veya mevcut yapıyı bu doğrultuda iyileştir.

Sol panel:

- Sohbet listesi
- Kişi ve grup isimleri
- Son mesaj önizlemesi
- Okunmamış mesaj sayısı
- Mesaj zamanı
- Sohbet arama alanı

Sağ panel:

- Aktif sohbet başlığı
- Mesaj geçmişi
- Tarih ayrımları
- Gönderen bilgisi
- Mesaj durumları
- Mesaj yazma alanı
- Yanıtlanan mesaj önizlemesi

Alt durum çubuğu:

- Bağlantı durumu
- Senkronizasyon durumu
- Bağlama göre değişen klavye kısayolları

Terminal genişliği yetersiz olduğunda tek panelli navigasyona geçilebilmelidir.

Mesajları büyük kutular içerisine yerleştirmek yerine okunabilir, kompakt ve doğal bir terminal mesaj akışı tercih et.

## 6. Klavye navigasyonu

Mevcut klavye kısayollarını incele. Çakışma olmadığından emin olarak aşağıdaki hedeflere uygun bir navigasyon sistemi oluştur.

- Tab / Shift+Tab: Paneller arası geçiş
- Yukarı / Aşağı: Liste navigasyonu
- Enter: Sohbet açma veya mesaj gönderme
- Shift+Enter veya uyumlu alternatif: Yeni satır
- Ctrl+K: Komut paleti
- Ctrl+F: Arama
- Ctrl+U: Dosya ekleme
- Ctrl+R: Mesaja yanıt verme
- Ctrl+N: Yeni sohbet
- Ctrl+L: Arayüzü yeniden çizme
- Esc: Geri dönme
- Ctrl+G: Yardım
- Ctrl+Q: Uygulamadan güvenli çıkış

Terminal emülatörleri arasındaki tuş kodu farklılıklarını dikkate al.

Metin yazma sırasında navigasyon komutlarının yanlışlıkla tetiklenmesini engelle.

## 7. Fonksiyonel gereksinimler

Aşağıdaki özelliklerin upstream projede bulunup bulunmadığını belirle. Mevcut özellikleri koru, sorunlu olanları düzelt, eksik ve gerekli olanları ekle.

### Hesap ve bağlantı

- QR kod ile cihaz eşleştirme
- Kalıcı oturum yönetimi
- Otomatik yeniden bağlantı
- İnternet kesintisi yönetimi
- Bağlantı durumunun gerçek zamanlı gösterilmesi
- Güvenli logout
- Gereksiz tekrar eşleştirmelerin önlenmesi

### Mesajlaşma

- Mesaj gönderme ve alma
- Bireysel sohbetler
- Grup sohbetleri
- Mesaj geçmişi
- Mesaj yanıtlama
- Mesaj düzenleme
- Mesaj silme
- Mesaj reaksiyonları
- Mesaj kopyalama
- İletildi ve okundu durumları
- Yazıyor göstergesi
- Türkçe ve Unicode desteği
- Çok satırlı mesaj yazma
- Taslak mesajların korunması
- SQLite tabanlı mesaj arama

### Medya

- Fotoğraf gönderme ve alma
- Video gönderme ve alma
- Belge gönderme ve alma
- Sesli mesajları indirme ve oynatma
- Dosya yolu üzerinden attachment ekleme
- Medya dosyalarını isteğe bağlı indirme
- İndirilen dosyaları sistemin varsayılan uygulamasıyla açma

Wayland clipboard entegrasyonunu değerlendir. Mümkünse görsellerin ve dosyaların doğrudan clipboard üzerinden gönderilmesini destekle.

Terminal içerisinde video oynatıcı veya karmaşık medya görüntüleyici geliştirme. Gerektiğinde sistem uygulamalarından yararlan.

## 8. Linux entegrasyonu

GNOME ve Wayland ile uyumlu native Linux entegrasyonu sağla.

- XDG Base Directory Specification uyumluluğu
- D-Bus üzerinden masaüstü bildirimleri
- Wayland uyumlu clipboard
- xdg-open ile medya ve belge açma
- Terminal üzerinden kolay çalıştırma
- İsteğe bağlı systemd user service

Terminal kapatıldığında mesaj alabilen bir arka plan modu değerlendir.

Mevcut mimari bunu kolaylaştırmıyorsa aynı binary üzerinden daemon ve TUI çalışma modları tasarla. Unix Domain Socket kullanımı yalnızca gerçekten gerekliyse tercih edilsin.

Bir daemon çalışırken ikinci bir WhatsApp bağlantısı veya aynı oturum veritabanına kontrolsüz eşzamanlı erişim oluşturma.

Herhangi bir servis otomatik olarak etkinleştirilmeden önce kullanıcı onayı alınmalıdır.

## 9. CLI komutları

Mevcut komut yapısını incele ve mümkün olduğunca koru. Aşağıdaki kullanıcı deneyimini hedefle:

- `wa`: İnteraktif terminal arayüzünü başlat
- `wa login`: Cihaz eşleştirme
- `wa logout`: Oturumu kapat
- `wa status`: Bağlantı durumunu göster
- `wa version`: Sürüm bilgisi
- `wa doctor`: Sistem ve bağımlılık kontrolü
- `wa config`: Yapılandırma bilgisi
- `wa help`: Yardım

`wa` ismi geçici çalıştırılabilir komut adıdır. Sistemde mevcut bir komutla çakışıyorsa üzerine yazma.

Toplu mesaj gönderme, otomatik mesajlaşma, scraping ve bot özellikleri geliştirme.

## 10. Güvenlik ve gizlilik

Bu uygulama kişisel WhatsApp mesajlarımı ve oturum bilgilerimi işleyeceğinden güvenlik temel gereksinimdir.

- WhatsApp oturum bilgilerini koru.
- Hassas veri dizinlerinde 0700 izinleri kullan.
- Hassas dosyalarda 0600 izinleri kullan.
- Oturum anahtarlarını, telefon numaralarını ve mesaj içeriklerini loglama.
- Crash report içerisinde hassas veri bulundurma.
- Yerel verileri üçüncü taraf servislere gönderme.
- Hiçbir telemetri mekanizması ekleme.
- Mesaj içeriklerinin terminal kontrol dizileriyle komut veya arayüz manipülasyonu yapmasını engelle.
- Dosya yolu manipülasyonu ve command injection risklerini önle.
- Medya dosyalarını otomatik çalıştırma.
- Bildirimlerde mesaj önizlemesini kapatabilme seçeneği sun.

SQLite veritabanı ve WhatsApp session storage için at-rest encryption seçeneklerini değerlendir. GNOME Secret Service ve SQLCipher uyumluluğunu araştır.

Şifreleme uygulaması güvenilir ve test edilebilir değilse özel bir kriptografik mekanizma tasarlama. Mevcut güvenlik seviyesini açıkça raporla.

Gerçek WhatsApp hesabımı, mesajlarımı ve session verilerimi test fixture olarak kullanma.

Gerçek hesap eşleştirmesi ve mesaj gönderimi yalnızca benim açık onayımla gerçekleştirilebilir.

WhatsApp'ın gayriresmî istemcilere ilişkin kullanım koşulları ve hesap kısıtlama riskini dokümante et. Bu kısıtlamaları aşmaya yönelik mekanizmalar geliştirme.

## 11. Performans hedefleri

Öncelik düşük kaynak tüketimi ve hızlı tepki süresidir.

Hedef metrikler:

- Sıcak TUI başlangıcı: 150 ms altında
- Boşta CPU kullanımı: Ortalama %1 altında
- Boşta RSS bellek kullanımı: Mümkünse 50 MB altında
- Klavye etkileşim gecikmesi: 50 ms altında
- Yerel sohbet araması: Tipik kullanımda 100 ms altında

Bu değerler optimizasyon hedefleridir, garanti değildir.

Ölçüm yapmadan performans sonucu raporlama.

İlk senkronizasyon, medya aktarımı ve ağ gecikmesi gibi işlemleri normal idle performansından ayrı değerlendir.

Gereksiz ekran yenilemelerini, goroutine birikimlerini, memory leak'leri, kontrolsüz cache büyümesini ve database lock problemlerini incele.

## 12. Geliştirme fazları

Projeyi yalnızca iki ana fazda geliştir. Gereksiz ara fazlar oluşturma.

### PHASE 1 — Functional & Visual Foundation

- Upstream projeyi klonla.
- Lisansı, mimariyi ve bağımlılıkları incele.
- Baseline build ve test çalıştır.
- Mevcut özelliklerin envanterini çıkar.
- Kritik hataları tespit et ve düzelt.
- Minimalist TUI tasarımını uygula.
- Klavye navigasyonunu düzenle.
- Sohbet ve mesajlaşma deneyimini iyileştir.
- Temel Linux entegrasyonunu doğrula.
- Sentetik verilerle fonksiyonel testleri gerçekleştir.
- Çalıştırılabilir binary oluştur.

Bu faz sonunda gerçek hesap eşleştirmesi için hazır, temel fonksiyonları çalışan bir uygulama elde edilmelidir.

### PHASE 2 — Daily Driver & Hardening

- Eksik günlük kullanım özelliklerini tamamla.
- Medya ve clipboard entegrasyonunu geliştir.
- Masaüstü bildirimlerini tamamla.
- Gerekliyse arka plan çalışma modunu ekle.
- Güvenlik iyileştirmelerini gerçekleştir.
- Performans ölçümleri ve optimizasyonlar yap.
- Hata yönetimini iyileştir.
- Bağlantı kesintisi senaryolarını test et.
- Kurulum ve kaldırma mekanizmalarını hazırla.
- Dokümantasyonu tamamla.

Bu faz sonunda uygulama kişisel günlük kullanıma hazır olmalıdır.

## 13. Test ve kabul kriterleri

Mümkün olduğunca mevcut upstream test altyapısını kullan.

Aşağıdaki kontrolleri gerçekleştir:

- `go test ./...`
- Race condition testleri
- `go vet ./...`
- Bağımlılık güvenlik taraması
- Build doğrulaması
- Terminal yeniden boyutlandırma testleri
- Unicode ve Türkçe karakter testleri
- Bağlantı kesintisi simülasyonu
- Veritabanı bütünlük testleri
- Oturum kalıcılığı testleri
- Klavye navigasyon testleri
- Bellek ve CPU benchmarkları
- Güvenli kapanış testleri
- Terminal kontrol karakteri sanitization testleri

Gerçek WhatsApp bağlantısı gerektiren testleri diğer testlerden ayır. Çalıştırılmamış testleri başarılı olarak raporlama.

## 14. Çalışma biçimi

Sen bu projenin senior software engineer, systems engineer ve terminal UX engineer rollerini üstleneceksin.

Yalnızca öneri veya örnek kod üretmekle kalma. Çalışma dizininde gerekli dosyaları oluştur, mevcut kodu değiştir, projeyi derle ve test et.

Önce mevcut kod tabanını incele. Çalışan kodu sebepsiz yere yeniden yazma.

Kritik olmayan teknik kararları bağımsız şekilde al. Küçük detaylar için sürekli onay isteme.

Sistem genelinde paket kurma, mevcut kullanıcı verilerini değiştirme, gerçek hesap eşleştirme ve servis etkinleştirme gibi işlemler için onay al.

Her anlamlı geliştirme grubundan sonra uygun Git commit oluştur. Başarısız değişikliklerin geri alınabilmesini sağla.

Sahte fonksiyonlar, placeholder implementasyonlar ve çalışmayan özellikler bırakma.

## 15. Nihai çıktılar

Proje sonunda aşağıdaki çıktıları hazırla:

- Çalıştırılabilir Linux binary
- Yerel kullanıcı kurulum scripti
- Kaldırma scripti
- README.md
- ARCHITECTURE.md
- SECURITY.md
- TEST-REPORT.md
- BENCHMARK.md
- UPSTREAM.md
- Örnek yapılandırma dosyası
- Gerekliyse systemd user service dosyası

Nihai rapor içerisinde:

- Upstream projeden korunan özellikler
- Eklenen özellikler
- Düzeltilen hatalar
- Değiştirilen mimari bileşenler
- Test sonuçları
- Performans ölçümleri
- Güvenlik durumu
- Bilinen sınırlamalar
- Kullanım ve kurulum komutları

yer almalıdır.

## 16. Başlangıç talimatı

Şimdi geliştirmeye başla.

Öncelikle mevcut sistem ortamını kontrol et, upstream repository'yi incele ve baseline build gerçekleştir.

Ardından kısa bir teknik değerlendirme oluştur ve doğrudan Phase 1 implementasyonuna geç.

Sadece plan üretip durma. Güvenli ve bağımsız olarak ilerleyebileceğin bütün geliştirme işlemlerini gerçekleştir.

Temel önceliklerimiz sırasıyla:

1. Stabilite
2. Güvenlik
3. Kullanılabilirlik
4. Performans
5. Görsel kalite

Kişisel kullanıma yönelik, sade, hızlı ve güvenilir bir daily-driver WhatsApp terminal istemcisi oluştur.