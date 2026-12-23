"use strict";

const labels = {
  language: { ru: "Язык", en: "Language", de: "Sprache" },
  network: { ru: "Сеть", en: "Network", de: "Netzwerk" },
  refresh: { ru: "Обновить", en: "Refresh", de: "Aktualisieren" },
  logout: { ru: "Выйти", en: "Sign out", de: "Abmelden" },
  login: { ru: "Вход в Merlin Link", en: "Sign in to Merlin Link", de: "Bei Merlin Link anmelden" },
  keyHint: {
    ru: "Введите ключ панели из этого файла на роутере.",
    en: "Enter the access key from this file on the router.",
    de: "Geben Sie den Zugangsschlüssel aus dieser Datei auf dem Router ein.",
  },
  accessKey: { ru: "Ключ доступа", en: "Access key", de: "Zugangsschlüssel" },
  openPanel: { ru: "Открыть панель", en: "Open dashboard", de: "Übersicht öffnen" },
  traffic: { ru: "Трафик LAN", en: "LAN traffic", de: "LAN-Datenverkehr" },
  minutes: { ru: "{n} мин", en: "{n} min", de: "{n} Min." },
  chart: {
    ru: "Скорость приёма и передачи",
    en: "Receive and transmit rates",
    de: "Empfangs- und Senderate",
  },
  search: {
    ru: "Поиск по имени, IP или MAC",
    en: "Search by name, IP or MAC",
    de: "Nach Name, IP oder MAC suchen",
  },
  band: { ru: "Диапазон", en: "Band", de: "Frequenzband" },
  allBands: { ru: "Все диапазоны", en: "All bands", de: "Alle Frequenzbänder" },
  band24: { ru: "2,4 ГГц", en: "2.4 GHz", de: "2,4 GHz" },
  band5: { ru: "5 ГГц", en: "5 GHz", de: "5 GHz" },
  wifiProfiles: { ru: "Профили Wi-Fi", en: "Wi-Fi profiles", de: "WLAN-Profile" },
  informURL: { ru: "Адрес inform", en: "Inform URL", de: "Inform-URL" },
  connect: { ru: "Подключить", en: "Connect", de: "Verbinden" },
  unlinkLocal: { ru: "Отвязать локально", en: "Unlink locally", de: "Lokal trennen" },
  pairHelp: {
    ru: "Подключайте только свой контроллер в доверенной сети. В UniFi Network выберите U6 Pro с указанным MAC и нажмите Adopt. Отключите автообновление точки.",
    en: "Use your own controller on a trusted network. In UniFi Network, select the U6 Pro with the MAC address shown here and click Adopt. Disable automatic updates for this access point.",
    de: "Verwenden Sie Ihren eigenen Controller in einem vertrauenswürdigen Netzwerk. Wählen Sie in UniFi Network den U6 Pro mit der angezeigten MAC-Adresse und klicken Sie auf „Adopt“. Deaktivieren Sie automatische Updates für diesen Access Point.",
  },
  events: { ru: "События агента", en: "Agent events", de: "Agentenprotokoll" },
  loading: {
    ru: "Подключение к агенту…",
    en: "Connecting to the agent…",
    de: "Verbindung zum Agenten wird hergestellt…",
  },
  close: { ru: "Закрыть", en: "Close", de: "Schließen" },
  cancel: { ru: "Отмена", en: "Cancel", de: "Abbrechen" },
  apply: { ru: "Применить", en: "Apply", de: "Anwenden" },
  noHandshake: { ru: "Нет обмена", en: "No handshake", de: "Kein Handshake" },
  seconds: { ru: "{n} с", en: "{n} s", de: "{n} Sek." },
  hours: { ru: "{n} ч", en: "{n} h", de: "{n} Std." },
  days: { ru: "{n} д", en: "{n} d", de: "{n} T." },
  elapsed: { ru: "{time} назад", en: "{time} ago", de: "vor {time}" },
  overview: { ru: "Обзор", en: "Overview", de: "Übersicht" },
  clients: { ru: "Клиенты", en: "Clients", de: "Clients" },
  networks: { ru: "Сети Wi-Fi", en: "Wi-Fi networks", de: "WLAN-Netze" },
  control: { ru: "Контроллер", en: "Controller", de: "Controller" },
  offline: { ru: "Без привязки", en: "Not paired", de: "Nicht gekoppelt" },
  pending: { ru: "Ожидание Adopt", en: "Awaiting adoption", de: "Warte auf Adoption" },
  provisioning: { ru: "Настройка", en: "Provisioning", de: "Wird eingerichtet" },
  connected: { ru: "Подключено", en: "Connected", de: "Verbunden" },
  error: { ru: "Ошибка связи", en: "Connection error", de: "Verbindungsfehler" },
  demo: { ru: "Деморежим", en: "Demo mode", de: "Demomodus" },
  guest: { ru: "Гостевая сеть", en: "Guest network", de: "Gastnetz" },
  iot: { ru: "Сеть IoT", en: "IoT network", de: "IoT-Netz" },
  enterKey: { ru: "Введите ключ панели", en: "Enter your access key", de: "Zugangsschlüssel eingeben" },
  badKey: {
    ru: "Ключ не подошёл. Проверьте его и повторите вход.",
    en: "Invalid access key. Check the key and try again.",
    de: "Ungültiger Zugangsschlüssel. Bitte prüfen und erneut eingeben.",
  },
  agentBusy: {
    ru: "Агент запускается или занят",
    en: "The agent is starting or busy",
    de: "Der Agent startet oder ist beschäftigt",
  },
  failed: { ru: "Ошибка запроса", en: "Request failed", de: "Anfrage fehlgeschlagen" },
  stale: {
    ru: "Нет связи с агентом. На экране последние полученные данные.",
    en: "The agent is unreachable. Showing the last available data.",
    de: "Agent nicht erreichbar. Die zuletzt empfangenen Daten werden angezeigt.",
  },
  disconnected: { ru: "Нет связи", en: "Disconnected", de: "Getrennt" },
  running: { ru: "Агент работает", en: "Agent running", de: "Agent aktiv" },
  noData: { ru: "Нет данных", en: "No data", de: "Keine Daten" },
  updated: { ru: "Обновлено в {time}", en: "Updated at {time}", de: "Aktualisiert um {time}" },
  locating: {
    ru: "UniFi запустил поиск этой точки доступа.",
    en: "UniFi is locating this access point.",
    de: "UniFi sucht diesen Access Point.",
  },
  router: { ru: "Маршрутизатор", en: "Router", de: "Router" },
  online: { ru: "В сети", en: "Online", de: "Online" },
  ip: { ru: "IP-адрес", en: "IP address", de: "IP-Adresse" },
  uptime: { ru: "Время работы", en: "Uptime", de: "Betriebszeit" },
  firmware: { ru: "Прошивка", en: "Firmware", de: "Firmware" },
  system: { ru: "Система", en: "System", de: "System" },
  cpu: { ru: "Процессор", en: "CPU", de: "CPU" },
  memory: { ru: "Память", en: "Memory", de: "Arbeitsspeicher" },
  wifiClients: { ru: "Клиенты Wi-Fi", en: "Wi-Fi clients", de: "WLAN-Clients" },
  manage: { ru: "Управление", en: "Manage", de: "Verwalten" },
  name: { ru: "Название", en: "Name", de: "Name" },
  channel: { ru: "Канал", en: "Channel", de: "Kanal" },
  off: { ru: "Выкл.", en: "Off", de: "Aus" },
  noNetworks: {
    ru: "Нет доступных сетей",
    en: "No networks available",
    de: "Keine Netzwerke verfügbar",
  },
  receive: { ru: "Приём", en: "Receive", de: "Empfang" },
  transmit: { ru: "Передача", en: "Transmit", de: "Senden" },
  mbps: { ru: "Мбит/с", en: "Mbps", de: "Mbit/s" },
  collecting: { ru: "Сбор статистики…", en: "Collecting data…", de: "Daten werden erfasst…" },
  device: { ru: "Устройство", en: "Device", de: "Gerät" },
  mac: { ru: "MAC-адрес", en: "MAC address", de: "MAC-Adresse" },
  signal: { ru: "Сигнал", en: "Signal", de: "Signal" },
  unnamed: { ru: "Без имени", en: "Unnamed", de: "Ohne Namen" },
  dbm: { ru: "дБм", en: "dBm", de: "dBm" },
  noMatches: {
    ru: "Клиентов с такими параметрами нет",
    en: "No matching clients",
    de: "Keine passenden Clients",
  },
  active: { ru: "Работает", en: "Active", de: "Aktiv" },
  disabled: { ru: "Выключен", en: "Disabled", de: "Deaktiviert" },
  auto: { ru: "Авто", en: "Auto", de: "Automatisch" },
  width: { ru: "Ширина", en: "Width", de: "Kanalbreite" },
  mhz: { ru: "МГц", en: "MHz", de: "MHz" },
  guestInfo: {
    ru: "2,4 и 5 ГГц · можно задать срок доступа",
    en: "2.4 and 5 GHz · optional time limit",
    de: "2,4 und 5 GHz · optionales Zeitlimit",
  },
  iotInfo: {
    ru: "2,4 ГГц · для устройств умного дома",
    en: "2.4 GHz · for smart home devices",
    de: "2,4 GHz · für Smart-Home-Geräte",
  },
  security: {
    ru: "WPA2 Personal · доступ к LAN выключен",
    en: "WPA2 Personal · LAN access disabled",
    de: "WPA2 Personal · LAN-Zugriff deaktiviert",
  },
  profileSSID: { ru: "SSID профиля", en: "Profile SSID", de: "Profil-SSID" },
  unset: { ru: "Не задан", en: "Not set", de: "Nicht festgelegt" },
  remove: { ru: "Удалить", en: "Remove", de: "Entfernen" },
  configure: { ru: "Настроить", en: "Configure", de: "Einrichten" },
  readOnlyInfo: {
    ru: "Только просмотр. Для записи на ветке 388 включите параметр write-on через SSH.",
    en: "Read only. On firmware 388, run write-on via SSH to enable changes.",
    de: "Nur Lesezugriff. Führen Sie unter Firmware 388 den Befehl write-on per SSH aus, um Änderungen zu erlauben.",
  },
  unifiConfig: { ru: "Конфигурация UniFi", en: "UniFi configuration", de: "UniFi-Konfiguration" },
  importHelp: {
    ru: "Для импорта выберите источник в настройках профиля. Переносятся только имя и пароль совместимой сети WPA2 Personal. Остальные параметры задаёт профиль ASUS.",
    en: "Choose a source in the profile settings. Only the name and password of a compatible WPA2 Personal network are imported. The ASUS profile controls all other settings.",
    de: "Wählen Sie in den Profileinstellungen eine Quelle. Nur Name und Passwort eines kompatiblen WPA2-Personal-Netzes werden importiert. Das ASUS-Profil bestimmt die übrigen Einstellungen.",
  },
  either: { ru: "Гостевая или IoT", en: "Guest or IoT", de: "Gast oder IoT" },
  iotOnly: { ru: "Только IoT", en: "IoT only", de: "Nur IoT" },
  readOnly: { ru: "Только просмотр", en: "Read only", de: "Nur Lesezugriff" },
  checkLink: {
    ru: "Проверить подключение контроллера",
    en: "Check controller connection",
    de: "Controller-Verbindung prüfen",
  },
  status: { ru: "Состояние", en: "Status", de: "Status" },
  profile: { ru: "Профиль", en: "Profile", de: "Profil" },
  virtualMAC: { ru: "Виртуальный MAC", en: "Virtual MAC", de: "Virtuelle MAC-Adresse" },
  notSet: { ru: "Не указан", en: "Not specified", de: "Nicht angegeben" },
  lastReply: { ru: "Последний ответ", en: "Last response", de: "Letzte Antwort" },
  protocol: { ru: "Протокол", en: "Protocol", de: "Protokoll" },
  configVersion: { ru: "Версия конфигурации", en: "Configuration version", de: "Konfigurationsversion" },
  demoSaved: {
    ru: "Изменено в деморежиме",
    en: "Changes applied in demo mode",
    de: "Änderungen im Demomodus übernommen",
  },
  saved: { ru: "Изменения сохранены", en: "Changes saved", de: "Änderungen gespeichert" },
  connectTitle: { ru: "Подключить UniFi", en: "Connect to UniFi", de: "Mit UniFi verbinden" },
  connectWarning: {
    ru: "Агент отправит данные о роутере, радиомодулях и клиентах Wi-Fi. Импорт сетей выполняется отдельно.",
    en: "The agent will send router, radio and Wi-Fi client data. Import networks separately.",
    de: "Der Agent sendet Daten zum Router, zu den Funkmodulen und zu WLAN-Clients. Netzwerke werden separat importiert.",
  },
  forgetTitle: { ru: "Отвязать контроллер", en: "Unlink controller", de: "Controller trennen" },
  forgetWarning: {
    ru: "Агент прекратит обмен, удалит локальный ключ и создаст новый виртуальный MAC. Профили ASUS останутся на месте. Удалите прежнюю точку из UniFi Network отдельно.",
    en: "The agent will stop communicating, delete the local pairing key and generate a new virtual MAC. Your ASUS profiles will remain. Remove the old access point from UniFi Network separately.",
    de: "Der Agent beendet die Verbindung, löscht den lokalen Kopplungsschlüssel und erstellt eine neue virtuelle MAC-Adresse. Die ASUS-Profile bleiben erhalten. Entfernen Sie den bisherigen Access Point separat aus UniFi Network.",
  },
  unlink: { ru: "Отвязать", en: "Unlink", de: "Trennen" },
  demoWarning: {
    ru: "Деморежим. Изменения хранятся до остановки демона.",
    en: "Demo mode. Changes last until the daemon stops.",
    de: "Demomodus. Änderungen bleiben bis zum Beenden des Dienstes erhalten.",
  },
  restartWarning: {
    ru: "Wi-Fi и межсетевой экран перезапустятся. Используйте проводное подключение.",
    en: "Wi-Fi and the firewall will restart. Use a wired connection.",
    de: "WLAN und Firewall werden neu gestartet. Verwenden Sie eine Kabelverbindung.",
  },
  removeTitle: { ru: "Удалить профиль", en: "Remove profile", de: "Profil entfernen" },
  restorePrompt: {
    ru: "Вернуть сохранённые значения для {ssid}?",
    en: "Restore the saved settings for {ssid}?",
    de: "Gespeicherte Einstellungen für {ssid} wiederherstellen?",
  },
  restore: { ru: "Восстановить", en: "Restore", de: "Wiederherstellen" },
  source: { ru: "Источник", en: "Source", de: "Quelle" },
  manual: { ru: "Задать вручную", en: "Enter manually", de: "Manuell eingeben" },
  ssid: { ru: "Название сети", en: "Network name", de: "Netzwerkname" },
  password: { ru: "Новый пароль WPA2", en: "New WPA2 password", de: "Neues WPA2-Passwort" },
  duration: { ru: "Доступ", en: "Access duration", de: "Zugriffsdauer" },
  fourHours: { ru: "4 часа", en: "4 hours", de: "4 Stunden" },
  oneDay: { ru: "1 день", en: "1 day", de: "1 Tag" },
  sevenDays: { ru: "7 дней", en: "7 days", de: "7 Tage" },
  unlimited: { ru: "Без ограничения", en: "Unlimited", de: "Unbegrenzt" },
  bothSlots: { ru: "wl0.2 и wl1.2", en: "wl0.2 and wl1.2", de: "wl0.2 und wl1.2" },
  profileNote: {
    ru: "Профиль {slots} · WPA2 / AES. Импорт из UniFi действует однократно.",
    en: "Profile {slots} · WPA2 / AES. UniFi settings are imported once.",
    de: "Profil {slots} · WPA2 / AES. Die UniFi-Einstellungen werden einmalig importiert.",
  },
  rollbackFailed: {
    ru: "{error}, откат не завершён: {reason}",
    en: "{error} · Rollback failed. {reason}",
    de: "{error} · Wiederherstellung fehlgeschlagen. {reason}",
  },
  rolledBack: {
    ru: "{error}, исходные значения восстановлены",
    en: "{error} · Original settings restored.",
    de: "{error} · Ursprüngliche Einstellungen wiederhergestellt.",
  },
};

