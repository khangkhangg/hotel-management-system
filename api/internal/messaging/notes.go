package messaging

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GuestLocale is the language a stay was booked in, or the guest's own.
func GuestLocale(ctx context.Context, tx pgx.Tx, reservation uuid.UUID) (locale string, err error) {
	err = tx.QueryRow(ctx, `select coalesce(nullif(r.locale, ''), g.locale) from reservation r join guest g on g.id = r.guest_id where r.id = $1`, reservation).Scan(&locale)
	return locale, err
}

// Note returns a short mail to a guest in their language, or in English when the language has none. The words in {braces} come from v.
func Note(locale, key string, v map[string]string) (subject, body string) {
	t, ok := notes[locale][key]
	if !ok {
		t = notes["en"][key]
	}
	return Fill(t.subject, v), Fill(t.body, v)
}

var notes = map[string]map[string]text{
	"en": {
		"chat":              {"A reply from {hotel}", "{hotel} replied to your message about booking {code}:\n\n{reply}\n\nOpen your booking link to read the conversation and to reply. If the link has expired, ask for a new one on the booking page.\n"},
		"dates_approved":    {"Your new dates, booking {code}", "{hotel} answered your request for new dates on booking {code}: it was approved."},
		"dates_declined":    {"Your new dates, booking {code}", "{hotel} answered your request for new dates on booking {code}: it was declined, and your booking stays as it was."},
		"stars":             {"How was your stay?", "Thank you for staying at {hotel}, {name}.\nHow was your stay? Tap a star:\n{stars}\n\nThe links work for 14 days."},
		"link_hour":         {"Your booking link", "Open your booking: {link}\nThe link works for one hour."},
		"link_stay":         {"Your booking link", "Open your booking: {link}\nThe link works for your whole stay."},
		"request_confirmed": {"About your request", "{hotel}: your request for {name}{when} is confirmed."},
		"request_declined":  {"About your request", "{hotel}: we cannot do {name} this time. {reason}"},
		"request_moved":     {"About your request", "{hotel}: your request for {name} is moved to {date} at {time}."},
		"meal_accepted":     {"Your meal request was accepted", "Your request for {name} on {date} was accepted."},
		"meal_declined":     {"Your meal request was declined", "Your request for {name} on {date} was declined. Ask reception if you would like something else."},
	},
	"vi": {
		"chat":              {"Trả lời từ {hotel}", "{hotel} đã trả lời tin nhắn của bạn về đặt phòng {code}:\n\n{reply}\n\nMở liên kết đặt phòng để đọc cuộc trò chuyện và trả lời. Nếu liên kết đã hết hạn, hãy yêu cầu liên kết mới trên trang đặt phòng.\n"},
		"dates_approved":    {"Ngày mới của bạn, đặt phòng {code}", "{hotel} đã trả lời yêu cầu đổi ngày của đặt phòng {code}: yêu cầu được chấp nhận."},
		"dates_declined":    {"Ngày mới của bạn, đặt phòng {code}", "{hotel} đã trả lời yêu cầu đổi ngày của đặt phòng {code}: yêu cầu bị từ chối, đặt phòng của bạn giữ nguyên."},
		"stars":             {"Kỳ nghỉ của bạn thế nào?", "Cảm ơn bạn đã ở tại {hotel}, {name}.\nKỳ nghỉ của bạn thế nào? Hãy chọn số sao:\n{stars}\n\nCác liên kết có hiệu lực trong 14 ngày."},
		"link_hour":         {"Liên kết đặt phòng của bạn", "Mở đặt phòng của bạn: {link}\nLiên kết có hiệu lực trong một giờ."},
		"link_stay":         {"Liên kết đặt phòng của bạn", "Mở đặt phòng của bạn: {link}\nLiên kết có hiệu lực trong suốt kỳ nghỉ."},
		"request_confirmed": {"Về yêu cầu của bạn", "{hotel}: yêu cầu {name}{when} của bạn đã được xác nhận."},
		"request_declined":  {"Về yêu cầu của bạn", "{hotel}: lần này chúng tôi không thể thực hiện {name}. {reason}"},
		"request_moved":     {"Về yêu cầu của bạn", "{hotel}: yêu cầu {name} của bạn được chuyển sang {date} lúc {time}."},
		"meal_accepted":     {"Yêu cầu bữa ăn đã được chấp nhận", "Yêu cầu {name} ngày {date} của bạn đã được chấp nhận."},
		"meal_declined":     {"Yêu cầu bữa ăn bị từ chối", "Yêu cầu {name} ngày {date} của bạn đã bị từ chối. Hãy hỏi lễ tân nếu bạn muốn món khác."},
	},
	"zh-Hans": {
		"chat":              {"{hotel} 的回复", "{hotel} 回复了您关于预订 {code} 的消息：\n\n{reply}\n\n打开您的预订链接即可查看对话并回复。如链接已过期，请在预订页面申请新链接。\n"},
		"dates_approved":    {"您的新日期，预订 {code}", "{hotel} 已回复您对预订 {code} 的改期申请：已批准。"},
		"dates_declined":    {"您的新日期，预订 {code}", "{hotel} 已回复您对预订 {code} 的改期申请：未批准，您的预订保持不变。"},
		"stars":             {"您的入住体验如何？", "{name}，感谢您入住 {hotel}。\n您的入住体验如何？请点选星级：\n{stars}\n\n链接 14 天内有效。"},
		"link_hour":         {"您的预订链接", "打开您的预订：{link}\n链接一小时内有效。"},
		"link_stay":         {"您的预订链接", "打开您的预订：{link}\n链接在整个入住期间有效。"},
		"request_confirmed": {"关于您的请求", "{hotel}：您预约的 {name}{when} 已确认。"},
		"request_declined":  {"关于您的请求", "{hotel}：这次我们无法提供 {name}。{reason}"},
		"request_moved":     {"关于您的请求", "{hotel}：您预约的 {name} 已改到 {date} {time}。"},
		"meal_accepted":     {"您的餐食请求已接受", "您 {date} 的 {name} 请求已接受。"},
		"meal_declined":     {"您的餐食请求未被接受", "您 {date} 的 {name} 请求未被接受。如需其他餐食，请咨询前台。"},
	},
	"hi": {
		"chat":              {"{hotel} का जवाब", "{hotel} ने बुकिंग {code} के बारे में आपके संदेश का जवाब दिया है:\n\n{reply}\n\nबातचीत पढ़ने और जवाब देने के लिए अपना बुकिंग लिंक खोलें। लिंक पुराना हो गया हो तो बुकिंग पेज पर नया लिंक माँगें।\n"},
		"dates_approved":    {"आपकी नई तारीखें, बुकिंग {code}", "{hotel} ने बुकिंग {code} की नई तारीखों के अनुरोध का जवाब दिया है: इसे मंज़ूर कर लिया गया है।"},
		"dates_declined":    {"आपकी नई तारीखें, बुकिंग {code}", "{hotel} ने बुकिंग {code} की नई तारीखों के अनुरोध का जवाब दिया है: इसे मंज़ूर नहीं किया गया, आपकी बुकिंग पहले जैसी रहेगी।"},
		"stars":             {"आपका ठहरना कैसा रहा?", "{name}, {hotel} में ठहरने के लिए धन्यवाद।\nआपका ठहरना कैसा रहा? एक स्टार चुनें:\n{stars}\n\nये लिंक 14 दिन तक काम करते हैं।"},
		"link_hour":         {"आपका बुकिंग लिंक", "अपनी बुकिंग खोलें: {link}\nलिंक एक घंटे तक काम करता है।"},
		"link_stay":         {"आपका बुकिंग लिंक", "अपनी बुकिंग खोलें: {link}\nलिंक आपके पूरे ठहराव तक काम करता है।"},
		"request_confirmed": {"आपके अनुरोध के बारे में", "{hotel}: {name}{when} के लिए आपका अनुरोध पक्का हो गया है।"},
		"request_declined":  {"आपके अनुरोध के बारे में", "{hotel}: इस बार हम {name} नहीं कर सकते। {reason}"},
		"request_moved":     {"आपके अनुरोध के बारे में", "{hotel}: {name} का आपका अनुरोध {date} को {time} पर कर दिया गया है।"},
		"meal_accepted":     {"आपका भोजन अनुरोध मान लिया गया", "{date} के लिए {name} का आपका अनुरोध मान लिया गया है।"},
		"meal_declined":     {"आपका भोजन अनुरोध नहीं माना गया", "{date} के लिए {name} का आपका अनुरोध नहीं माना गया। कुछ और चाहें तो रिसेप्शन से पूछें।"},
	},
	"es": {
		"chat":              {"Respuesta de {hotel}", "{hotel} respondió a tu mensaje sobre la reserva {code}:\n\n{reply}\n\nAbre el enlace de tu reserva para leer la conversación y responder. Si el enlace ha caducado, pide uno nuevo en la página de reservas.\n"},
		"dates_approved":    {"Tus nuevas fechas, reserva {code}", "{hotel} respondió a tu solicitud de nuevas fechas de la reserva {code}: fue aprobada."},
		"dates_declined":    {"Tus nuevas fechas, reserva {code}", "{hotel} respondió a tu solicitud de nuevas fechas de la reserva {code}: fue rechazada y tu reserva queda como estaba."},
		"stars":             {"¿Qué tal tu estancia?", "Gracias por alojarte en {hotel}, {name}.\n¿Qué tal tu estancia? Toca una estrella:\n{stars}\n\nLos enlaces funcionan durante 14 días."},
		"link_hour":         {"El enlace de tu reserva", "Abre tu reserva: {link}\nEl enlace funciona durante una hora."},
		"link_stay":         {"El enlace de tu reserva", "Abre tu reserva: {link}\nEl enlace funciona durante toda tu estancia."},
		"request_confirmed": {"Sobre tu solicitud", "{hotel}: tu solicitud de {name}{when} está confirmada."},
		"request_declined":  {"Sobre tu solicitud", "{hotel}: esta vez no podemos ofrecer {name}. {reason}"},
		"request_moved":     {"Sobre tu solicitud", "{hotel}: tu solicitud de {name} pasa al {date} a las {time}."},
		"meal_accepted":     {"Tu pedido de comida fue aceptado", "Tu pedido de {name} para el {date} fue aceptado."},
		"meal_declined":     {"Tu pedido de comida fue rechazado", "Tu pedido de {name} para el {date} fue rechazado. Pregunta en recepción si quieres otra cosa."},
	},
	"fr": {
		"chat":              {"Réponse de {hotel}", "{hotel} a répondu à votre message sur la réservation {code} :\n\n{reply}\n\nOuvrez le lien de votre réservation pour lire la conversation et répondre. Si le lien a expiré, demandez-en un nouveau sur la page de réservation.\n"},
		"dates_approved":    {"Vos nouvelles dates, réservation {code}", "{hotel} a répondu à votre demande de nouvelles dates pour la réservation {code} : elle est acceptée."},
		"dates_declined":    {"Vos nouvelles dates, réservation {code}", "{hotel} a répondu à votre demande de nouvelles dates pour la réservation {code} : elle est refusée et votre réservation reste inchangée."},
		"stars":             {"Comment s'est passé votre séjour ?", "Merci d'avoir séjourné à {hotel}, {name}.\nComment s'est passé votre séjour ? Touchez une étoile :\n{stars}\n\nLes liens fonctionnent pendant 14 jours."},
		"link_hour":         {"Le lien de votre réservation", "Ouvrez votre réservation : {link}\nLe lien fonctionne pendant une heure."},
		"link_stay":         {"Le lien de votre réservation", "Ouvrez votre réservation : {link}\nLe lien fonctionne pendant tout votre séjour."},
		"request_confirmed": {"À propos de votre demande", "{hotel} : votre demande de {name}{when} est confirmée."},
		"request_declined":  {"À propos de votre demande", "{hotel} : nous ne pouvons pas assurer {name} cette fois. {reason}"},
		"request_moved":     {"À propos de votre demande", "{hotel} : votre demande de {name} est déplacée au {date} à {time}."},
		"meal_accepted":     {"Votre demande de repas est acceptée", "Votre demande de {name} le {date} est acceptée."},
		"meal_declined":     {"Votre demande de repas est refusée", "Votre demande de {name} le {date} est refusée. Demandez à la réception si vous souhaitez autre chose."},
	},
	"pt": {
		"chat":              {"Resposta de {hotel}", "{hotel} respondeu à sua mensagem sobre a reserva {code}:\n\n{reply}\n\nAbra o link da sua reserva para ler a conversa e responder. Se o link expirou, peça um novo na página de reservas.\n"},
		"dates_approved":    {"As suas novas datas, reserva {code}", "{hotel} respondeu ao seu pedido de novas datas da reserva {code}: foi aprovado."},
		"dates_declined":    {"As suas novas datas, reserva {code}", "{hotel} respondeu ao seu pedido de novas datas da reserva {code}: foi recusado e a sua reserva fica como estava."},
		"stars":             {"Como foi a sua estadia?", "Obrigado por ficar no {hotel}, {name}.\nComo foi a sua estadia? Toque numa estrela:\n{stars}\n\nOs links funcionam durante 14 dias."},
		"link_hour":         {"O link da sua reserva", "Abra a sua reserva: {link}\nO link funciona durante uma hora."},
		"link_stay":         {"O link da sua reserva", "Abra a sua reserva: {link}\nO link funciona durante toda a estadia."},
		"request_confirmed": {"Sobre o seu pedido", "{hotel}: o seu pedido de {name}{when} está confirmado."},
		"request_declined":  {"Sobre o seu pedido", "{hotel}: desta vez não conseguimos fazer {name}. {reason}"},
		"request_moved":     {"Sobre o seu pedido", "{hotel}: o seu pedido de {name} passou para {date} às {time}."},
		"meal_accepted":     {"O seu pedido de refeição foi aceite", "O seu pedido de {name} em {date} foi aceite."},
		"meal_declined":     {"O seu pedido de refeição foi recusado", "O seu pedido de {name} em {date} foi recusado. Pergunte na receção se quiser outra coisa."},
	},
	"ru": {
		"chat":              {"Ответ от {hotel}", "{hotel} ответил на ваше сообщение о бронировании {code}:\n\n{reply}\n\nОткройте ссылку бронирования, чтобы прочитать переписку и ответить. Если срок ссылки истёк, запросите новую на странице бронирования.\n"},
		"dates_approved":    {"Ваши новые даты, бронирование {code}", "{hotel} ответил на ваш запрос новых дат по бронированию {code}: он одобрен."},
		"dates_declined":    {"Ваши новые даты, бронирование {code}", "{hotel} ответил на ваш запрос новых дат по бронированию {code}: он отклонён, бронирование не изменилось."},
		"stars":             {"Как прошло ваше проживание?", "{name}, спасибо, что остановились в {hotel}.\nКак прошло ваше проживание? Выберите оценку:\n{stars}\n\nСсылки действуют 14 дней."},
		"link_hour":         {"Ссылка на ваше бронирование", "Откройте бронирование: {link}\nСсылка действует один час."},
		"link_stay":         {"Ссылка на ваше бронирование", "Откройте бронирование: {link}\nСсылка действует всё время проживания."},
		"request_confirmed": {"О вашем запросе", "{hotel}: ваш запрос на {name}{when} подтверждён."},
		"request_declined":  {"О вашем запросе", "{hotel}: в этот раз мы не сможем выполнить {name}. {reason}"},
		"request_moved":     {"О вашем запросе", "{hotel}: ваш запрос на {name} перенесён на {date}, {time}."},
		"meal_accepted":     {"Ваш запрос на еду принят", "Ваш запрос на {name} на {date} принят."},
		"meal_declined":     {"Ваш запрос на еду отклонён", "Ваш запрос на {name} на {date} отклонён. Если хотите что-то другое, спросите на стойке регистрации."},
	},
	"ar": {
		"chat":              {"رد من {hotel}", "ردّ {hotel} على رسالتك بشأن الحجز {code}:\n\n{reply}\n\nافتح رابط حجزك لقراءة المحادثة والرد. إذا انتهت صلاحية الرابط، فاطلب رابطًا جديدًا من صفحة الحجز.\n"},
		"dates_approved":    {"تواريخك الجديدة، الحجز {code}", "ردّ {hotel} على طلب تغيير تواريخ الحجز {code}: تمت الموافقة."},
		"dates_declined":    {"تواريخك الجديدة، الحجز {code}", "ردّ {hotel} على طلب تغيير تواريخ الحجز {code}: لم تتم الموافقة، ويبقى حجزك كما هو."},
		"stars":             {"كيف كانت إقامتك؟", "شكرًا لإقامتك في {hotel}، {name}.\nكيف كانت إقامتك؟ اختر نجمة:\n{stars}\n\nتعمل الروابط لمدة 14 يومًا."},
		"link_hour":         {"رابط حجزك", "افتح حجزك: {link}\nيعمل الرابط لمدة ساعة واحدة."},
		"link_stay":         {"رابط حجزك", "افتح حجزك: {link}\nيعمل الرابط طوال مدة إقامتك."},
		"request_confirmed": {"بخصوص طلبك", "{hotel}: تم تأكيد طلبك {name}{when}."},
		"request_declined":  {"بخصوص طلبك", "{hotel}: لا يمكننا تقديم {name} هذه المرة. {reason}"},
		"request_moved":     {"بخصوص طلبك", "{hotel}: تم نقل طلبك {name} إلى {date} الساعة {time}."},
		"meal_accepted":     {"تم قبول طلب وجبتك", "تم قبول طلبك {name} بتاريخ {date}."},
		"meal_declined":     {"تم رفض طلب وجبتك", "تم رفض طلبك {name} بتاريخ {date}. اسأل الاستقبال إن أردت شيئًا آخر."},
	},
	"bn": {
		"chat":              {"{hotel} থেকে উত্তর", "{hotel} বুকিং {code} নিয়ে আপনার বার্তার উত্তর দিয়েছে:\n\n{reply}\n\nকথোপকথন পড়তে ও উত্তর দিতে আপনার বুকিং লিংক খুলুন। লিংকের মেয়াদ শেষ হলে বুকিং পেজে নতুন লিংক চান।\n"},
		"dates_approved":    {"আপনার নতুন তারিখ, বুকিং {code}", "{hotel} বুকিং {code}-এর নতুন তারিখের অনুরোধের উত্তর দিয়েছে: এটি অনুমোদিত হয়েছে।"},
		"dates_declined":    {"আপনার নতুন তারিখ, বুকিং {code}", "{hotel} বুকিং {code}-এর নতুন তারিখের অনুরোধের উত্তর দিয়েছে: এটি অনুমোদিত হয়নি, আপনার বুকিং আগের মতোই থাকছে।"},
		"stars":             {"আপনার থাকা কেমন ছিল?", "{name}, {hotel}-এ থাকার জন্য ধন্যবাদ।\nআপনার থাকা কেমন ছিল? একটি তারা বেছে নিন:\n{stars}\n\nলিংকগুলো ১৪ দিন কাজ করবে।"},
		"link_hour":         {"আপনার বুকিং লিংক", "আপনার বুকিং খুলুন: {link}\nলিংকটি এক ঘণ্টা কাজ করবে।"},
		"link_stay":         {"আপনার বুকিং লিংক", "আপনার বুকিং খুলুন: {link}\nলিংকটি আপনার পুরো থাকার সময় কাজ করবে।"},
		"request_confirmed": {"আপনার অনুরোধ সম্পর্কে", "{hotel}: {name}{when}-এর জন্য আপনার অনুরোধ নিশ্চিত হয়েছে।"},
		"request_declined":  {"আপনার অনুরোধ সম্পর্কে", "{hotel}: এবার আমরা {name} করতে পারছি না। {reason}"},
		"request_moved":     {"আপনার অনুরোধ সম্পর্কে", "{hotel}: {name}-এর আপনার অনুরোধ {date} তারিখে {time}-এ সরানো হয়েছে।"},
		"meal_accepted":     {"আপনার খাবারের অনুরোধ গৃহীত হয়েছে", "{date} তারিখের {name}-এর অনুরোধ গৃহীত হয়েছে।"},
		"meal_declined":     {"আপনার খাবারের অনুরোধ গৃহীত হয়নি", "{date} তারিখের {name}-এর অনুরোধ গৃহীত হয়নি। অন্য কিছু চাইলে রিসেপশনে জিজ্ঞাসা করুন।"},
	},
	"ur": {
		"chat":              {"{hotel} کا جواب", "{hotel} نے بکنگ {code} کے بارے میں آپ کے پیغام کا جواب دیا ہے:\n\n{reply}\n\nگفتگو پڑھنے اور جواب دینے کے لیے اپنا بکنگ لنک کھولیں۔ اگر لنک کی مدت ختم ہو گئی ہو تو بکنگ کے صفحے پر نیا لنک مانگیں۔\n"},
		"dates_approved":    {"آپ کی نئی تاریخیں، بکنگ {code}", "{hotel} نے بکنگ {code} کی نئی تاریخوں کی درخواست کا جواب دیا ہے: اسے منظور کر لیا گیا ہے۔"},
		"dates_declined":    {"آپ کی نئی تاریخیں، بکنگ {code}", "{hotel} نے بکنگ {code} کی نئی تاریخوں کی درخواست کا جواب دیا ہے: اسے منظور نہیں کیا گیا، آپ کی بکنگ پہلے جیسی رہے گی۔"},
		"stars":             {"آپ کا قیام کیسا رہا؟", "{name}، {hotel} میں قیام کرنے کا شکریہ۔\nآپ کا قیام کیسا رہا؟ ایک ستارہ چنیں:\n{stars}\n\nیہ لنک 14 دن تک کام کرتے ہیں۔"},
		"link_hour":         {"آپ کا بکنگ لنک", "اپنی بکنگ کھولیں: {link}\nلنک ایک گھنٹے تک کام کرتا ہے۔"},
		"link_stay":         {"آپ کا بکنگ لنک", "اپنی بکنگ کھولیں: {link}\nلنک آپ کے پورے قیام تک کام کرتا ہے۔"},
		"request_confirmed": {"آپ کی درخواست کے بارے میں", "{hotel}: {name}{when} کے لیے آپ کی درخواست کی تصدیق ہو گئی ہے۔"},
		"request_declined":  {"آپ کی درخواست کے بارے میں", "{hotel}: اس بار ہم {name} نہیں کر سکتے۔ {reason}"},
		"request_moved":     {"آپ کی درخواست کے بارے میں", "{hotel}: {name} کی آپ کی درخواست {date} کو {time} پر منتقل کر دی گئی ہے۔"},
		"meal_accepted":     {"آپ کی کھانے کی درخواست منظور ہو گئی", "{date} کو {name} کی آپ کی درخواست منظور ہو گئی ہے۔"},
		"meal_declined":     {"آپ کی کھانے کی درخواست منظور نہیں ہوئی", "{date} کو {name} کی آپ کی درخواست منظور نہیں ہوئی۔ کچھ اور چاہیں تو ریسپشن سے پوچھیں۔"},
	},
}

