package messaging

// Words are the labels around a guest's mail, in one language: the lines of the booking confirmation and the footer words.
type Words struct {
	Hotel, Room, CheckIn, CheckOut, BookingCode, Status, Total string
	Confirmed, Pending                                         string
	SendTransfer, HoldUntil                                    string // HoldUntil holds one %s: the time
	Manage, Policies, LinkLife                                 string
}

// OnPage stands in the arrival mail where the door code would be, in the guest's language: the code is never mailed.
func OnPage(locale string) string {
	if s, ok := onPage[locale]; ok {
		return s
	}
	return onPage["en"]
}

var onPage = map[string]string{
	"en": "(on your booking page)", "vi": "(trên trang đặt phòng của bạn)", "zh-Hans": "（见您的预订页面）", "hi": "(आपकी बुकिंग के पेज पर)",
	"es": "(en la página de tu reserva)", "fr": "(sur la page de votre réservation)", "pt": "(na página da sua reserva)",
	"ru": "(на странице вашего бронирования)", "ar": "(في صفحة حجزك)", "bn": "(আপনার বুকিং পেজে)", "ur": "(آپ کی بکنگ کے صفحے پر)",
}

// RightToLeft says whether a language reads from the right.
func RightToLeft(locale string) bool { return locale == "ar" || locale == "ur" }

// WordsFor returns the labels in the guest's language, in English when the language has none.
func WordsFor(locale string) Words {
	if w, ok := words[locale]; ok {
		return w
	}
	return words["en"]
}

// StatusWord writes a booking status in the guest's language; a status with no words stays as it is.
func (w Words) StatusWord(status string) string {
	switch status {
	case "confirmed":
		return w.Confirmed
	case "pending":
		return w.Pending
	}
	return status
}

