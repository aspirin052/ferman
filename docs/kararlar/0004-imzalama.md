# 0004 — Windows imzası SignPath, güncellemeler kendi Ed25519 anahtarımızla

**Durum:** Kabul · **Tarih:** 2026-12-08

## Bağlam

İmzasız Windows binary'leri SmartScreen ve antivirüs uyarılarına takılır. Ücretli sertifikalar yıllık yenileme ve donanım anahtar saklama gerektiriyor. Microsoft Artifact Signing, Türkiye'deki kuruluşlara açık değil. SignPath Foundation açık kaynak projelere ücretsiz sertifika veriyor; yayıncı olarak "SignPath Foundation" görünüyor.

## Karar

1. Windows binary'leri ve MSI paketleri SignPath Foundation programıyla imzalanır. Yedek plan: şirket adına OV sertifika.
2. Her sürüm ve dağıtılan her paket ayrıca FERMAN'ın kendi Ed25519 anahtarıyla imzalanır. Ajan, açık anahtarı gömülü olarak taşır ve bu imzayı doğrulayamadığı hiçbir şeyi çalıştırmaz.
3. Linux paketleri ve apt deposu FERMAN'ın GPG anahtarıyla imzalanır.

## Sonuçlar

- Aynı SignPath sertifikası başka projeleri de imzaladığı için Authenticode tek başına güven kaynağı değildir; asıl güven zinciri Ed25519 anahtarımızdır.
- SignPath şartları: tamamen otomatik derleme (GitHub Actions), ekipte herkes için çok faktörlü doğrulama, önceden yayınlanmış en az bir sürüm. Başvuru, imzasız v0.0.1 yayınlandıktan sonra (13.–15. hafta) yapılır.
- Ed25519 özel anahtarı depoda tutulmaz; GitHub Actions gizli değişkeni ve çevrimdışı yedek olarak saklanır.
