# Güncelleme imza anahtarı: üretim ve saklama

Bu anahtar FERMAN'ın asıl güven zinciridir (karar 0004, 0007). Kurulu her ajan, bu anahtarla imzalanmamış hiçbir güncellemeyi ve paketi çalıştırmaz. Bu yüzden:

- **Sızarsa:** saldırgan, FERMAN kurulu bütün makinelerde SYSTEM/root yetkisiyle kod çalıştırabilir.
- **Kaybolursa:** kurulu ajanlara bir daha güncelleme gönderilemez; her makineye elle yeniden kurulum gerekir.

Anahtarı proje sahibi üretir. Claude veya CI anahtar üretmez.

## 1. Hazırlık

- Mümkünse ağa bağlı olmayan, temiz bir makine kullanın (ör. canlı bir Ubuntu USB'si ile açılmış bir bilgisayar).
- `ferman-sign` aracını bu depodan derleyin:

```bash
go build -o ferman-sign ./cmd/ferman-sign
```

- İki adet şifreli USB bellek hazırlayın (VeraCrypt veya LUKS).

## 2. Anahtarları üretin

İki anahtar önerilir: `ferman-release` günlük imzalama için, `ferman-recovery` yalnızca acil durum için.

```bash
./ferman-sign keygen -out /media/sifreli-usb -name ferman-release
```

```bash
./ferman-sign keygen -out /media/sifreli-usb -name ferman-recovery
```

Her komut bir `.key` (özel, izni 0600) ve bir `.pub` (açık) dosyası yazar ve anahtar kimliğini ekrana basar. Araç var olan bir anahtarın üzerine yazmaz.

Kontrol: bir deneme dosyası imzalayıp doğrulayın.

```bash
echo deneme > /tmp/deneme.txt && ./ferman-sign sign -key /media/sifreli-usb/ferman-release.key -version test /tmp/deneme.txt && ./ferman-sign verify -pub /media/sifreli-usb/ferman-release.pub /tmp/deneme.txt
```

## 3. Saklama

| Ne | Nerede |
|---|---|
| `ferman-release.key` | İki şifreli USB (farklı fiziksel yerlerde) + GitHub Actions gizli değişkeni |
| `ferman-recovery.key` | Yalnızca iki şifreli USB. **Hiçbir zaman** CI'a veya ağa bağlı bir makineye konmaz |
| `.pub` dosyaları | Depoya, `internal/signing/trusted.go` içine (PR ile) |

- `.key` dosyaları hiçbir zaman depoya girmez (`.gitignore` `*.key` dosyalarını zaten dışarıda bırakır).
- GitHub'da gizli değişken adı `FERMAN_SIGNING_KEY`, değeri `ferman-release.key` dosyasının tam metnidir. Değişkeni depo düzeyinde değil, yalnızca sürüm etiketlerinden çalışabilen ve onay isteyen bir **Environment** (ör. `release`) içinde tanımlayın. Böylece bir PR'daki iş akışı anahtarı okuyamaz.
- USB'lerin şifresini bir parola yöneticisinde saklayın.

## 4. Açık anahtarları koda ekleyin

Her iki `.pub` dosyasının içeriği `internal/signing/trusted.go` dosyasındaki `trustedKeysPEM` listesine eklenir ve PR olarak gönderilir. Anahtar kimliklerini aşağıya yazın.

| Anahtar | Kimlik | Üretim tarihi |
|---|---|---|
| ferman-release | _henüz üretilmedi_ | |
| ferman-recovery | _henüz üretilmedi_ | |

## 5. Anahtar değişimi ve sızıntı

**Planlı değişim:** yeni anahtarı listeye ekleyen bir sürüm eski anahtarla imzalanıp yayınlanır; ajanların çoğu güncellendikten sonra yeni anahtarla imzalamaya geçilir; eski anahtar daha sonraki bir sürümde listeden çıkarılır.

**Sızıntı:** `FERMAN_SIGNING_KEY` hemen silinir. Recovery anahtarıyla imzalanmış, sızan anahtarı listeden çıkaran ve yeni bir release anahtarı ekleyen acil bir sürüm yayınlanır. Bu sürümü almayan ajanlar sızan anahtara güvenmeye devam eder; bu yüzden olay kullanıcılara duyurulur (SECURITY.md).