const diagnostics = {
  "Демонстрационные данные. Все действия выполняются в памяти.": {
    en: "Demo data. All changes are temporary.",
    de: "Demodaten. Alle Änderungen sind vorübergehend.",
  },
  "Прервано применение профиля. Включите запись для отката.": {
    en: "Profile changes were interrupted. Enable writes to restore the previous settings.",
    de: "Profiländerung unterbrochen. Aktivieren Sie den Schreibzugriff zur Wiederherstellung.",
  },
  "Агент запущен": { en: "Agent started", de: "Agent gestartet" },
  "Нет свежих данных ASUS": { en: "No recent ASUS data", de: "Keine aktuellen ASUS-Daten" },
  "Ошибка резервной копии": { en: "Backup error", de: "Fehler der Sicherung" },
  "Получена конфигурация UniFi · сетей {value}. Профили применяются вручную.": {
    en: "UniFi configuration received · networks: {value}. Apply profiles manually.",
    de: "UniFi-Konfiguration empfangen · Netzwerke: {value}. Profile werden manuell angewendet.",
  },
  "Команда вне списка поддерживаемых действий": {
    en: "Unsupported controller command",
    de: "Nicht unterstützter Controller-Befehl",
  },
  "в деморежиме контроллер отключён": {
    en: "The controller is disabled in demo mode.",
    de: "Im Demomodus ist der Controller deaktiviert.",
  },
  "сначала отвяжите контроллер": {
    en: "Unlink the controller first.",
    de: "Trennen Sie zuerst den Controller.",
  },
  "Настроен адрес inform": { en: "Inform URL set", de: "Inform-URL festgelegt" },
  "Привязка удалена локально": { en: "Local pairing removed", de: "Lokale Kopplung entfernt" },
  "запись в NVRAM выключена": {
    en: "NVRAM writes are disabled.",
    de: "Schreibzugriff auf NVRAM deaktiviert.",
  },
  "обновите данные контроллера": {
    en: "Refresh the controller data.",
    de: "Aktualisieren Sie die Controller-Daten.",
  },
  "этот профиль не поддерживается": {
    en: "This profile is not supported.",
    de: "Dieses Profil wird nicht unterstützt.",
  },
  "сеть больше недоступна": {
    en: "This network is no longer available.",
    de: "Das Netzwerk ist nicht mehr verfügbar.",
  },
  "Изменены параметры дополнительной Wi-Fi сети": {
    en: "Additional Wi-Fi network settings changed",
    de: "Einstellungen des zusätzlichen WLANs geändert",
  },
  "неизвестное действие": { en: "Unknown action", de: "Unbekannte Aktion" },
  "UniFi · отключено": { en: "UniFi · disconnected", de: "UniFi · getrennt" },
  "UniFi · ожидание Adopt": { en: "UniFi · awaiting adoption", de: "UniFi · warte auf Adoption" },
  "UniFi · настройка": { en: "UniFi · provisioning", de: "UniFi · Einrichtung" },
  "UniFi · подключено": { en: "UniFi · connected", de: "UniFi · verbunden" },
  "ошибка {value}": { en: "Command failed · {value}", de: "Befehl fehlgeschlagen · {value}" },
  "ожидается RT-AX88U или TUF-AX5400": {
    en: "Expected RT-AX88U or TUF-AX5400",
    de: "RT-AX88U oder TUF-AX5400 erwartet",
  },
  "LAN IPv4 пока недоступен": { en: "LAN IPv4 is not ready", de: "LAN-IPv4 noch nicht verfügbar" },
  "{value} недоступен": { en: "{value} unavailable", de: "{value} nicht verfügbar" },
  "Нет данных о канале {value}": {
    en: "Channel data unavailable for {value}",
    de: "Keine Kanaldaten für {value}",
  },
  "Неизвестен BSSID {value}": { en: "Unknown BSSID for {value}", de: "Unbekannte BSSID für {value}" },
  "Нет списка клиентов {value}": {
    en: "Client list unavailable for {value}",
    de: "Keine Clientliste für {value}",
  },
  "Проверьте параметры запроса": {
    en: "Check the request parameters.",
    de: "Prüfen Sie die Anfrageparameter.",
  },
  "Агент занят": { en: "Agent busy", de: "Agent beschäftigt" },
  "SSID должен содержать от 1 до 32 байт без управляющих символов": {
    en: "The SSID must be 1–32 bytes with no control characters.",
    de: "Die SSID muss 1–32 Byte lang sein und darf keine Steuerzeichen enthalten.",
  },
  "пароль WPA2 должен содержать 8–63 печатных символа ASCII": {
    en: "The WPA2 password must contain 8–63 printable ASCII characters.",
    de: "Das WPA2-Passwort muss aus 8–63 druckbaren ASCII-Zeichen bestehen.",
  },
  "неизвестный профиль": { en: "Unknown profile", de: "Unbekanntes Profil" },
  "недопустимый срок доступа": { en: "Invalid access duration", de: "Ungültige Zugriffsdauer" },
  "неверный список параметров в резервной копии": {
    en: "Invalid settings in backup",
    de: "Ungültige Einstellungen in der Sicherung",
  },
  "копия от другой модели": {
    en: "Backup belongs to a different model",
    de: "Sicherung für ein anderes Modell",
  },
  "для записи нужен режим роутера на ветке 388 без SDN": {
    en: "Changes require router mode on firmware 388 without SDN.",
    de: "Änderungen erfordern den Routermodus unter Firmware 388 ohne SDN.",
  },
  "не подтверждена раскладка диапазонов ASUS": {
    en: "ASUS radio band mapping could not be verified.",
    de: "Die Zuordnung der ASUS-Frequenzbänder konnte nicht bestätigt werden.",
  },
  "нужно завершить восстановление при запуске": {
    en: "Complete recovery at startup first.",
    de: "Schließen Sie zuerst die Wiederherstellung beim Start ab.",
  },
  "нет сохранённого профиля": { en: "No saved profile", de: "Kein gespeichertes Profil" },
  "сначала удалите существующий профиль": {
    en: "Remove the existing profile first.",
    de: "Entfernen Sie zuerst das vorhandene Profil.",
  },
  "SSID уже используется": { en: "SSID already in use", de: "SSID wird bereits verwendet" },
  "слот занят или отсутствует: {value}": {
    en: "Slot in use or unavailable · {value}",
    de: "Profilplatz belegt oder nicht verfügbar · {value}",
  },
  "не подтверждена поддержка lanaccess": {
    en: "Could not verify lanaccess support.",
    de: "Unterstützung für lanaccess konnte nicht bestätigt werden.",
  },
  "параметр изменён вручную: {value}": {
    en: "Setting changed manually · {value}",
    de: "Einstellung manuell geändert · {value}",
  },
  "ошибка проверки {value}": {
    en: "Verification failed · {value}",
    de: "Prüfung fehlgeschlagen · {value}",
  },
  "журнал не соответствует модели или профилю": {
    en: "Recovery journal does not match model or profile.",
    de: "Das Wiederherstellungsprotokoll passt nicht zum Modell oder Profil.",
  },
  "требуется обычный файл с правами 0600": {
    en: "A regular file with permissions 0600 is required.",
    de: "Eine reguläre Datei mit den Rechten 0600 ist erforderlich.",
  },
  "повреждён файл {value}": { en: "Damaged file · {value}", de: "Beschädigte Datei · {value}" },
  "некорректный ответ inform": { en: "Invalid inform response", de: "Ungültige inform-Antwort" },
  "некорректный ответ inform ({value} байт)": {
    en: "Invalid inform response ({value} bytes)",
    de: "Ungültige inform-Antwort ({value} Byte)",
  },
  "нужен http://IPv4:порт/inform": {
    en: "Use http://IPv4:port/inform",
    de: "Verwenden Sie http://IPv4:Port/inform",
  },
  "укажите частный IPv4 и порт контроллера": {
    en: "Enter the controller’s private IPv4 address and port.",
    de: "Geben Sie die private IPv4-Adresse und den Port des Controllers ein.",
  },
  "нет связи с контроллером": { en: "Controller unreachable", de: "Controller nicht erreichbar" },
  "контроллер ответил HTTP {value}": {
    en: "Controller returned HTTP {value}",
    de: "Controller antwortete mit HTTP {value}",
  },
};

