package db

import (
	"database/sql"
	"fmt"

	"lang-man/internal/models"

	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec(`PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;`); err != nil {
		conn.Close()
		return nil, fmt.Errorf("configure sqlite pragmas: %w", err)
	}

	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}

	if err := seed(conn); err != nil {
		conn.Close()
		return nil, fmt.Errorf("seed sqlite: %w", err)
	}

	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS idioms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		phrase TEXT NOT NULL UNIQUE,
		meaning_en TEXT NOT NULL,
		meaning_vi TEXT NOT NULL,
		literal_meaning TEXT NOT NULL DEFAULT '',
		example_en TEXT NOT NULL,
		example_vi TEXT NOT NULL,
		category TEXT NOT NULL DEFAULT 'Everyday',
		difficulty TEXT NOT NULL DEFAULT 'Intermediate',
		origin TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS user_progress (
		idiom_id INTEGER PRIMARY KEY REFERENCES idioms(id) ON DELETE CASCADE,
		status TEXT NOT NULL DEFAULT 'new',
		repetitions INTEGER NOT NULL DEFAULT 0,
		ease_factor REAL NOT NULL DEFAULT 2.5,
		interval_days INTEGER NOT NULL DEFAULT 0,
		next_review_at DATETIME,
		last_reviewed_at DATETIME,
		correct_count INTEGER NOT NULL DEFAULT 0,
		wrong_count INTEGER NOT NULL DEFAULT 0,
		is_favorite INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS word_phonetics (
		word TEXT PRIMARY KEY,
		phonetic TEXT NOT NULL
	);
	`
	_, err := conn.Exec(schema)
	return err
}

func seed(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM idioms`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	idioms := defaultIdioms()
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmtIdiom, err := tx.Prepare(`
		INSERT INTO idioms (phrase, meaning_en, meaning_vi, literal_meaning, example_en, example_vi, category, difficulty, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmtIdiom.Close()

	stmtProg, err := tx.Prepare(`
		INSERT INTO user_progress (idiom_id, status, repetitions, ease_factor, interval_days)
		VALUES (?, 'new', 0, 2.5, 0)
	`)
	if err != nil {
		return err
	}
	defer stmtProg.Close()

	for _, item := range idioms {
		res, err := stmtIdiom.Exec(
			item.Phrase,
			item.MeaningEN,
			item.MeaningVI,
			item.LiteralMeaning,
			item.ExampleEN,
			item.ExampleVI,
			item.Category,
			item.Difficulty,
			item.Origin,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if _, err := stmtProg.Exec(id); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func defaultIdioms() []models.CreateIdiomRequest {
	return []models.CreateIdiomRequest{
		{
			Phrase:         "Break the ice",
			MeaningEN:      "To initiate conversation in a socially awkward or tense situation",
			MeaningVI:      "Phá vỡ sự ngại ngùng ban đầu, bắt chuyện để không khí thoải mái hơn",
			LiteralMeaning: "Đập vỡ băng",
			ExampleEN:      "The host told a funny joke to break the ice at the networking event.",
			ExampleVI:      "Người dẫn chương trình kể một câu chuyện cười để phá vỡ sự ngại ngùng tại buổi giao lưu.",
			Category:       "Social",
			Difficulty:     "Beginner",
			Origin:         "From 19th-century ships breaking ice paths so other vessels could pass.",
		},
		{
			Phrase:         "Bite the bullet",
			MeaningEN:      "To force yourself to do something difficult or unpleasant that you have been avoiding",
			MeaningVI:      "Cắn răng chịu đựng, dũng cảm đối mặt với việc khó khăn",
			LiteralMeaning: "Cắn viên đạn",
			ExampleEN:      "I hate going to the dentist, so I just have to bite the bullet and schedule the appointment.",
			ExampleVI:      "Tôi ghét đi nha sĩ lắm, nên đành cắn răng đặt lịch hẹn thôi.",
			Category:       "Everyday",
			Difficulty:     "Intermediate",
			Origin:         "Attributed to wounded soldiers biting on a lead bullet during surgery before anesthesia.",
		},
		{
			Phrase:         "Hit the nail on the head",
			MeaningEN:      "To describe a situation or cause of a problem with exact accuracy",
			MeaningVI:      "Nói trúng phóc, đánh trúng trọng tâm vấn đề",
			LiteralMeaning: "Đóng trúng đầu đinh",
			ExampleEN:      "You hit the nail on the head—our onboarding flow is way too long.",
			ExampleVI:      "Bạn nói trúng phóc rồi đấy—quy trình hướng dẫn người mới của chúng ta quá dài.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "Comes from carpentry: hitting a nail squarely on its head drives it cleanly.",
		},
		{
			Phrase:         "Ballpark figure",
			MeaningEN:      "A rough numerical estimate",
			MeaningVI:      "Con số ước lượng đại khái, khoảng chừng",
			LiteralMeaning: "Con số trong sân bóng chày",
			ExampleEN:      "Can you give me a ballpark figure for how much the renovation will cost?",
			ExampleVI:      "Bạn có thể cho tôi con số ước lượng sơ bộ xem việc sửa nhà tốn khoảng bao nhiêu không?",
			Category:       "Work & Business",
			Difficulty:     "Intermediate",
			Origin:         "American baseball slang: within the ballpark means within a reasonable range.",
		},
		{
			Phrase:         "Cut corners",
			MeaningEN:      "To do something in the easiest, cheapest, or fastest way by skipping important steps",
			MeaningVI:      "Làm ẩu, bớt xén công đoạn để tiết kiệm thời gian hoặc tiền bạc",
			LiteralMeaning: "Cắt góc",
			ExampleEN:      "Never cut corners on safety inspections just to ship the product faster.",
			ExampleVI:      "Đừng bao giờ làm ẩu trong khâu kiểm tra an toàn chỉ để ra mắt sản phẩm nhanh hơn.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "Refers to taking a shortcut across corners rather than following the full path.",
		},
		{
			Phrase:         "On the fence",
			MeaningEN:      "Undecided or unsure about which side or option to choose",
			MeaningVI:      "Do dự, lưỡng lự chưa quyết định theo bên nào",
			LiteralMeaning: "Ngồi trên hàng rào",
			ExampleEN:      "I'm still on the fence about whether to accept the job offer in Austin.",
			ExampleVI:      "Tôi vẫn đang phân vân chưa biết có nên nhận lời mời làm việc ở Austin hay không.",
			Category:       "Emotions",
			Difficulty:     "Beginner",
			Origin:         "Pictures someone sitting atop a fence separating two properties, unwilling to step into either.",
		},
		{
			Phrase:         "Touch base",
			MeaningEN:      "To briefly make contact or check in with someone to update each other",
			MeaningVI:      "Liên lạc nhanh, cập nhật tình hình với ai đó",
			LiteralMeaning: "Chạm vào gôn (bóng chày)",
			ExampleEN:      "Let's touch base on Friday morning to review the launch checklist.",
			ExampleVI:      "Sáng thứ Sáu mình trao đổi nhanh để rà soát danh sách kiểm tra ra mắt nhé.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "American baseball term where runners must touch a base before advancing.",
		},
		{
			Phrase:         "Under the weather",
			MeaningEN:      "Feeling slightly sick, unwell, or low on energy",
			MeaningVI:      "Cảm thấy hơi mệt, khó ở trong người",
			LiteralMeaning: "Dưới thời tiết",
			ExampleEN:      "I'm feeling a bit under the weather today, so I'll work from home.",
			ExampleVI:      "Hôm nay tôi thấy hơi mệt trong người nên sẽ làm việc tại nhà.",
			Category:       "Everyday",
			Difficulty:     "Beginner",
			Origin:         "Nautical origin: seasick sailors were sent below deck, literally under the weather.",
		},
		{
			Phrase:         "Spill the beans",
			MeaningEN:      "To accidentally or prematurely reveal a secret",
			MeaningVI:      "Lỡ miệng tiết lộ bí mật",
			LiteralMeaning: "Làm đổ hạt đậu",
			ExampleEN:      "Don't spill the beans about the surprise party before Saturday!",
			ExampleVI:      "Đừng có lỡ miệng tiết lộ về bữa tiệc bất ngờ trước thứ Bảy đấy nhé!",
			Category:       "Social",
			Difficulty:     "Beginner",
			Origin:         "Possibly from ancient Greek voting using colored beans in a jar; knocking it over revealed the vote.",
		},
		{
			Phrase:         "Cost an arm and a leg",
			MeaningEN:      "To be extremely expensive",
			MeaningVI:      "Đắt cắt cổ, tốn rất nhiều tiền",
			LiteralMeaning: "Đáng giá một cánh tay và một cái chân",
			ExampleEN:      "Renting an apartment in downtown Manhattan costs an arm and a leg.",
			ExampleVI:      "Thuê căn hộ ở trung tâm Manhattan đắt cắt cổ.",
			Category:       "Money & Success",
			Difficulty:     "Beginner",
			Origin:         "Post-WWII American slang emphasizing an impossibly high price.",
		},
		{
			Phrase:         "Think outside the box",
			MeaningEN:      "To think creatively and explore unconventional solutions",
			MeaningVI:      "Tư duy đột phá, sáng tạo vượt ra ngoài khuôn khổ thông thường",
			LiteralMeaning: "Suy nghĩ bên ngoài chiếc hộp",
			ExampleEN:      "Our budget is tight, so we need to think outside the box for this campaign.",
			ExampleVI:      "Ngân sách của chúng ta eo hẹp nên cần tư duy đột phá cho chiến dịch này.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "Popularized by American management consultants in the 1970s using the nine-dot puzzle.",
		},
		{
			Phrase:         "Cold feet",
			MeaningEN:      "Sudden nervousness or loss of courage before a big commitment",
			MeaningVI:      "Chùn bước, lo lắng vào phút chót trước một quyết định lớn",
			LiteralMeaning: "Bàn chân lạnh",
			ExampleEN:      "He got cold feet right before signing the lease on the new restaurant.",
			ExampleVI:      "Anh ấy bỗng thấy chùn bước ngay trước khi ký hợp đồng thuê mặt bằng nhà hàng mới.",
			Category:       "Emotions",
			Difficulty:     "Intermediate",
			Origin:         "Used in late 19th-century America to describe soldiers or gamblers losing nerve.",
		},
		{
			Phrase:         "Get out of hand",
			MeaningEN:      "To become chaotic or impossible to control",
			MeaningVI:      "Mất kiểm soát, vượt quá tầm kiểm soát",
			LiteralMeaning: "Tuột khỏi bàn tay",
			ExampleEN:      "The debate in the comment section quickly got out of hand.",
			ExampleVI:      "Cuộc tranh luận trong phần bình luận nhanh chóng vượt quá tầm kiểm soát.",
			Category:       "Everyday",
			Difficulty:     "Beginner",
			Origin:         "From horseback riding: when reins slip out of the rider's hand, the horse bolts.",
		},
		{
			Phrase:         "Rain on someone's parade",
			MeaningEN:      "To spoil someone's happy moment or ruin their exciting plans",
			MeaningVI:      "Phá hỏng niềm vui, làm cụt hứng của ai đó",
			LiteralMeaning: "Đổ mưa lên buổi diễu hành của ai đó",
			ExampleEN:      "I hate to rain on your parade, but the client pushed the deadline up to Monday.",
			ExampleVI:      "Tôi không muốn làm bạn cụt hứng đâu, nhưng khách hàng vừa dời hạn chót lên thứ Hai rồi.",
			Category:       "Social",
			Difficulty:     "Intermediate",
			Origin:         "Mid-20th-century American expression imagining bad weather ruining an outdoor celebration.",
		},
		{
			Phrase:         "Play it by ear",
			MeaningEN:      "To improvise and decide how to handle a situation as it develops",
			MeaningVI:      "Tùy cơ ứng biến, tới đâu hay tới đó",
			LiteralMeaning: "Chơi nhạc bằng tai (không cần bản nhạc)",
			ExampleEN:      "We don't have a strict itinerary for Seattle—let's just play it by ear.",
			ExampleVI:      "Chúng ta không có lịch trình cứng cho chuyến đi Seattle—cứ tùy cơ ứng biến thôi.",
			Category:       "Everyday",
			Difficulty:     "Intermediate",
			Origin:         "Musical term for performing a song from memory without sheet music.",
		},
		{
			Phrase:         "Go the extra mile",
			MeaningEN:      "To make more effort than what is expected or required",
			MeaningVI:      "Nỗ lực vượt mong đợi, cố gắng hơn cả mức cần thiết",
			LiteralMeaning: "Đi thêm một dặm",
			ExampleEN:      "She always goes the extra mile to make sure new teammates feel welcome.",
			ExampleVI:      "Cô ấy luôn nỗ lực hết mình để đảm bảo các thành viên mới cảm thấy được chào đón.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "Derived from the biblical phrase about walking two miles when asked to walk one.",
		},
		{
			Phrase:         "Pull someone's leg",
			MeaningEN:      "To playfully tease or joke with someone by telling them something untrue",
			MeaningVI:      "Trêu chọc, nói đùa cho vui",
			LiteralMeaning: "Kéo chân ai đó",
			ExampleEN:      "Wait, did you really win the lottery, or are you just pulling my leg?",
			ExampleVI:      "Khoan đã, bạn trúng số thật à, hay đang trêu tôi đấy?",
			Category:       "Social",
			Difficulty:     "Intermediate",
			Origin:         "19th-century slang, possibly from street thieves tripping people or joking around.",
		},
		{
			Phrase:         "Silver lining",
			MeaningEN:      "A hopeful or positive aspect inside an otherwise bad situation",
			MeaningVI:      "Điểm sáng, mặt tích cực trong một tình huống xấu (trong cái rủi có cái may)",
			LiteralMeaning: "Viền bạc (của đám mây)",
			ExampleEN:      "Losing that contract hurt, but the silver lining is we now have time to rebuild our core app.",
			ExampleVI:      "Mất hợp đồng đó đúng là buồn, nhưng mặt tích cực là giờ chúng ta có thời gian xây lại ứng dụng cốt lõi.",
			Category:       "Emotions",
			Difficulty:     "Intermediate",
			Origin:         "From John Milton's 1634 poem 'Comus': every dark cloud has a silver lining.",
		},
		{
			Phrase:         "Wrap your head around",
			MeaningEN:      "To finally understand something complex or surprising",
			MeaningVI:      "Hiểu thấu, tiếp thu được một điều gì đó phức tạp hoặc gây bất ngờ",
			LiteralMeaning: "Quấn đầu quanh cái gì đó",
			ExampleEN:      "It took me a while to wrap my head around how distributed consensus works.",
			ExampleVI:      "Tôi mất một lúc lâu mới hiểu được cách cơ chế đồng thuận phân tán hoạt động.",
			Category:       "Everyday",
			Difficulty:     "Intermediate",
			Origin:         "Modern American idiom picturing the mind enveloping a difficult idea.",
		},
		{
			Phrase:         "Hit the sack",
			MeaningEN:      "To go to bed and go to sleep",
			MeaningVI:      "Đi ngủ",
			LiteralMeaning: "Đập vào bao tải",
			ExampleEN:      "I'm exhausted after that 10-hour flight—I'm going to hit the sack.",
			ExampleVI:      "Sau chuyến bay 10 tiếng tôi kiệt sức rồi—tôi đi ngủ đây.",
			Category:       "Everyday",
			Difficulty:     "Beginner",
			Origin:         "19th-century American slang referring to mattresses stuffed with hay inside a cloth sack.",
		},
		{
			Phrase:         "Call it a day",
			MeaningEN:      "To stop working on something for the rest of the day",
			MeaningVI:      "Nghỉ tay, kết thúc công việc trong ngày",
			LiteralMeaning: "Gọi nó là một ngày",
			ExampleEN:      "We've fixed all the critical bugs—let's call it a day and grab dinner.",
			ExampleVI:      "Mình đã sửa hết các lỗi nghiêm trọng rồi—nghỉ tay thôi rồi đi ăn tối nhé.",
			Category:       "Work & Business",
			Difficulty:     "Beginner",
			Origin:         "Originally 'call it half a day' in the 1830s when workers left early.",
		},
		{
			Phrase:         "Back to the drawing board",
			MeaningEN:      "To start planning something again because the previous attempt failed",
			MeaningVI:      "Làm lại từ đầu, quay lại bàn thiết kế vì kế hoạch trước thất bại",
			LiteralMeaning: "Quay lại bảng vẽ",
			ExampleEN:      "Users found the new checkout flow confusing, so it's back to the drawing board.",
			ExampleVI:      "Người dùng thấy quy trình thanh toán mới khó hiểu, nên phải thiết kế lại từ đầu thôi.",
			Category:       "Work & Business",
			Difficulty:     "Intermediate",
			Origin:         "From a 1941 New Yorker cartoon showing an engineer after a plane crash.",
		},
		{
			Phrase:         "Break the bank",
			MeaningEN:      "To cost more money than you can afford",
			MeaningVI:      "Làm cháy túi, tốn quá nhiều tiền vượt khả năng chi trả",
			LiteralMeaning: "Làm vỡ ngân hàng",
			ExampleEN:      "You can cook a great steak dinner at home without breaking the bank.",
			ExampleVI:      "Bạn hoàn toàn có thể tự nấu bữa bít tết ngon ở nhà mà không bị cháy túi.",
			Category:       "Money & Success",
			Difficulty:     "Beginner",
			Origin:         "From gambling in Monte Carlo where a player won more chips than the casino table held.",
		},
		{
			Phrase:         "In the same boat",
			MeaningEN:      "Sharing the exact same difficult situation as someone else",
			MeaningVI:      "Cùng chung cảnh ngộ, cùng hội cùng thuyền",
			LiteralMeaning: "Ở trên cùng một con thuyền",
			ExampleEN:      "Don't stress too much about the exam—everyone in the class is in the same boat.",
			ExampleVI:      "Đừng căng thẳng quá về kỳ thi—cả lớp đều đang cùng chung cảnh ngộ cả mà.",
			Category:       "Social",
			Difficulty:     "Beginner",
			Origin:         "Ancient Greek maritime metaphor for passengers facing the same storm at sea.",
		},
		{
			Phrase:         "Let the cat out of the bag",
			MeaningEN:      "To reveal a secret, often by accident",
			MeaningVI:      "Vô tình để lộ bí mật",
			LiteralMeaning: "Thả con mèo ra khỏi túi",
			ExampleEN:      "Someone let the cat out of the bag about the upcoming merger.",
			ExampleVI:      "Ai đó đã vô tình để lộ bí mật về thương vụ sáp nhập sắp tới.",
			Category:       "Social",
			Difficulty:     "Intermediate",
			Origin:         "18th-century market scam where sellers swapped a piglet in a sack for a cat.",
		},
		{
			Phrase:         "Bite off more than you can chew",
			MeaningEN:      "To take on a task or commitment that is too big to handle",
			MeaningVI:      "Tham thì thâm, ôm đồm quá nhiều việc vượt quá sức mình",
			LiteralMeaning: "Cắn miếng to hơn mức có thể nhai",
			ExampleEN:      "Taking five AP classes while working part-time might be biting off more than you can chew.",
			ExampleVI:      "Học năm môn nâng cao cùng lúc với làm bán thời gian có thể là hơi quá sức với bạn đấy.",
			Category:       "Everyday",
			Difficulty:     "Intermediate",
			Origin:         "19th-century American frontier expression from chewing tobacco.",
		},
		{
			Phrase:         "Burn the midnight oil",
			MeaningEN:      "To stay up late at night working or studying",
			MeaningVI:      "Thức khuya cày cuốc, làm việc hoặc học tập muộn",
			LiteralMeaning: "Đốt dầu lúc nửa đêm",
			ExampleEN:      "The engineering team burned the midnight oil to get the release out before Black Friday.",
			ExampleVI:      "Đội ngũ kỹ sư đã thức thâu đêm để kịp ra mắt bản cập nhật trước Black Friday.",
			Category:       "Work & Business",
			Difficulty:     "Intermediate",
			Origin:         "Refers to oil lamps used for lighting before electricity existed.",
		},
		{
			Phrase:         "A blessing in disguise",
			MeaningEN:      "Something that seems bad at first but turns out to be beneficial later",
			MeaningVI:      "Trong cái rủi có cái may, điều tốt đẹp ẩn sau một sự việc tưởng chừng tệ hại",
			LiteralMeaning: "Một phước lành được ngụy trang",
			ExampleEN:      "Missing that flight was a blessing in disguise because I met my co-founder at the airport.",
			ExampleVI:      "Lỡ chuyến bay đó hóa ra lại là may mắn vì nhờ vậy tôi gặp được người đồng sáng lập ở sân bay.",
			Category:       "Emotions",
			Difficulty:     "Intermediate",
			Origin:         "First recorded in a 1746 hymn by James Hervey.",
		},
		{
			Phrase:         "Steal someone's thunder",
			MeaningEN:      "To take credit or attention away from someone else's achievement or idea",
			MeaningVI:      "Cướp công, chiếm hết sự chú ý từ thành quả của người khác",
			LiteralMeaning: "Ăn cắp tiếng sấm của ai đó",
			ExampleEN:      "She announced her engagement at her sister's wedding and totally stole her thunder.",
			ExampleVI:      "Cô ấy thông báo đính hôn ngay tại đám cưới của em gái và chiếm hết sự chú ý.",
			Category:       "Social",
			Difficulty:     "Advanced",
			Origin:         "Coined by playwright John Dennis in 1709 when a rival theater used his thunder sound machine.",
		},
		{
			Phrase:         "Up in the air",
			MeaningEN:      "Uncertain, unresolved, or still waiting to be decided",
			MeaningVI:      "Còn bỏ ngỏ, chưa chắc chắn hoặc chưa được quyết định",
			LiteralMeaning: "Lơ lửng trên không",
			ExampleEN:      "Our Thanksgiving travel plans are still up in the air because of the snowstorm.",
			ExampleVI:      "Kế hoạch đi lại dịp Lễ Tạ ơn của chúng tôi vẫn còn bỏ ngỏ vì bão tuyết.",
			Category:       "Everyday",
			Difficulty:     "Intermediate",
			Origin:         "Pictures something tossed up without knowing where it will land.",
		},
	}
}
