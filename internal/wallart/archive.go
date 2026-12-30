package wallart

import "livedoki/internal/normalize"

// The band's notice covers reuse of its tour visuals, including artwork
// already held by the separate brand cache.
// https://mrsgreenapple.com/news/detail/20126
func AllowsTourArt(name string) bool {
	return normalize.Key(name) != normalize.Key(discographies["mrsgreenapple.com"].artist)
}

// Verified posters from past tours can disappear from current live listings.
// Keep only public source links here. The worker fetches images on demand
// with the same rate limits, URL checks and cache policy as new tour art.
var tourArchive = map[string][]Candidate{
	"ado-dokidokihimitsukichi-daigakuimo.com": {
		{Title: "Dome Tour 2025", Page: "https://www.universal-music.co.jp/ado/news/2025-07-10-4/",
			URL: "https://www.universal-music.co.jp/ado/wp-content/uploads/sites/3692/2025/07/Ado_\u3088\u3060\u304b_logo_KV_FIX-scaled.jpg"},
		{Title: "Japan Live Tour 2024", Page: "https://cloud9pro.co.jp/news/p/6960/",
			URL: "https://cloud9pro.co.jp/wp/wp-content/uploads/2024/05/e0c0a1c08b4f3a012051b7d1cae948c2-730x1024.jpeg"},
	},
	"vaundy.jp": {
		{Title: "Japan Arena Tour 2027-2028", Page: "https://vaundy.jp/news/detail/11145",
			URL: "https://s3-aop.plusmember.jp/prod/public/vaundy/contents/information/8b85923527be9b1dc0ea83897ede2f03.jpeg"},
		{Title: "HORO", Page: "https://vaundy.jp/news/detail/11144",
			URL: "https://s3-aop.plusmember.jp/prod/public/vaundy/contents/information/bbb51f1cb33332f6fbf628bb25aa49ec.jpeg"},
		{Title: "SILENCE", Page: "https://vaundy.jp/news/detail/10813",
			URL: "https://s3-aop.plusmember.jp/prod/public/vaundy/contents/information/537bc0bfa43f789c4499396cbe5eb01e.jpeg"},
	},
	"radwimps.jp": {
		{Title: "World Tour 2024 Asia", Page: "https://radwimps.jp/live/14713/",
			URL: "https://src-radwimps.s3.ap-northeast-1.amazonaws.com/wp-content/uploads/2024/04/14115528/tour2024_asia_0414-723x1024.jpg"},
		{Title: "World Tour 2024 Latin America", Page: "https://radwimps.jp/live/14690/",
			URL: "https://src-radwimps.s3.ap-northeast-1.amazonaws.com/wp-content/uploads/2024/01/09004313/tour2024_latinamerica_0104-723x1024.jpg"},
	},
	"hoshinogen.com": {
		{Title: "MAD HOPE Asia Tour", Page: "https://www.hoshinogen.com/news/detail/?id=88",
			URL: "https://www.hoshinogen.com/image.php?nid=381"},
		{Title: "MAD HOPE", Page: "https://www.hoshinogen.com/news/detail/?id=79",
			URL: "https://www.hoshinogen.com/image.php?nid=335"},
	},
	"backnumber.info": {
		{Title: "Grateful Yesterdays Tour 2026", Page: "https://backnumber.info/stadiumtour2026/",
			URL: "https://backnumber.info/static/backnumber/official/feature/stadiumtour2026_AHSKIs/assets/img/keyvisual-image.png"},
		{Title: "Anti Sleeps Tour 2024", Page: "https://backnumber.info/feature/tour2024",
			URL: "https://backnumber.info/static/backnumber/official/feature/tour2024_s5Tycx/ogpimg.png"},
		{Title: "In Your Humor Tour 2023", Page: "https://backnumber.info/feature/dometour2023",
			URL: "https://backnumber.info/static/backnumber/official/feature/dometour2023_4kfm5v/ogpimg.png"},
	},
	"yuika-official.jp": {
		{Title: "2nd Asia Tour", Page: "https://yuika-official.jp/mob/news/diarKijiShw.php?id=2076&ima=0104&site=YI",
			URL: "https://yuika-official.jp/img/22/kiji/22/YI_/SCH/EDU/YI_SCHEDULE_2076_1_jpg.jpg"},
		{Title: "Tokeiso 2", Page: "https://yuika-official.jp/mob/news/diarKijiShw.php?aff=ROBO004&id=2077&site=YI",
			URL: "https://yuika-official.jp/img/22/kiji/22/YI_/SCH/EDU/YI_SCHEDULE_2077_1_jpg.jpg"},
	},
	"yorushika.com": {
		{Title: "Live Tour 2026", Page: "https://yorushika.com/feature/livetour2026_ichininsho",
			URL: "https://yorushika.com/static/yorushika/official/feature/livetour2026/images/ph_main_Nwp3XGDwzD.jpg"},
		{Title: "Live Tour 2025", Page: "https://yorushika.com/news/detail/11688",
			URL: "https://aop-emtg-jp.s3-ap-northeast-1.amazonaws.com/prod/public/yorushika/contents/information/be647072fdd41439fa4bbf41b65e2010.jpg"},
	},
	"atarayo-jp.com": {
		{Title: "Yume-gatari Tour 2025", Page: "https://atarayo-jp.com/contents/933290",
			URL: "https://atarayo-jp.com/s3/skiyaki/uploads/ckeditor/pictures/733072/content_atarayo25_japan.png"},
		{Title: "First Asia Tour 2024", Page: "https://atarayo-jp.com/contents/876396",
			URL: "https://atarayo-jp.com/s3/skiyaki/uploads/ckeditor/pictures/679428/content_atarayo.jpeg"},
	},
	"aimer-web.jp": {
		{Title: "3 nuits Hong Kong", Page: "https://www.asiaworld-expo.com/zh-tc/whats-on/upcoming-events/events/aimer-asia-tour-in-hong-kong-2024/",
			URL: "https://www.asiaworld-expo.com/AsiaWorldExpoLocal/media/AWE/assets/images/upcoming-events/2024/aimer_1100-704_AWE_2.jpg?ext=.jpg"},
	},
	"373official.com": {
		{Title: "Earthtication 2025 in Bangkok", Page: "https://x-bomberth.com/20250604minami/",
			URL: "https://x-bomberth.com/wp-content/uploads/2025/06/2-5.jpg"},
	},
	"higedan.com": {
		{Title: "Asia Tour 2026", Page: "https://higedan.com/news/detail/101621?lang=en",
			URL: "https://aop-emtg-jp.s3.amazonaws.com/prod/public/officialhigedandism/contents/information/128c8689984e0a26c95abfd7403ada0f.jpg"},
		{Title: "Asia Tour 2026 Seoul", Page: "https://higedan.com/news/detail/101610",
			URL: "https://aop-emtg-jp.s3.amazonaws.com/prod/public/officialhigedandism/contents/information/5c3c1d30f486fd05d75ebe08d23111e7.jpg"},
	},
}