// The browser owns this preference. No router state or user data is translated.
const locales = { ru: "ru-RU", en: "en-GB", de: "de-DE" };
const languageKey = "merlin-link.language";
function preferredLanguage() {
  try {
    const saved = localStorage.getItem(languageKey);
    if (Object.hasOwn(locales, saved)) return saved;
  } catch {} // Storage may be disabled.
  for (const candidate of navigator.languages || [navigator.language]) {
    const code = candidate.toLowerCase().split("-")[0];
    if (Object.hasOwn(locales, code)) return code;
  }
  return "en";
}
let lang = preferredLanguage();
function tr(key, params = {}) {
  const values = labels[key];
  return (values[lang] ?? values.en).replace(/\{(\w+)\}/g, (_, name) => params[name]);
}

// The v0.1.0 API sends Russian diagnostic strings. Match only diagnostics,
// never SSIDs, hostnames or arbitrary text nodes from the router.
const messagePatterns = Object.entries(diagnostics)
  .filter(([source]) => source.includes("{value}"))
  .map(([source, values]) => ({ parts: source.split("{value}"), values }))
  .sort((a, b) => b.parts.join("").length - a.parts.join("").length);
function diagnostic(text) {
  if (!text || lang === "ru") return text;
  if (Object.hasOwn(diagnostics, text)) return diagnostics[text][lang];
  const failed = ", откат не завершён: ",
    restored = ", исходные значения восстановлены";
  if (text.includes(failed)) {
    const [error, reason] = text.split(failed);
    return tr("rollbackFailed", { error: diagnostic(error), reason: diagnostic(reason) });
  }
  if (text.endsWith(restored))
    return tr("rolledBack", { error: diagnostic(text.slice(0, -restored.length)) });
  for (const {
    parts: [prefix, suffix],
    values,
  } of messagePatterns) {
    if (text.startsWith(prefix) && text.endsWith(suffix)) {
      const value = text.slice(prefix.length, text.length - suffix.length);
      return values[lang].replace("{value}", () => value);
    }
  }
  return text;
}
function eventText(line) {
  const time = line.match(/^\d\d:\d\d:\d\d\s+/)?.[0] ?? "";
  return time + diagnostic(line.slice(time.length));
}
function translatePage() {
  document.documentElement.lang = lang;
  document.getElementById("language").value = lang;
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = tr(el.dataset.i18n, { n: el.dataset.min });
  });
  document.querySelectorAll("[data-label]").forEach((el) => {
    const label = tr(el.dataset.label);
    el.setAttribute("aria-label", label);
    if (el.matches("button,select")) el.title = label;
  });
  document.querySelectorAll("[data-placeholder]").forEach((el) => {
    el.placeholder = tr(el.dataset.placeholder);
  });
}
function changeLanguage(code) {
  if (!Object.hasOwn(locales, code)) return;
  lang = code;
  try {
    localStorage.setItem(languageKey, lang);
  } catch {}
  translatePage();
}