var words = map[string]Words{
	"en": {"Hotel", "Room", "Check-in", "Check-out", "Booking code", "Status", "Total", "confirmed", "pending",
		"Send the transfer to:", "We hold your room until %s.", "Manage your booking", "Hotel policies",
		"The manage link works for 1 hour. After that, ask for a new one on the manage page."},
	"vi": {"Khách sạn", "Phòng", "Nhận phòng", "Trả phòng", "Mã đặt phòng", "Trạng thái", "Tổng cộng", "đã xác nhận", "đang chờ",
		"Hãy chuyển khoản đến:", "Chúng tôi giữ phòng cho bạn đến %s.", "Quản lý đặt phòng của bạn", "Chính sách của khách sạn",
		"Liên kết quản lý có hiệu lực trong 1 giờ. Sau đó, hãy yêu cầu liên kết mới trên trang quản lý."},
	"zh-Hans": {"酒店", "房间", "入住", "退房", "预订编号", "状态", "总计", "已确认", "待处理",
		"请将款项转至：", "我们为您保留房间至 %s。", "管理您的预订", "酒店政策",
		"管理链接 1 小时内有效。之后请在管理页面申请新的链接。"},
	"hi": {"होटल", "कमरा", "चेक-इन", "चेक-आउट", "बुकिंग कोड", "स्थिति", "कुल", "पुष्टि हो गई", "प्रतीक्षित",
		"कृपया ट्रांसफर यहाँ भेजें:", "हम आपका कमरा %s तक रोककर रखेंगे।", "अपनी बुकिंग संभालें", "होटल की नीतियाँ",
		"यह लिंक 1 घंटे तक काम करता है। उसके बाद, मैनेज पेज पर नया लिंक माँगें।"},
	"es": {"Hotel", "Habitación", "Entrada", "Salida", "Código de reserva", "Estado", "Total", "confirmada", "pendiente",
		"Envía la transferencia a:", "Mantenemos tu habitación hasta %s.", "Gestiona tu reserva", "Políticas del hotel",
		"El enlace de gestión funciona durante 1 hora. Después, pide uno nuevo en la página de gestión."},
	"fr": {"Hôtel", "Chambre", "Arrivée", "Départ", "Code de réservation", "Statut", "Total", "confirmée", "en attente",
		"Envoyez le virement à :", "Nous gardons votre chambre jusqu'au %s.", "Gérer votre réservation", "Politiques de l'hôtel",
		"Le lien de gestion est valable 1 heure. Ensuite, demandez-en un nouveau sur la page de gestion."},
	"pt": {"Hotel", "Quarto", "Check-in", "Check-out", "Código da reserva", "Situação", "Total", "confirmada", "pendente",
		"Envie a transferência para:", "Guardamos o seu quarto até %s.", "Gerir a sua reserva", "Políticas do hotel",
		"O link de gestão funciona por 1 hora. Depois, peça um novo na página de gestão."},
	"ru": {"Отель", "Номер", "Заезд", "Выезд", "Код бронирования", "Статус", "Итого", "подтверждено", "ожидает",
		"Отправьте перевод на:", "Мы держим ваш номер до %s.", "Управление бронированием", "Правила отеля",
		"Ссылка для управления действует 1 час. Потом запросите новую на странице управления."},
	"ar": {"الفندق", "الغرفة", "تسجيل الوصول", "تسجيل المغادرة", "رمز الحجز", "الحالة", "الإجمالي", "مؤكد", "قيد الانتظار",
		"أرسل التحويل إلى:", "نحتفظ بغرفتك حتى %s.", "إدارة حجزك", "سياسات الفندق",
		"رابط الإدارة يعمل لمدة ساعة واحدة. بعد ذلك اطلب رابطًا جديدًا من صفحة الإدارة."},
	"bn": {"হোটেল", "রুম", "চেক-ইন", "চেক-আউট", "বুকিং কোড", "অবস্থা", "মোট", "নিশ্চিত", "অপেক্ষমাণ",
		"ট্রান্সফারটি এখানে পাঠান:", "আমরা আপনার রুম %s পর্যন্ত রেখে দিচ্ছি।", "আপনার বুকিং পরিচালনা করুন", "হোটেলের নীতি",
		"ম্যানেজ লিংকটি ১ ঘণ্টা কাজ করে। এরপর ম্যানেজ পেজ থেকে নতুন লিংক চান।"},
	"ur": {"ہوٹل", "کمرہ", "چیک اِن", "چیک آؤٹ", "بکنگ کوڈ", "حالت", "کل", "تصدیق شدہ", "زیرِ التوا",
		"ٹرانسفر یہاں بھیجیں:", "ہم آپ کا کمرہ %s تک روکے رکھتے ہیں۔", "اپنی بکنگ سنبھالیں", "ہوٹل کی پالیسیاں",
		"مینیج لنک 1 گھنٹے تک کام کرتا ہے۔ اس کے بعد مینیج صفحے سے نیا لنک مانگیں۔"},
}

