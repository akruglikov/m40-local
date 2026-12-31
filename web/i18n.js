'use strict'
// The first column is the source phrase. Never send user data to a translator.
;(()=>{
 const locales={ru:'Русский',en:'English',zh:'中文',hi:'हिन्दी',es:'Español',ar:'العربية',fr:'Français',bn:'বাংলা',pt:'Português',de:'Deutsch',id:'Bahasa Indonesia'}
 const themes={mint:'Мята',ocean:'Океан',sand:'Песок',night:'Ночь'}
 const rows=`Дом|Home|首页|होम|Inicio|الرئيسية|Accueil|হোম|Início|Start|Beranda
Карта|Map|地图|नक्शा|Mapa|الخريطة|Carte|মানচিত্র|Mapa|Karte|Peta
Расписание|Schedule|定时|समय-सारणी|Horario|الجدول|Planning|সময়সূচি|Agenda|Zeitplan|Jadwal
Сводка|Overview|概览|सारांश|Resumen|الملخص|Bilan|সারাংশ|Resumo|Übersicht|Ringkasan
Язык|Language|语言|भाषा|Idioma|اللغة|Langue|ভাষা|Idioma|Sprache|Bahasa
Тема|Theme|主题|थीम|Tema|المظهر|Thème|থিম|Tema|Design|Tema
Мята|Mint|薄荷|पुदीना|Menta|نعناع|Menthe|পুদিনা|Menta|Minze|Mint
Океан|Ocean|海洋|समुद्र|Océano|محيط|Océan|সমুদ্র|Oceano|Ozean|Laut
Песок|Sand|沙色|रेत|Arena|رمل|Sable|বালি|Areia|Sand|Pasir
Ночь|Night|夜间|रात|Noche|ليلي|Nuit|রাত|Noite|Nacht|Malam
В сети|Online|在线|ऑनलाइन|En línea|متصل|En ligne|অনলাইন|Online|Online|Terhubung
Нет связи|Offline|离线|ऑफ़लाइन|Sin conexión|غير متصل|Hors ligne|অফলাইন|Offline|Offline|Terputus
Подключение…|Connecting…|连接中…|जुड़ रहा है…|Conectando…|جارٍ الاتصال…|Connexion…|সংযোগ হচ্ছে…|Conectando…|Verbindung…|Menghubungkan…
Подключение|Connection|连接|कनेक्शन|Conexión|الاتصال|Connexion|সংযোগ|Ligação|Verbindung|Koneksi
Локальная сеть|Local network|局域网|स्थानीय नेटवर्क|Red local|الشبكة المحلية|Réseau local|স্থানীয় নেটওয়ার্ক|Rede local|Lokales Netz|Jaringan lokal
Подключение M40|Connect M40|连接 M40|M40 जोड़ें|Conectar M40|توصيل M40|Connecter M40|M40 সংযোগ|Conectar M40|M40 verbinden|Hubungkan M40
Найти устройства|Find devices|查找设备|डिवाइस खोजें|Buscar dispositivos|بحث عن أجهزة|Rechercher|ডিভাইস খুঁজুন|Buscar dispositivos|Geräte suchen|Cari perangkat
Адрес робота|Robot address|机器人地址|रोबोट का पता|Dirección del robot|عنوان الروبوت|Adresse du robot|রোবটের ঠিকানা|Endereço do robô|Roboteradresse|Alamat robot
Локальный токен miIO|Local miIO token|本地 miIO 令牌|स्थानीय miIO टोकन|Token miIO local|رمز miIO المحلي|Jeton miIO local|স্থানীয় miIO টোকেন|Token miIO local|Lokaler miIO-Token|Token miIO lokal
Назад|Back|返回|वापस|Atrás|رجوع|Retour|ফিরুন|Voltar|Zurück|Kembali
Подключиться|Connect|连接|जोड़ें|Conectar|اتصال|Connecter|সংযোগ করুন|Conectar|Verbinden|Hubungkan
Откройте личную ссылку|Open your personal link|打开个人链接|अपना निजी लिंक खोलें|Abra su enlace personal|افتح رابطك الخاص|Ouvrez votre lien personnel|নিজের লিঙ্ক খুলুন|Abra o link pessoal|Persönlichen Link öffnen|Buka tautan pribadi
Нужна ссылка|Link required|需要链接|लिंक चाहिए|Se necesita enlace|يلزم رابط|Lien requis|লিঙ্ক দরকার|Link necessário|Link benötigt|Perlu tautan
Настроить|Configure|设置|सेटिंग|Configurar|إعداد|Configurer|সেটিংস|Configurar|Einrichten|Atur
Обновить|Refresh|刷新|रीफ़्रेश|Actualizar|تحديث|Actualiser|রিফ্রেশ|Atualizar|Aktualisieren|Segarkan
Убрано|Cleaned|已清扫|साफ़ क्षेत्र|Área limpia|المساحة المنظفة|Surface|পরিষ্কার এলাকা|Área limpa|Gereinigt|Dibersihkan
Время|Time|时间|समय|Tiempo|الوقت|Durée|সময়|Tempo|Dauer|Waktu
Станция|Dock|基站|स्टेशन|Base|المحطة|Station|স্টেশন|Base|Station|Stasiun
Убрать всю квартиру|Clean all rooms|全屋清扫|पूरा घर साफ़ करें|Limpiar todo|تنظيف المنزل|Tout nettoyer|পুরো ঘর পরিষ্কার|Limpar tudo|Alles reinigen|Bersihkan semua
Пауза|Pause|暂停|रोकें|Pausa|إيقاف مؤقت|Pause|বিরতি|Pausa|Pause|Jeda
На базу|Return to dock|回充|बेस पर लौटें|Volver a base|العودة للمحطة|Retour à la base|বেসে ফিরুন|Voltar à base|Zur Station|Kembali ke dok
Продолжить уборку|Resume cleaning|继续清扫|सफ़ाई जारी रखें|Reanudar limpieza|متابعة التنظيف|Reprendre|আবার পরিষ্কার করুন|Retomar limpeza|Weiter reinigen|Lanjutkan pembersihan
Продолжить промывку|Resume washing|继续清洗|धुलाई जारी रखें|Reanudar lavado|متابعة الغسل|Reprendre le lavage|আবার ধোয়া শুরু|Retomar lavagem|Weiter waschen|Lanjutkan mencuci
Настройки уборки|Cleaning settings|清扫设置|सफ़ाई सेटिंग|Ajustes de limpieza|إعدادات التنظيف|Réglages du nettoyage|পরিষ্কার সেটিংস|Ajustes de limpeza|Reinigungseinstellungen|Pengaturan pembersihan
Сбросить|Reset|重置|रीसेट|Restablecer|إعادة ضبط|Réinitialiser|রিসেট|Redefinir|Zurücksetzen|Atur ulang
Режим|Mode|模式|मोड|Modo|الوضع|Mode|মোড|Modo|Modus|Mode
Мощность|Suction|吸力|सक्शन|Potencia|قوة الشفط|Aspiration|শোষণ শক্তি|Sucção|Saugkraft|Daya isap
Влажность салфеток|Mop moisture|拖布湿度|पोछे की नमी|Humedad de la mopa|رطوبة الممسحة|Humidité des serpillières|মপের আর্দ্রতা|Umidade do pano|Wischfeuchte|Kelembapan pel
Применить|Apply|应用|लागू करें|Aplicar|تطبيق|Appliquer|প্রয়োগ|Aplicar|Anwenden|Terapkan
Сухая|Vacuum|扫地|वैक्यूम|Aspirar|شفط|Aspirer|ভ্যাকুয়াম|Aspirar|Saugen|Sedot
Влажная|Mop|拖地|पोछा|Fregar|مسح|Laver|মোছা|Passar pano|Wischen|Pel
Сухая и влажная|Vacuum and mop|扫拖|वैक्यूम और पोछा|Aspirar y fregar|شفط ومسح|Aspirer et laver|ভ্যাকুয়াম ও মোছা|Aspirar e passar pano|Saugen und wischen|Sedot dan pel
Сначала сухая|Vacuum first|先扫后拖|पहले वैक्यूम|Primero aspirar|الشفط أولاً|Aspirer d’abord|আগে ভ্যাকুয়াম|Aspirar primeiro|Erst saugen|Sedot dahulu
Тихая|Quiet|安静|शांत|Silenciosa|هادئ|Silencieux|নীরব|Silenciosa|Leise|Senyap
Обычная|Standard|标准|सामान्य|Normal|عادي|Normal|সাধারণ|Normal|Normal|Normal
Высокая|High|高|उच्च|Alta|عالٍ|Élevé|বেশি|Alta|Hoch|Tinggi
Турбо|Turbo|强力|टर्बो|Turbo|توربو|Turbo|টার্বো|Turbo|Turbo|Turbo
Низкая|Low|低|कम|Baja|منخفض|Faible|কম|Baixa|Niedrig|Rendah
Средняя|Medium|中|मध्यम|Media|متوسط|Moyen|মাঝারি|Média|Mittel|Sedang
Быстрый запуск|Quick start|快速启动|त्वरित शुरुआत|Inicio rápido|بدء سريع|Démarrage rapide|দ্রুত শুরু|Início rápido|Schnellstart|Mulai cepat
К карте|View map|查看地图|नक्शा देखें|Ver mapa|عرض الخريطة|Voir la carte|মানচিত্র দেখুন|Ver mapa|Zur Karte|Lihat peta
Ближайшая уборка|Next cleaning|下次清扫|अगली सफ़ाई|Próxima limpieza|التنظيف القادم|Prochain nettoyage|পরবর্তী পরিষ্কার|Próxima limpeza|Nächste Reinigung|Pembersihan berikutnya
Нет активных расписаний|No active schedules|无定时任务|कोई समय तय नहीं|Sin horarios activos|لا مواعيد نشطة|Aucune tâche planifiée|সময়সূচি নেই|Sem horários ativos|Keine aktiven Termine|Tidak ada jadwal aktif
Открыть|Open|打开|खोलें|Abrir|فتح|Ouvrir|খুলুন|Abrir|Öffnen|Buka
Уборка комнат|Clean rooms|选房清扫|कमरे साफ़ करें|Limpiar habitaciones|تنظيف الغرف|Nettoyer des pièces|কক্ষ পরিষ্কার|Limpar cômodos|Räume reinigen|Bersihkan ruangan
Уборка зоны|Clean a zone|区域清扫|क्षेत्र साफ़ करें|Limpiar zona|تنظيف منطقة|Nettoyer une zone|এলাকা পরিষ্কার|Limpar zona|Zone reinigen|Bersihkan zona
План квартиры|Floor plan|户型图|घर का नक्शा|Plano|مخطط المنزل|Plan du logement|বাড়ির নকশা|Planta|Grundriss|Denah
Построение карты|Mapping|建图|नक्शा बनाना|Mapeo|رسم الخريطة|Cartographie|মানচিত্র তৈরি|Mapeamento|Kartierung|Pemetaan
Собрать карту из фрагментов|Build map from fragments|拼接地图片段|टुकड़ों से नक्शा बनाएँ|Montar mapa con fragmentos|تجميع الخريطة من الأجزاء|Assembler la carte par fragments|অংশ থেকে মানচিত্র তৈরি করুন|Montar mapa com fragmentos|Karte aus Fragmenten erstellen|Susun peta dari fragmen
Только сохранённые снимки. Без выезда.|Saved snapshots only. No movement.|仅使用已存快照，不出发。|सिर्फ़ सहेजे हुए चित्र। रोबोट नहीं चलेगा।|Solo capturas guardadas. Sin movimiento.|الصور المحفوظة فقط دون حركة.|Captures enregistrées uniquement, sans déplacement.|শুধু সংরক্ষিত ছবি। রোবট চলবে না।|Só imagens guardadas. Sem movimento.|Nur gespeicherte Bilder. Keine Fahrt.|Hanya gambar tersimpan. Tanpa bergerak.
Дополнить предыдущую сборку|Extend previous map|补充上次拼图|पिछले नक्शे में जोड़ें|Ampliar mapa anterior|توسيع الخريطة السابقة|Compléter la carte précédente|আগের মানচিত্রে যোগ করুন|Ampliar mapa anterior|Letzte Karte ergänzen|Lengkapi peta sebelumnya
Максимум новых объездов|Maximum new passes|最多新增扫描次数|अधिकतम नए चक्कर|Máximo de recorridos nuevos|أقصى عدد من الجولات الجديدة|Nombre maximal de nouveaux passages|সর্বোচ্চ নতুন পরিক্রমা|Máximo de novas passagens|Maximale neue Durchgänge|Maksimum putaran baru
Отменить следующие объезды|Cancel further passes|取消后续扫描|अगले चक्कर रद्द करें|Cancelar próximos recorridos|إلغاء الجولات التالية|Annuler les passages suivants|পরের পরিক্রমা বাতিল করুন|Cancelar próximas passagens|Weitere Durchgänge abbrechen|Batalkan putaran berikutnya
Карта из фрагментов|Map from fragments|拼接地图|टुकड़ों से बना नक्शा|Mapa de fragmentos|خريطة مجمعة|Carte assemblée|সমন্বিত মানচিত্র|Mapa de fragmentos|Zusammengesetzte Karte|Peta gabungan
Объезд|Pass|扫描|चक्कर|Recorrido|جولة|Passage|পরিক্রমা|Passagem|Durchgang|Putaran
После возврата M40 может выехать снова автоматически.|M40 may leave again automatically after docking.|回充后可能自动再次出发。|M40 लौटने के बाद अपने आप फिर निकल सकता है।|El M40 puede volver a salir automáticamente.|قد ينطلق M40 مجددًا تلقائيًا بعد العودة.|Le M40 pourra repartir automatiquement.|ফেরার পর M40 আবার নিজে থেকে বেরোতে পারে।|O M40 pode sair de novo automaticamente.|M40 kann nach der Rückkehr automatisch wieder losfahren.|M40 bisa berangkat lagi secara otomatis setelah kembali.
Светлым отмечены предположительные участки. Только просмотр, без границ комнат M40.|Pale areas are estimates. View only, without M40 room boundaries.|浅色为估算区域，仅供查看，无房间边界。|हल्के भाग अनुमानित हैं। केवल देखें, कमरों की सीमाएँ नहीं हैं।|Las zonas claras son estimadas. Solo vista, sin límites de habitaciones.|المناطق الفاتحة تقديرية. للعرض فقط، بلا حدود الغرف.|Zones claires estimées. Aperçu sans limites des pièces.|হালকা অংশ আনুমানিক। শুধু দেখুন, ঘরের সীমানা নেই।|Áreas claras estimadas. Só visualização, sem limites de cômodos.|Helle Bereiche sind geschätzt. Nur Ansicht ohne Raumgrenzen.|Area terang adalah perkiraan. Hanya tampilan tanpa batas ruangan.
Пересоздать карту|Rebuild map|重新建图|नक्शा फिर बनाएं|Rehacer mapa|إعادة إنشاء الخريطة|Refaire la carte|আবার ম্যাপ তৈরি করুন|Refazer mapa|Karte neu erstellen|Buat ulang peta
Открыть сохранённый план|Open saved map|打开已保存的地图|सहेजा नक्शा खोलें|Abrir mapa guardado|فتح الخريطة المحفوظة|Ouvrir le plan enregistré|সংরক্ষিত ম্যাপ খুলুন|Abrir mapa salvo|Gespeicherte Karte öffnen|Buka peta tersimpan
Сохранённый план|Saved map|已保存的地图|सहेजा नक्शा|Mapa guardado|الخريطة المحفوظة|Plan enregistré|সংরক্ষিত ম্যাপ|Mapa salvo|Gespeicherte Karte|Peta tersimpan
Линия зеркала|Mirror line|镜面线|शीशे की रेखा|Línea del espejo|خط المرآة|Ligne du miroir|আয়নার রেখা|Linha do espelho|Spiegellinie|Garis cermin
Скрыть отражение|Hide reflection|隐藏反射|प्रतिबिंब छिपाएँ|Ocultar reflejo|إخفاء الانعكاس|Masquer le reflet|প্রতিফলন লুকান|Ocultar reflexo|Spiegelung ausblenden|Sembunyikan pantulan
Удалить линию|Remove line|删除线|रेखा हटाएँ|Quitar línea|حذف الخط|Supprimer la ligne|রেখা মুছুন|Excluir linha|Linie löschen|Hapus garis
Отмена|Cancel|取消|रद्द करें|Cancelar|إلغاء|Annuler|বাতিল|Cancelar|Abbrechen|Batal
Кадры|Frames|帧数|फ़्रेम|Fotogramas|الإطارات|Images|ফ্রেম|Quadros|Bilder|Bingkai
Пропуски|Missing|缺失|छूटे|Perdidos|مفقود|Manquantes|অনুপস্থিত|Ausentes|Fehlend|Hilang
Посмотреть фрагмент|View fragment|查看片段|हिस्सा देखें|Ver fragmento|عرض الجزء|Voir le fragment|অংশ দেখুন|Ver fragmento|Fragment anzeigen|Lihat bagian
Открыть план|Open map|打开地图|नक्शा खोलें|Abrir mapa|فتح الخريطة|Ouvrir le plan|ম্যাপ খুলুন|Abrir mapa|Karte öffnen|Buka peta
Открыть снимок|Open snapshot|打开快照|स्नैपशॉट खोलें|Abrir captura|فتح اللقطة|Ouvrir la capture|ছবি খুলুন|Abrir captura|Bild öffnen|Buka gambar
Укажите первый край зеркала.|Tap the first edge of the mirror.|点按镜子的一端。|शीशे का पहला किनारा चुनें।|Toca un extremo del espejo.|اضغط على طرف المرآة الأول.|Touchez un bord du miroir.|আয়নার প্রথম প্রান্তে চাপুন।|Toque em uma ponta do espelho.|Erste Spiegelkante antippen.|Ketuk tepi pertama cermin.
Укажите второй край зеркала.|Tap the other edge.|点按镜子的另一端。|दूसरा किनारा चुनें।|Toca el otro extremo.|اضغط على الطرف الآخر.|Touchez l’autre bord.|অন্য প্রান্তে চাপুন।|Toque na outra ponta.|Zweite Spiegelkante antippen.|Ketuk tepi lainnya.
Коснитесь отражения за линией.|Tap the reflection beyond the line.|点按线后方的反射。|रेखा के पार प्रतिबिंब चुनें।|Toca el reflejo tras la línea.|اضغط على الانعكاس خلف الخط.|Touchez le reflet derrière la ligne.|রেখার ওপারে প্রতিফলনে চাপুন।|Toque no reflexo atrás da linha.|Spiegelung hinter der Linie antippen.|Ketuk pantulan di balik garis.
Красным показана область, которая будет скрыта.|The red area will be hidden.|红色区域将被隐藏。|लाल क्षेत्र छिप जाएगा।|Se ocultará la zona roja.|سيتم إخفاء المنطقة الحمراء.|La zone rouge sera masquée.|লাল অংশ লুকানো হবে।|A área vermelha será ocultada.|Der rote Bereich wird ausgeblendet.|Area merah akan disembunyikan.
Получен только фрагмент. Полного плана с комнатами нет.|Only a fragment arrived. No complete room map is available.|仅收到片段，没有完整房间地图。|केवल एक हिस्सा मिला। पूरा नक्शा उपलब्ध नहीं है।|Solo se recibió un fragmento. Falta el mapa de habitaciones.|وصل جزء فقط. خريطة الغرف الكاملة غير متاحة.|Seul un fragment a été reçu. Le plan des pièces manque.|শুধু অংশ পাওয়া গেছে। সম্পূর্ণ ম্যাপ নেই।|Apenas um fragmento recebido. Falta o mapa dos cômodos.|Nur ein Fragment empfangen. Der Raumplan fehlt.|Hanya sebagian diterima. Peta ruangan lengkap tidak tersedia.
Построить новую карту|Create a new map|新建地图|नया नक्शा बनाएँ|Crear mapa nuevo|إنشاء خريطة جديدة|Créer une carte|নতুন মানচিত্র তৈরি|Criar novo mapa|Neue Karte erstellen|Buat peta baru
Готов к построению|Ready to map|可以建图|तैयार|Listo para mapear|جاهز للرسم|Prêt à cartographier|প্রস্তুত|Pronto para mapear|Bereit zur Kartierung|Siap memetakan
Пауза построения|Pause mapping|暂停建图|रोकें|Pausar mapeo|إيقاف مؤقت|Suspendre|বিরতি|Pausar|Pausieren|Jeda
Продолжить построение|Resume mapping|继续建图|जारी रखें|Reanudar mapeo|متابعة|Reprendre|চালিয়ে যান|Continuar|Fortsetzen|Lanjutkan
Завершить построение|Finish mapping|结束建图|पूरा करें|Finalizar mapeo|إنهاء الرسم|Terminer|শেষ করুন|Finalizar|Beenden|Selesaikan
Выбрать зону|Select zone|选择区域|क्षेत्र चुनें|Elegir zona|اختيار منطقة|Choisir une zone|এলাকা বাছুন|Escolher zona|Zone wählen|Pilih zona
Выбрать комнаты|Select rooms|选择房间|कमरे चुनें|Elegir habitaciones|اختيار الغرف|Choisir les pièces|ঘর বাছুন|Escolher cômodos|Räume wählen|Pilih ruangan
Убрать выбранные комнаты|Clean selected rooms|清扫所选房间|चुने हुए कमरे साफ़ करें|Limpiar habitaciones elegidas|تنظيف الغرف المحددة|Nettoyer les pièces choisies|বাছাই করা ঘর পরিষ্কার করুন|Limpar cômodos escolhidos|Gewählte Räume reinigen|Bersihkan ruangan terpilih
Покрытие|Coverage|覆盖率|कवरेज|Cobertura|التغطية|Couverture|পরিধি|Cobertura|Abdeckung|Cakupan
Выберите комнаты в списке или нажмите на их названия на плане.|Select rooms from the list or tap their names on the map.|从列表选择房间或点按地图上的房间名称。|सूची से कमरे चुनें या नक्शे पर उनके नाम पर टैप करें।|Elige habitaciones de la lista o toca sus nombres en el mapa.|اختر الغرف من القائمة أو اضغط على أسمائها على الخريطة.|Choisissez les pièces dans la liste ou touchez leur nom sur le plan.|তালিকা থেকে ঘর বাছুন বা ম্যাপে তাদের নামে ট্যাপ করুন।|Escolha na lista ou toque nos nomes dos cômodos no mapa.|Räume in der Liste wählen oder ihre Namen auf der Karte antippen.|Pilih ruangan dari daftar atau ketuk namanya di peta.
Теперь укажите противоположный угол.|Now tap the opposite corner.|请点按对角。|अब सामने वाला कोना चुनें।|Ahora toca la esquina opuesta.|الآن اضغط على الزاوية المقابلة.|Touchez le coin opposé.|এবার বিপরীত কোণে ট্যাপ করুন।|Agora toque no canto oposto.|Jetzt die gegenüberliegende Ecke antippen.|Sekarang ketuk sudut yang berlawanan.
Можно выбрать место. Для запуска нужен свежий план M40.|You can select an area. A fresh M40 map is needed to start.|可以选择位置。开始前需要最新的 M40 地图。|जगह चुन सकते हैं। शुरू करने के लिए M40 का नया नक्शा चाहिए।|Puedes elegir dónde limpiar. Para empezar hace falta un mapa actualizado del M40.|يمكنك اختيار المكان. يلزم تحديث خريطة M40 للبدء.|Choisissez où nettoyer. Une carte à jour du M40 est requise pour démarrer.|স্থান বাছতে পারেন। শুরু করতে M40-এর নতুন ম্যাপ দরকার।|Escolha o local. É preciso um mapa atualizado do M40 para iniciar.|Bereich wählbar. Zum Start ist eine aktuelle M40-Karte erforderlich.|Anda dapat memilih lokasi. Peta M40 terbaru diperlukan untuk memulai.
Начать уборку выделенной зоны?|Clean the selected zone?|开始清扫所选区域？|चुने हुए क्षेत्र की सफ़ाई शुरू करें?|¿Limpiar la zona elegida?|بدء تنظيف المنطقة المحددة؟|Nettoyer la zone choisie ?|বাছাই করা এলাকা পরিষ্কার করবেন?|Limpar a zona escolhida?|Gewählte Zone reinigen?|Bersihkan zona terpilih?
Часть пола останется вне зон.|Some floor space will be missed.|部分地面不在清扫区域内。|फ़र्श का कुछ हिस्सा छूट जाएगा।|Parte del suelo quedará sin limpiar.|سيبقى جزء من الأرضية خارج المناطق.|Une partie du sol restera hors des zones.|মেঝের কিছু অংশ বাদ যাবে।|Parte do piso ficará fora das zonas.|Ein Teil der Fläche bleibt außerhalb der Zonen.|Sebagian lantai berada di luar zona.
Проверьте состояние M40 перед запуском.|Check the M40 status before starting.|请先检查 M40 状态。|शुरू करने से पहले M40 की स्थिति जाँचें।|Comprueba el estado del M40 antes de empezar.|تحقق من حالة M40 قبل البدء.|Vérifiez l’état du M40 avant de démarrer.|শুরুর আগে M40-এর অবস্থা দেখুন।|Confira o estado do M40 antes de iniciar.|Vor dem Start den M40-Status prüfen.|Periksa status M40 sebelum memulai.
Снимки карты|Map snapshots|地图快照|नक्शे की छवियाँ|Capturas del mapa|لقطات الخريطة|Captures de carte|মানচিত্রের ছবি|Imagens do mapa|Kartenbilder|Gambar peta
Снимок карты|Map snapshot|地图快照|नक्शे की छवि|Captura del mapa|لقطة الخريطة|Capture de carte|মানচিত্রের ছবি|Imagem do mapa|Kartenbild|Gambar peta
Фрагмент карты|Partial map|部分地图|आंशिक नक्शा|Mapa parcial|خريطة جزئية|Carte partielle|আংশিক মানচিত্র|Mapa parcial|Kartenausschnitt|Sebagian peta
Запросить снимок карты|Request map snapshot|请求地图快照|नक्शा मँगाएँ|Solicitar imagen del mapa|طلب لقطة الخريطة|Demander une capture|মানচিত্রের ছবি আনুন|Solicitar imagem do mapa|Kartenbild anfordern|Minta gambar peta
Запрашиваем снимок…|Requesting snapshot…|正在请求快照…|छवि मँगा रहे हैं…|Solicitando imagen…|جارٍ طلب اللقطة…|Demande en cours…|ছবি আনা হচ্ছে…|Solicitando imagem…|Bild wird angefordert…|Meminta gambar…
Маршрут уборки|Cleaning route|清扫轨迹|सफ़ाई का मार्ग|Ruta de limpieza|مسار التنظيف|Trajet de nettoyage|পরিষ্কারের পথ|Rota de limpeza|Reinigungsroute|Rute pembersihan
Записать маршрут|Record route|记录轨迹|मार्ग रिकॉर्ड करें|Grabar ruta|تسجيل المسار|Enregistrer le trajet|পথ রেকর্ড করুন|Gravar rota|Route aufzeichnen|Rekam rute
Открыть маршрут|View route|查看轨迹|मार्ग देखें|Ver ruta|عرض المسار|Voir le trajet|পথ দেখুন|Ver rota|Route ansehen|Lihat rute
Точек пути|Route points|轨迹点|मार्ग बिंदु|Puntos de ruta|نقاط المسار|Points du trajet|পথের বিন্দু|Pontos da rota|Wegpunkte|Titik rute
Новее|Newer|较新|नया|Más reciente|أحدث|Plus récente|নতুন|Mais recente|Neuer|Lebih baru
Старее|Older|较早|पुराना|Anterior|أقدم|Plus ancienne|পুরোনো|Anterior|Älter|Lebih lama
Запросите изображение плана без выезда. Это не фото с камеры.|Get the floor plan while stationary. This is a map, not a camera photo.|无需出发即可请求平面图，并非相机照片。|बिना चलाए नक्शा मँगाएँ। यह कैमरे की फ़ोटो नहीं है।|Pide el plano sin mover el robot. No es una foto.|اطلب المخطط دون تحريك الروبوت. هذه خريطة وليست صورة كاميرا.|Demandez le plan sans déplacer le robot. Ce n’est pas une photo.|রোবট না সরিয়ে মানচিত্র নিন। এটি ক্যামেরার ছবি নয়।|Peça o mapa sem mover o robô. Não é uma foto.|Grundriss ohne Fahrt anfordern. Kein Kamerafoto.|Minta denah tanpa menggerakkan robot. Ini bukan foto kamera.
Снимков пока нет. Если M40 не отвечает на базе, попробуйте во время уборки.|No snapshots yet. If M40 sends nothing at the dock, try during cleaning.|暂无快照。若在基站无响应，请在清扫时重试。|कोई छवि नहीं। डॉक पर जवाब न मिले तो सफ़ाई के समय फिर कोशिश करें।|Sin imágenes. Si no responde en la base, prueba durante la limpieza.|لا توجد لقطات. جرّب أثناء التنظيف إذا لم يستجب عند القاعدة.|Aucune capture. Si le M40 ne répond pas à la base, réessayez pendant le nettoyage.|ছবি নেই। ডকে সাড়া না দিলে পরিষ্কারের সময় চেষ্টা করুন।|Sem imagens. Se não responder na base, tente durante a limpeza.|Noch keine Bilder. Falls an der Station keine Antwort kommt, während der Reinigung versuchen.|Belum ada gambar. Jika di dok tidak ada respons, coba saat membersihkan.
Здесь хранятся последние 20 снимков. Нажмите на дату для просмотра.|The last 20 snapshots are kept. Tap a date to view.|保留最近20张快照。点击日期查看。|अंतिम 20 छवियाँ रखी जाती हैं। तारीख चुनें।|Se guardan las últimas 20 capturas. Toca una fecha para verla.|يتم حفظ آخر 20 لقطة. اضغط على التاريخ لعرضها.|Les 20 dernières captures sont conservées. Touchez une date pour voir une image.|শেষ ২০টি ছবি থাকে। দেখতে তারিখ চাপুন।|As últimas 20 imagens são salvas. Toque na data para ver.|Die letzten 20 Bilder bleiben gespeichert. Zum Öffnen Datum antippen.|20 gambar terakhir disimpan. Ketuk tanggal untuk melihat.
Запись сохраняет путь робота и доступные снимки карты. Включите её до уборки, затем запустите уборку на вкладке «Дом».|Record the route and any available maps. Start recording first, then start cleaning from Home.|记录轨迹和可用的地图快照。先开始记录，再从首页启动清扫。|मार्ग और उपलब्ध नक्शे सहेजें। पहले रिकॉर्डिंग चालू करें, फिर होम से सफ़ाई शुरू करें।|Guarda la ruta y los mapas disponibles. Inicia la grabación y luego la limpieza desde Inicio.|يسجل المسار والخرائط المتاحة. ابدأ التسجيل ثم التنظيف من الصفحة الرئيسية.|Enregistrez le trajet et les cartes disponibles. Lancez l’enregistrement, puis le nettoyage depuis Accueil.|পথ ও উপলব্ধ মানচিত্র সংরক্ষণ করুন। আগে রেকর্ডিং চালু করুন, পরে হোম থেকে পরিষ্কার শুরু করুন।|Salve a rota e os mapas disponíveis. Comece a gravar e depois inicie a limpeza em Início.|Route und verfügbare Karten speichern. Erst die Aufnahme starten, dann unter Start die Reinigung starten.|Simpan rute dan peta yang tersedia. Mulai merekam dahulu, lalu mulai pembersihan di Beranda.
После уборки завершите запись. Это не остановит робота.|Stop recording after cleaning. This does not stop the robot.|清扫后停止记录。停止记录不会停止机器人。|सफ़ाई के बाद रिकॉर्डिंग रोकें। इससे रोबोट नहीं रुकेगा।|Termina la grabación tras la limpieza. Esto no detiene el robot.|أوقف التسجيل بعد التنظيف. لن يوقف هذا الروبوت.|Arrêtez l’enregistrement après le nettoyage. Cela n’arrête pas le robot.|পরিষ্কারের পর রেকর্ডিং বন্ধ করুন। এতে রোবট থামবে না।|Pare a gravação após a limpeza. Isso não para o robô.|Aufnahme nach der Reinigung beenden. Der Roboter wird dadurch nicht gestoppt.|Hentikan rekaman setelah dibersihkan. Robot tidak ikut berhenti.
К этой записи нет подходящей карты. Видны только точки пути.|No matching map. Only route points are available.|无匹配地图，仅显示轨迹点。|मेल खाता नक्शा नहीं मिला। केवल मार्ग बिंदु दिखेंगे।|Sin mapa compatible. Solo hay puntos de ruta.|لا توجد خريطة مطابقة. تتوفر نقاط المسار فقط.|Pas de carte correspondante. Seuls les points du trajet sont disponibles.|মিলে যাওয়া মানচিত্র নেই। শুধু পথের বিন্দু আছে।|Sem mapa compatível. Só há pontos da rota.|Keine passende Karte. Nur Wegpunkte verfügbar.|Tidak ada peta yang cocok. Hanya titik rute yang tersedia.
Начать запись|Start recording|开始记录|रिकॉर्ड करें|Grabar|بدء التسجيل|Enregistrer|রেকর্ড শুরু|Iniciar gravação|Aufzeichnen|Mulai merekam
Завершить запись|Stop recording|停止记录|रिकॉर्डिंग रोकें|Detener grabación|إيقاف التسجيل|Arrêter|রেকর্ড বন্ধ|Parar gravação|Aufnahme beenden|Berhenti merekam
Получить кадр|Get snapshot|获取快照|छवि लें|Obtener captura|طلب لقطة|Obtenir une capture|ছবি নিন|Obter imagem|Bild abrufen|Ambil gambar
Открыть кадр|View snapshot|查看快照|छवि देखें|Ver captura|عرض اللقطة|Voir la capture|ছবি দেখুন|Ver imagem|Bild anzeigen|Lihat gambar
Кадр карты|Map snapshot|地图快照|नक्शे की छवि|Captura de mapa|لقطة الخريطة|Capture de carte|মানচিত্রের ছবি|Imagem do mapa|Kartenbild|Gambar peta
Закрыть|Close|关闭|बंद करें|Cerrar|إغلاق|Fermer|বন্ধ|Fechar|Schließen|Tutup
Архив карт|Map archive|地图存档|नक्शा संग्रह|Archivo de mapas|أرشيف الخرائط|Archives|মানচিত্র সংরক্ষণ|Mapas salvos|Kartenarchiv|Arsip peta
Снимок|Snapshot|快照|छवि|Captura|لقطة|Capture|ছবি|Captura|Aufnahme|Gambar
Локальная копия|Local copy|本地副本|स्थानीय प्रति|Copia local|نسخة محلية|Copie locale|স্থানীয় কপি|Cópia local|Lokale Kopie|Salinan lokal
Сверить план|Verify plan|核对地图|नक्शा जाँचें|Verificar plano|تحقق من المخطط|Vérifier le plan|নকশা যাচাই|Verificar planta|Plan prüfen|Periksa denah
Сверено|Verified|已核对|सत्यापित|Verificado|مؤكد|Vérifié|যাচাই হয়েছে|Verificado|Bestätigt|Terverifikasi
Нет карты|No map|无地图|कोई नक्शा नहीं|Sin mapa|لا خريطة|Aucune carte|মানচিত্র নেই|Sem mapa|Keine Karte|Tanpa peta
Маршрут|Route|轨迹|मार्ग|Ruta|المسار|Trajet|পথ|Rota|Route|Rute
Название|Name|名称|नाम|Nombre|الاسم|Nom|নাম|Nome|Name|Nama
Проходы|Passes|次数|चक्र|Pasadas|مرات|Passages|বার|Passagens|Durchgänge|Putaran
Снять выбор|Clear|取消选择|हटाएँ|Desmarcar|مسح الاختيار|Désélectionner|নির্বাচন বাতিল|Limpar|Abwählen|Hapus pilihan
Убрать зону|Clean zone|清扫区域|साफ़ करें|Limpiar zona|تنظيف المنطقة|Nettoyer la zone|এলাকা পরিষ্কার|Limpar zona|Zone reinigen|Bersihkan zona
Сохранить|Save|保存|सहेजें|Guardar|حفظ|Enregistrer|সংরক্ষণ|Salvar|Speichern|Simpan
Сохранить частую зону|Save favorite zone|收藏区域|क्षेत्र सहेजें|Guardar zona favorita|حفظ منطقة مفضلة|Zone favorite|প্রিয় এলাকা সংরক্ষণ|Salvar zona favorita|Favorit speichern|Simpan zona favorit
Убрать лишнюю территорию|Trim unwanted area|裁剪多余区域|क्षेत्र हटाएँ|Recortar área|حذف مساحة زائدة|Découper une zone|অংশ বাদ দিন|Recortar área|Bereich entfernen|Pangkas area
Оставить только выделенное|Keep selection only|仅保留选区|चयन रखें|Conservar selección|إبقاء المحدد|Garder la sélection|শুধু নির্বাচন রাখুন|Manter seleção|Nur Auswahl behalten|Simpan pilihan saja
Изменить границу комнаты|Edit room boundary|修改房间边界|कमरे की सीमा बदलें|Editar límite|تعديل حدود الغرفة|Modifier les limites|সীমানা পরিবর্তন|Editar limite|Raumgrenze ändern|Edit batas ruangan
Назвать комнату|Name room|房间命名|कमरे का नाम|Nombrar habitación|تسمية الغرفة|Nommer la pièce|কক্ষের নাম|Nomear cômodo|Raum benennen|Nama ruangan
Скрыть отражение зеркала|Hide mirror reflection|隐藏镜像|प्रतिबिंब छिपाएँ|Ocultar reflejo|إخفاء الانعكاس|Masquer le reflet|প্রতিফলন লুকান|Ocultar reflexo|Spiegelung ausblenden|Sembunyikan pantulan
Черновик ковра|Draft carpet|地毯草稿|कालीन प्रारूप|Borrador de alfombra|مسودة سجادة|Brouillon de tapis|কার্পেট খসড়া|Rascunho de tapete|Teppichentwurf|Draf karpet
Ковёр с подъёмом салфеток|Carpet with mop lift|地毯抬升拖布|कालीन पर पोछा उठाएँ|Elevar mopa en alfombra|رفع الممسحة فوق السجاد|Tapis avec levage|কার্পেটে মপ তুলুন|Elevar pano no tapete|Teppich mit Moppanhebung|Angkat pel di karpet
Виртуальная стена|Virtual wall|虚拟墙|आभासी दीवार|Pared virtual|جدار افتراضي|Mur virtuel|ভার্চুয়াল দেয়াল|Parede virtual|Virtuelle Wand|Dinding virtual
Запретная зона|No-go zone|禁区|निषिद्ध क्षेत्र|Zona prohibida|منطقة محظورة|Zone interdite|নিষিদ্ধ এলাকা|Zona proibida|Sperrzone|Zona terlarang
Без влажной уборки|No mopping|禁拖区|पोछा नहीं|Sin fregado|بدون مسح|Sans lavage|মোছা নয়|Sem pano|Nicht wischen|Tanpa pel
Отправить названия комнат|Send room names|发送房间名称|नाम भेजें|Enviar nombres|إرسال الأسماء|Envoyer les noms|নাম পাঠান|Enviar nomes|Namen senden|Kirim nama
Объединить комнаты|Merge rooms|合并房间|कमरे मिलाएँ|Combinar habitaciones|دمج الغرف|Fusionner les pièces|কক্ষ মেলান|Unir cômodos|Räume verbinden|Gabung ruangan
Разделить комнату|Split room|分割房间|कमरा बाँटें|Dividir habitación|تقسيم الغرفة|Diviser la pièce|কক্ষ ভাগ করুন|Dividir cômodo|Raum teilen|Bagi ruangan
Элементы и отмена правок|Elements and undo|元素和撤销|तत्व और पूर्ववत|Elementos y deshacer|العناصر والتراجع|Éléments et annulation|উপাদান ও বাতিল|Elementos e desfazer|Elemente und Rückgängig|Elemen dan urungkan
Показать зоны|Show zones|显示区域|क्षेत्र दिखाएँ|Ver zonas|عرض المناطق|Voir les zones|এলাকা দেখুন|Ver zonas|Zonen zeigen|Lihat zona
Начать уборку|Start cleaning|开始清扫|सफ़ाई शुरू|Iniciar limpieza|بدء التنظيف|Nettoyer|শুরু করুন|Iniciar limpeza|Reinigung starten|Mulai membersihkan
Отправить на M40|Send to M40|发送到 M40|M40 को भेजें|Enviar a M40|إرسال إلى M40|Envoyer au M40|M40-এ পাঠান|Enviar ao M40|An M40 senden|Kirim ke M40
Сценарии и расписание|Routines and schedule|场景与定时|दिनचर्या और समय|Rutinas y horarios|المهام والجدول|Scénarios et planning|কাজ ও সময়সূচি|Rotinas e agenda|Abläufe und Zeitplan|Rutinitas dan jadwal
Создать сценарий|New routine|新建场景|नई दिनचर्या|Crear rutina|إنشاء مهمة|Créer un scénario|নতুন কাজ|Criar rotina|Neuer Ablauf|Buat rutinitas
Что убрать|What to clean|清扫范围|क्या साफ़ करें|Qué limpiar|ماذا ننظف|Zone à nettoyer|কী পরিষ্কার করবেন|Onde limpar|Bereich|Area pembersihan
Всю квартиру|Whole home|全屋|पूरा घर|Toda la casa|كل المنزل|Tout le logement|পুরো বাড়ি|Toda a casa|Ganze Wohnung|Seluruh rumah
Комнаты|Rooms|房间|कमरे|Habitaciones|الغرف|Pièces|কক্ষ|Cômodos|Räume|Ruangan
Частые зоны|Favorite zones|常用区域|पसंदीदा क्षेत्र|Zonas favoritas|المناطق المفضلة|Zones favorites|প্রিয় এলাকা|Zonas favoritas|Favoriten|Zona favorit
Запускать по расписанию|Run on schedule|定时执行|समय पर चलाएँ|Programar|تشغيل مجدول|Programmer|সময়মতো চালান|Agendar|Zeitplan aktivieren|Jadwalkan
Сохранить сценарий|Save routine|保存场景|सहेजें|Guardar rutina|حفظ المهمة|Enregistrer le scénario|কাজ সংরক্ষণ|Salvar rotina|Ablauf speichern|Simpan rutinitas
Запустить сейчас|Run now|立即运行|अभी चलाएँ|Iniciar ahora|تشغيل الآن|Démarrer|এখন চালান|Executar agora|Jetzt starten|Mulai sekarang
Включить расписание|Enable schedule|启用定时|समय सक्षम करें|Activar horario|تفعيل الجدول|Activer|সময়সূচি চালু|Ativar agenda|Aktivieren|Aktifkan jadwal
Выключить|Disable|停用|बंद करें|Desactivar|تعطيل|Désactiver|বন্ধ করুন|Desativar|Deaktivieren|Nonaktifkan
Удалить|Delete|删除|मिटाएँ|Eliminar|حذف|Supprimer|মুছুন|Excluir|Löschen|Hapus
Статистика и расходники|Statistics and supplies|统计与耗材|आँकड़े और सामग्री|Estadísticas y consumibles|الإحصائيات والمستلزمات|Statistiques et pièces|পরিসংখ্যান ও উপকরণ|Estatísticas e peças|Statistik und Zubehör|Statistik dan komponen
Прочитать с M40|Read from M40|读取 M40|M40 से पढ़ें|Leer del M40|قراءة من M40|Lire le M40|M40 থেকে পড়ুন|Ler do M40|M40 abfragen|Baca dari M40
История и ошибки|History and errors|历史与错误|इतिहास और त्रुटियाँ|Historial y errores|السجل والأخطاء|Historique et erreurs|ইতিহাস ও ত্রুটি|Histórico e erros|Verlauf und Fehler|Riwayat dan kesalahan
Ожидание|Idle|待机|प्रतीक्षा|En espera|انتظار|En attente|অপেক্ষা|Em espera|Bereit|Siaga
Заряжен|Charged|已充满|चार्ज पूरा|Cargado|مشحون|Chargé|চার্জ হয়েছে|Carregado|Geladen|Terisi penuh
Заряжается|Charging|充电中|चार्ज हो रहा है|Cargando|يشحن|En charge|চার্জ হচ্ছে|Carregando|Lädt|Mengisi daya
Идёт уборка|Cleaning|清扫中|सफ़ाई जारी|Limpiando|ينظف|Nettoyage|পরিষ্কার চলছে|Limpando|Reinigt|Membersihkan
Строит карту|Mapping|建图中|नक्शा बन रहा है|Mapeando|يرسم الخريطة|Cartographie|মানচিত্র তৈরি হচ্ছে|Mapeando|Kartiert|Memetakan
Ошибка|Error|错误|त्रुटि|Error|خطأ|Erreur|ত্রুটি|Erro|Fehler|Kesalahan
Возвращается на базу|Returning to dock|回充中|लौट रहा है|Volviendo a base|العودة للمحطة|Retour à la base|ফিরছে|Voltando à base|Fährt zur Station|Kembali ke dok
Промывка|Washing|清洗中|धुलाई|Lavado|غسل|Lavage|ধোয়া|Lavagem|Wäsche|Mencuci
Сушка|Drying|烘干中|सुखाना|Secado|تجفيف|Séchage|শুকানো|Secagem|Trocknung|Mengeringkan
Нет активной задачи|No active task|无任务|कोई काम नहीं|Sin tarea activa|لا مهمة نشطة|Aucune tâche|সক্রিয় কাজ নেই|Sem tarefa ativa|Keine Aufgabe|Tidak ada tugas
План подтверждён|Plan verified|已确认地图|नक्शा सत्यापित|Plano verificado|مخطط مؤكد|Plan vérifié|নকশা যাচাই হয়েছে|Planta verificada|Plan bestätigt|Denah terverifikasi
Требуется синхронизация|Map sync required|需同步地图|नक्शा सिंक करें|Sincronice el mapa|يلزم مزامنة الخريطة|Carte à synchroniser|মানচিত্র সিঙ্ক করুন|Sincronize o mapa|Karte abgleichen|Sinkronkan peta
Сверьте план|Verify the plan|核对地图|नक्शा जाँचें|Verifique el plano|تحقق من المخطط|Vérifiez le plan|নকশা যাচাই করুন|Verifique a planta|Plan prüfen|Periksa denah
Правки на сервере|Local edits|本地编辑|स्थानीय बदलाव|Ediciones locales|تعديلات محلية|Modifications locales|স্থানীয় সম্পাদনা|Edições locais|Lokale Änderungen|Edit lokal
Изменения на M40|Changes on M40|修改 M40|M40 पर बदलाव|Cambios en M40|تغييرات M40|Modifier le M40|M40 পরিবর্তন|Alterações no M40|Änderungen am M40|Perubahan M40
Неполная карта|Partial map|部分地图|अधूरा नक्शा|Mapa parcial|خريطة جزئية|Carte partielle|আংশিক মানচিত্র|Mapa parcial|Teilkarte|Peta sebagian
Кадров|Frames|帧数|फ़्रेम|Fotogramas|لقطات|Images|ফ্রেম|Quadros|Bilder|Bingkai
Исходный план|Original plan|原始地图|मूल नक्शा|Plano original|المخطط الأصلي|Plan initial|মূল নকশা|Planta original|Originalplan|Denah awal
Открыт|Open|已打开|खुला|Abierto|مفتوح|Ouvert|খোলা|Aberto|Offen|Terbuka
Запустить|Run|启动|चलाएँ|Iniciar|تشغيل|Lancer|চালান|Iniciar|Starten|Mulai
Сервер|Server|服务器|सर्वर|Servidor|الخادم|Serveur|সার্ভার|Servidor|Server|Server
Коснитесь двух противоположных углов зоны.|Tap two opposite corners.|点击区域的两个对角。|दो विपरीत कोने चुनें।|Toque dos esquinas opuestas.|اختر زاويتين متقابلتين.|Touchez deux coins opposés.|বিপরীত দুই কোণে চাপুন।|Toque em dois cantos opostos.|Zwei gegenüberliegende Ecken antippen.|Ketuk dua sudut berlawanan.
Робот выедет. Прежний план потребуется сверить заново.|M40 will leave the dock. Verify the old map again before use.|机器人将出站，旧地图需重新确认。|रोबोट बाहर जाएगा। पुराना नक्शा फिर जाँचें।|M40 saldrá. Verifique el plano anterior de nuevo.|سيغادر الروبوت المحطة. تحقق من الخريطة السابقة مجددًا.|Le robot partira. Revérifiez l’ancien plan.|রোবট বের হবে। পুরোনো নকশা আবার যাচাই করুন।|O robô sairá. Verifique a planta anterior novamente.|M40 fährt los. Alten Plan erneut prüfen.|Robot akan keluar. Periksa kembali peta lama.`.split('\n').map(line=>line.split('|'))
 const root=document.documentElement
 const find=id=>document.getElementById(id)
 function pref(key,choices){
  try{
   const v=localStorage.getItem('m40-'+key)
   if(Object.hasOwn(choices,v))return v
  }catch{}
  return Object.keys(choices)[0]
 }
 function save(key,value){try{localStorage.setItem('m40-'+key,value);return true}catch{return false}}
 const language=pref('lang',locales)
 root.lang=language
 root.dir=language==='ar'?'rtl':'ltr'
 const column=Object.keys(locales).indexOf(language)
 const phrases=new Map(rows.map(row=>[row[0],row[column]]))
 window.tr=value=>phrases.get(value)??value
 const walker=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT)
 while(walker.nextNode()){
  const node=walker.currentNode
  const key=node.data.trim()
  if(phrases.has(key))node.data=node.data.replace(key,tr(key))
 }
 for(const attr of ['aria-label','label','placeholder','alt']){
  for(const el of document.querySelectorAll('['+attr+']'))el.setAttribute(attr,tr(el.getAttribute(attr)))
 }
 for(const [id,label] of Object.entries(locales))find('lang').add(new Option(label,id))
 for(const [id,label] of Object.entries(themes))find('theme').add(new Option(tr(label),id))
 find('lang').value=language
 root.dataset.theme=find('theme').value=pref('theme',themes)
 find('theme').onchange=e=>{root.dataset.theme=e.target.value;save('theme',e.target.value)}
 find('lang').onchange=e=>{
  if(save('lang',e.target.value))location.reload()
  else e.target.value=language
 }
 find('prefsBtn').onclick=()=>{
  find('prefs').hidden=!find('prefs').hidden
  find('prefsBtn').setAttribute('aria-expanded',String(!find('prefs').hidden))
 }
})()
