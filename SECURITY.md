# Güvenlik Politikası

FERMAN ajanı uç noktalarda en yüksek yetkiyle (Windows'ta SYSTEM, Linux'ta root) çalışır. Bu nedenle güvenlik açıklarını çok ciddiye alıyoruz.

## Açık bildirme

Güvenlik açıklarını **herkese açık issue olarak bildirmeyin.** Bunun yerine GitHub'ın gizli bildirim özelliğini kullanın:

1. Deponun **Security** sekmesine gidin.
2. **Report a vulnerability** düğmesine tıklayın.
3. Açığı, nasıl tekrarlanacağını ve olası etkisini anlatın.

Bildiriminizi 7 gün içinde yanıtlamayı hedefliyoruz. Düzeltme yayınlanana kadar açığın ayrıntılarını paylaşmamanızı rica ediyoruz.

## Desteklenen sürümler

Proje henüz v0.1 öncesindedir. Güvenlik düzeltmeleri yalnızca `main` dalına yapılır.

## Güvenlik tasarımı ilkeleri

- Ajan ile sunucu arasındaki tüm trafik mTLS ile şifrelenir; sertifikaları FERMAN'ın kendi iç sertifika otoritesi üretir.
- Ajan güncellemeleri ve dağıtılan paketler FERMAN'ın Ed25519 anahtarıyla imzalanır. Ajan, bu imzayı doğrulayamadığı hiçbir şeyi çalıştırmaz; yalnızca Windows Authenticode imzasına güvenmez.
- Linux paketleri ve apt deposu FERMAN'ın GPG anahtarıyla imzalanır.
- Konsoldaki her işlem denetim kaydına yazılır.