// translated holds the built-in texts of the two mails every guest gets, in the guests' languages. The English ones are in defaults.
// A hotel that has written its own English words keeps them for every guest; these are used only while the English words are still the built-in ones.
var translated = map[string]map[string]text{
	"vi": {
		"booking_confirmation": {"Đặt phòng {booking code} của bạn", "Xin chào {guest name},\nĐặt phòng {booking code} của bạn tại {hotel} đã được xác nhận. Chúng tôi rất mong được đón bạn vào {arrival date}."},
		"arrival_info":         {"Chuyến đến của bạn tại {hotel}", "Xin chào {guest name},\nChào mừng bạn đến {hotel}. Phòng, mã cửa và wifi của bạn nằm trên trang đặt phòng. Liên kết bên dưới chỉ dành cho riêng bạn."},
	},
	"zh-Hans": {
		"booking_confirmation": {"您的预订 {booking code}", "{guest name}，您好！\n您在 {hotel} 的预订 {booking code} 已确认。期待 {arrival date} 迎接您的到来。"},
		"arrival_info":         {"您在 {hotel} 的到店信息", "{guest name}，您好！\n欢迎入住 {hotel}。您的房间、门锁密码和 wifi 信息都在您的预订页面上。下面的链接仅供您本人使用。"},
	},
	"hi": {
		"booking_confirmation": {"आपकी बुकिंग {booking code}", "नमस्ते {guest name},\n{hotel} में आपकी बुकिंग {booking code} की पुष्टि हो गई है। हमें {arrival date} को आपका स्वागत करने की प्रतीक्षा है।"},
		"arrival_info":         {"{hotel} में आपका आगमन", "नमस्ते {guest name},\n{hotel} में आपका स्वागत है। आपका कमरा, दरवाज़े का कोड और वाई-फ़ाई आपकी बुकिंग के पेज पर हैं। नीचे दिया गया लिंक केवल आपके लिए है।"},
	},
	"es": {
		"booking_confirmation": {"Tu reserva {booking code}", "Hola {guest name},\nTu reserva {booking code} en {hotel} está confirmada. Te esperamos el {arrival date}."},
		"arrival_info":         {"Tu llegada a {hotel}", "Hola {guest name},\nTe damos la bienvenida a {hotel}. Tu habitación, el código de la puerta y el wifi están en la página de tu reserva. El enlace de abajo es solo para ti."},
	},
	"fr": {
		"booking_confirmation": {"Votre réservation {booking code}", "Bonjour {guest name},\nVotre réservation {booking code} à {hotel} est confirmée. Nous serons heureux de vous accueillir le {arrival date}."},
		"arrival_info":         {"Votre arrivée à {hotel}", "Bonjour {guest name},\nBienvenue à {hotel}. Votre chambre, le code de la porte et le wifi se trouvent sur la page de votre réservation. Le lien ci-dessous est réservé à vous seul."},
	},
	"pt": {
		"booking_confirmation": {"A sua reserva {booking code}", "Olá {guest name},\nA sua reserva {booking code} no {hotel} está confirmada. Esperamos recebê-lo em {arrival date}."},
		"arrival_info":         {"A sua chegada ao {hotel}", "Olá {guest name},\nBem-vindo ao {hotel}. O seu quarto, o código da porta e o wifi estão na página da sua reserva. O link abaixo é só para si."},
	},
	"ru": {
		"booking_confirmation": {"Ваше бронирование {booking code}", "Здравствуйте, {guest name}!\nВаше бронирование {booking code} в отеле {hotel} подтверждено. Ждём вас {arrival date}."},
		"arrival_info":         {"Ваш приезд в {hotel}", "Здравствуйте, {guest name}!\nДобро пожаловать в {hotel}. Номер, код от двери и wifi указаны на странице вашего бронирования. Ссылка ниже только для вас."},
	},
	"ar": {
		"booking_confirmation": {"حجزك {booking code}", "مرحبًا {guest name}،\nتم تأكيد حجزك {booking code} في {hotel}. نتطلع لاستقبالك في {arrival date}."},
		"arrival_info":         {"وصولك إلى {hotel}", "مرحبًا {guest name}،\nأهلًا بك في {hotel}. غرفتك ورمز الباب وشبكة الواي فاي في صفحة حجزك. الرابط أدناه لك وحدك."},
	},
	"bn": {
		"booking_confirmation": {"আপনার বুকিং {booking code}", "হ্যালো {guest name},\n{hotel}-এ আপনার বুকিং {booking code} নিশ্চিত হয়েছে। {arrival date} তারিখে আপনাকে স্বাগত জানাতে আমরা অপেক্ষায় আছি।"},
		"arrival_info":         {"{hotel}-এ আপনার আগমন", "হ্যালো {guest name},\n{hotel}-এ স্বাগতম। আপনার রুম, দরজার কোড এবং ওয়াইফাই আপনার বুকিং পেজে আছে। নিচের লিংকটি শুধু আপনার জন্য।"},
	},
	"ur": {
		"booking_confirmation": {"آپ کی بکنگ {booking code}", "السلام علیکم {guest name}،\n{hotel} میں آپ کی بکنگ {booking code} کی تصدیق ہو گئی ہے۔ ہمیں {arrival date} کو آپ کا استقبال کرنے کا انتظار ہے۔"},
		"arrival_info":         {"{hotel} میں آپ کی آمد", "السلام علیکم {guest name}،\n{hotel} میں خوش آمدید۔ آپ کا کمرہ، دروازے کا کوڈ اور وائی فائی آپ کی بکنگ کے صفحے پر ہیں۔ نیچے دیا گیا لنک صرف آپ کے لیے ہے۔"},
	},
}