// The other mails a rule sends, built in like the two in words.go.
func init() {
	for locale, mails := range ruleMails {
		for kind, t := range mails {
			translated[locale][kind] = t
		}
	}
}

var ruleMails = map[string]map[string]text{
	"vi": {
		"checkin_invite": {"Làm thủ tục trực tuyến trước khi đến", "Xin chào {guest name},\nBạn có thể điền phiếu đăng ký trực tuyến trước khi đến, để nhận phòng tại {hotel} chỉ mất một phút."},
		"reconfirm":      {"Vui lòng xác nhận kỳ nghỉ, đặt phòng {booking code}", "Xin chào {guest name},\nChúng tôi mong được đón bạn từ {arrival date}. Vui lòng xác nhận rằng bạn sẽ đến."},
		"room_ready":     {"Phòng của bạn đã sẵn sàng", "Phòng của bạn đã sẵn sàng. Bạn có thể đến lễ tân nhận chìa khóa bất cứ lúc nào."},
		"review_request": {"Kỳ nghỉ của bạn thế nào?", "Cảm ơn bạn đã ở cùng chúng tôi. Chúng tôi rất muốn nghe cảm nhận của bạn: bạn có thể để lại đánh giá ngắn trên trang đặt phòng."},
		"waiting_list":   {"Đã có phòng cho ngày của bạn", "Xin chào {guest name},\nĐã có phòng cho ngày bạn hỏi. Phòng dành cho khách đặt trước, vì vậy hãy đặt sớm."},
	},
	"zh-Hans": {
		"checkin_invite": {"到店前在线办理入住", "{guest name}，您好！\n您可以在到店前在线填写登记信息，在 {hotel} 办理入住只需一分钟。"},
		"reconfirm":      {"请确认您的入住，预订 {booking code}", "{guest name}，您好！\n期待您 {arrival date} 起入住。请确认您会到店。"},
		"room_ready":     {"您的房间已备好", "您的房间已备好。您可随时到前台领取钥匙。"},
		"review_request": {"您的入住体验如何？", "感谢您的入住。我们很想听听您的感受：您可以在预订页面留下简短评价。"},
		"waiting_list":   {"您想要的日期有空房了", "{guest name}，您好！\n您询问的日期有空房了。先订先得，请尽快预订。"},
	},
	"hi": {
		"checkin_invite": {"आने से पहले ऑनलाइन चेक-इन करें", "नमस्ते {guest name},\nआप आने से पहले अपना पंजीकरण ऑनलाइन भर सकते हैं, ताकि {hotel} में चेक-इन में बस एक मिनट लगे।"},
		"reconfirm":      {"कृपया अपने ठहराव की पुष्टि करें, बुकिंग {booking code}", "नमस्ते {guest name},\nहमें {arrival date} से आपके ठहरने की प्रतीक्षा है। कृपया पुष्टि करें कि आप आ रहे हैं।"},
		"room_ready":     {"आपका कमरा तैयार है", "आपका कमरा तैयार है। आप कभी भी फ्रंट डेस्क पर आकर अपनी चाबी ले सकते हैं।"},
		"review_request": {"आपका ठहरना कैसा रहा?", "हमारे यहाँ ठहरने के लिए धन्यवाद। हमें जानकर खुशी होगी कि अनुभव कैसा रहा: आप अपने बुकिंग पेज से एक छोटी समीक्षा दे सकते हैं।"},
		"waiting_list":   {"आपकी तारीखों के लिए कमरा खाली है", "नमस्ते {guest name},\nआपकी पूछी हुई तारीखों के लिए कमरा खाली है। कमरा पहले बुक करने वाले को मिलता है, इसलिए जल्दी बुक करें।"},
	},
	"es": {
		"checkin_invite": {"Haz el check-in en línea antes de llegar", "Hola {guest name},\nPuedes rellenar tu registro en línea antes de llegar, para que la entrada en {hotel} tarde solo un minuto."},
		"reconfirm":      {"Confirma tu estancia, reserva {booking code}", "Hola {guest name},\nEsperamos tu estancia a partir del {arrival date}. Confirma que vas a venir."},
		"room_ready":     {"Tu habitación está lista", "Tu habitación está lista. Puedes pasar por recepción cuando quieras a recoger la llave."},
		"review_request": {"¿Qué tal tu estancia?", "Gracias por alojarte con nosotros. Nos gustaría saber cómo te fue: puedes dejar una breve opinión en la página de tu reserva."},
		"waiting_list":   {"Hay una habitación libre para tus fechas", "Hola {guest name},\nHay una habitación libre para las fechas que pediste. Es para quien reserve primero, así que reserva pronto."},
	},
	"fr": {
		"checkin_invite": {"Enregistrez-vous en ligne avant votre arrivée", "Bonjour {guest name},\nVous pouvez remplir votre fiche en ligne avant d'arriver, pour que l'arrivée à {hotel} ne prenne qu'une minute."},
		"reconfirm":      {"Confirmez votre séjour, réservation {booking code}", "Bonjour {guest name},\nNous attendons votre séjour à partir du {arrival date}. Merci de confirmer votre venue."},
		"room_ready":     {"Votre chambre est prête", "Votre chambre est prête. Passez à la réception quand vous voulez pour prendre votre clé."},
		"review_request": {"Comment s'est passé votre séjour ?", "Merci d'avoir séjourné chez nous. Nous aimerions savoir comment cela s'est passé : laissez un court avis depuis la page de votre réservation."},
		"waiting_list":   {"Une chambre est libre à vos dates", "Bonjour {guest name},\nUne chambre est libre aux dates demandées. Elle revient au premier qui réserve, réservez donc vite."},
	},
	"pt": {
		"checkin_invite": {"Faça o check-in online antes de chegar", "Olá {guest name},\nPode preencher o seu registo online antes de chegar, para que o check-in no {hotel} demore apenas um minuto."},
		"reconfirm":      {"Confirme a sua estadia, reserva {booking code}", "Olá {guest name},\nEsperamos a sua estadia a partir de {arrival date}. Confirme que vem."},
		"room_ready":     {"O seu quarto está pronto", "O seu quarto está pronto. Pode ir à receção a qualquer hora buscar a chave."},
		"review_request": {"Como foi a sua estadia?", "Obrigado por ficar connosco. Gostaríamos de saber como correu: pode deixar uma breve avaliação na página da sua reserva."},
		"waiting_list":   {"Há um quarto livre nas suas datas", "Olá {guest name},\nHá um quarto livre nas datas que pediu. Fica para quem reservar primeiro, por isso reserve depressa."},
	},
	"ru": {
		"checkin_invite": {"Зарегистрируйтесь онлайн до приезда", "Здравствуйте, {guest name}!\nВы можете заполнить анкету онлайн до приезда, чтобы заселение в {hotel} заняло минуту."},
		"reconfirm":      {"Подтвердите проживание, бронирование {booking code}", "Здравствуйте, {guest name}!\nЖдём вас с {arrival date}. Пожалуйста, подтвердите, что приедете."},
		"room_ready":     {"Ваш номер готов", "Ваш номер готов. Подойдите за ключом на стойку регистрации в любое время."},
		"review_request": {"Как прошло ваше проживание?", "Спасибо, что остановились у нас. Нам интересно, как всё прошло: оставьте короткий отзыв на странице бронирования."},
		"waiting_list":   {"Освободился номер на ваши даты", "Здравствуйте, {guest name}!\nОсвободился номер на даты, о которых вы спрашивали. Он достанется тому, кто забронирует первым."},
	},
	"ar": {
		"checkin_invite": {"سجّل وصولك عبر الإنترنت قبل الحضور", "مرحبًا {guest name}،\nيمكنك تعبئة التسجيل عبر الإنترنت قبل وصولك، ليستغرق تسجيل الدخول في {hotel} دقيقة واحدة."},
		"reconfirm":      {"يرجى تأكيد إقامتك، الحجز {booking code}", "مرحبًا {guest name}،\nنتطلع لإقامتك ابتداءً من {arrival date}. يرجى تأكيد حضورك."},
		"room_ready":     {"غرفتك جاهزة", "غرفتك جاهزة. يمكنك الحضور إلى الاستقبال في أي وقت لاستلام المفتاح."},
		"review_request": {"كيف كانت إقامتك؟", "شكرًا لإقامتك معنا. يسعدنا أن نعرف كيف كانت: يمكنك ترك تقييم قصير من صفحة حجزك."},
		"waiting_list":   {"توجد غرفة متاحة لتواريخك", "مرحبًا {guest name}،\nتوجد غرفة متاحة للتواريخ التي طلبتها. الغرف لمن يحجز أولًا، لذا احجز قريبًا."},
	},
	"bn": {
		"checkin_invite": {"আসার আগে অনলাইনে চেক-ইন করুন", "হ্যালো {guest name},\nআসার আগেই অনলাইনে রেজিস্ট্রেশন পূরণ করতে পারেন, যাতে {hotel}-এ চেক-ইনে মাত্র এক মিনিট লাগে।"},
		"reconfirm":      {"আপনার থাকা নিশ্চিত করুন, বুকিং {booking code}", "হ্যালো {guest name},\n{arrival date} থেকে আপনার থাকার অপেক্ষায় আছি। আপনি আসছেন কিনা নিশ্চিত করুন।"},
		"room_ready":     {"আপনার রুম প্রস্তুত", "আপনার রুম প্রস্তুত। যেকোনো সময় ফ্রন্ট ডেস্কে এসে চাবি নিতে পারেন।"},
		"review_request": {"আপনার থাকা কেমন ছিল?", "আমাদের এখানে থাকার জন্য ধন্যবাদ। কেমন লাগল জানালে খুশি হব: বুকিং পেজ থেকে একটি ছোট রিভিউ দিতে পারেন।"},
		"waiting_list":   {"আপনার তারিখে একটি রুম খালি হয়েছে", "হ্যালো {guest name},\nআপনার চাওয়া তারিখে একটি রুম খালি হয়েছে। যিনি আগে বুক করবেন তিনিই পাবেন, তাই দ্রুত বুক করুন।"},
	},
	"ur": {
		"checkin_invite": {"آنے سے پہلے آن لائن چیک اِن کریں", "السلام علیکم {guest name}،\nآپ آنے سے پہلے اپنا اندراج آن لائن مکمل کر سکتے ہیں، تاکہ {hotel} میں چیک اِن میں صرف ایک منٹ لگے۔"},
		"reconfirm":      {"براہِ کرم اپنے قیام کی تصدیق کریں، بکنگ {booking code}", "السلام علیکم {guest name}،\nہمیں {arrival date} سے آپ کے قیام کا انتظار ہے۔ براہِ کرم تصدیق کریں کہ آپ آ رہے ہیں۔"},
		"room_ready":     {"آپ کا کمرہ تیار ہے", "آپ کا کمرہ تیار ہے۔ آپ کسی بھی وقت فرنٹ ڈیسک سے اپنی چابی لے سکتے ہیں۔"},
		"review_request": {"آپ کا قیام کیسا رہا؟", "ہمارے ساتھ قیام کرنے کا شکریہ۔ ہمیں جان کر خوشی ہو گی کہ کیسا رہا: آپ اپنے بکنگ کے صفحے سے مختصر رائے دے سکتے ہیں۔"},
		"waiting_list":   {"آپ کی تاریخوں پر ایک کمرہ خالی ہے", "السلام علیکم {guest name}،\nآپ کی مطلوبہ تاریخوں پر ایک کمرہ خالی ہے۔ جو پہلے بک کرے گا اسے ملے گا، اس لیے جلد بک کریں۔"},
	},
}
