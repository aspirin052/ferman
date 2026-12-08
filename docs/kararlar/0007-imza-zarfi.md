# 0007 — Ed25519 imza biçimi ve anahtar düzeni

**Durum:** Önerildi · **Tarih:** 2026-12-08

## Bağlam

Karar 0004, her sürümün ve dağıtılan her paketin FERMAN'ın kendi Ed25519 anahtarıyla imzalanmasını ve ajanın doğrulayamadığı hiçbir şeyi çalıştırmamasını şart koşuyor. İmzanın nasıl saklanacağı, neyi kapsayacağı ve anahtarın nasıl yönetileceği belirlenmeliydi. Paketler yüzlerce MB olabilir (Office, sürücüler); imzalama ve doğrulama dosyayı belleğe almadan yapılmalı.

## Karar

1. **Ayrık imza dosyası.** Her dosyanın yanında `DOSYA.sig` adlı küçük bir JSON zarfı bulunur. Zarf; biçim adını (`ferman-sig-v1`), anahtar kimliğini, imzalı içeriği (payload) ve imzayı taşır.
2. **İmzalanan içerik:** dosya adı, sürüm, SHA-256 özeti, boyut ve imza zamanı. Ed25519 imzası `FERMAN-ARTIFACT-SIGNATURE-V1\0` önekiyle birlikte payload baytlarının üzerine atılır. Önek, aynı anahtarın ileride başka amaçla (ör. sunucu komutları) attığı imzaların paket imzası yerine kullanılmasını engeller.
3. **Doğrulama sırası:** önce imza, sonra yalnızca imzalı baytlar ayrıştırılır, sonra dosyanın boyutu ve özeti karşılaştırılır. Bilinmeyen alan, bilinmeyen biçim, bilinmeyen anahtar: reddedilir.
4. **Ad ve sürüm denetimi çağıranın işidir.** Ajan, payload'daki adın istediği dosya olduğunu ve sürümün kurulu sürümden eski olmadığını (geri alma saldırısı) ayrıca denetler.
5. **Anahtar kimliği** açık anahtarın SHA-256 özetinin ilk 8 baytıdır. Ajan birden fazla güvenilir anahtar taşıyabilir; anahtar değişimi bu sayede kesintisiz yapılır.
6. **Anahtar dosyaları** standart PEM biçimindedir (özel anahtar PKCS#8, açık anahtar PKIX); OpenSSL ile de okunabilir.
7. **Güvenilir anahtar listesi binary'ye gömülüdür** (`internal/signing/trusted.go`). Liste boşken ajan her imzayı reddeder.
8. **Öneri: başlangıçta iki anahtar.** `ferman-release` (CI'da kullanılır) ve `ferman-recovery` (yalnızca çevrimdışı saklanır). İkisi de ilk sürümden itibaren gömülü olur. Release anahtarı sızarsa, recovery anahtarıyla imzalanmış ve sızan anahtarı listeden çıkaran bir sürüm yayınlanır.

## Sonuçlar

- Araç: `ferman-sign keygen | sign | verify | keyid`. CI özel anahtarı `FERMAN_SIGNING_KEY` ortam değişkeninden okur, diske yazmaz.
- Ajan doğruladığı kopyayı çalıştırmalıdır: indirme yalnızca SYSTEM/root'un yazabildiği bir dizine kopyalanır, o kopya doğrulanır ve oradan çalıştırılır.
- İmzalı payload'daki zaman bilgi amaçlıdır; imzanın son kullanma tarihi yoktur.
- Anahtar üretimi ve saklama adımları: [docs/guncelleme-anahtari.md](../guncelleme-anahtari.md).
