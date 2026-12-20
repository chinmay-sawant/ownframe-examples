package main

import (
	"fmt"
	"html"
	"strings"
	"sync"
	"unicode/utf8"
)

// bld assigns running IDs ("p-001", "h-002" ...) across one article.
type bld struct {
	n   int
	out []Block
}

func (b *bld) id(letter string) string {
	b.n++
	return fmt.Sprintf("%s-%03d", letter, b.n)
}

func (b *bld) add(id, kind, markup string, lines int) {
	if lines < 1 {
		lines = 1
	}
	b.out = append(b.out, Block{ID: id, Kind: kind, HTML: markup, Lines: lines})
}

// textLen counts visible runes of simple markup (tags skipped).
func textLen(s string) int {
	in, n := false, 0
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			n++
		}
	}
	return n
}

func ceilDiv(a, d int) int { return (a + d - 1) / d }

func (b *bld) p(text string) { b.praw("", html.EscapeString(text), utf8.RuneCountInString(text)) }

// lede is the opening paragraph, a drop-cap candidate.
func (b *bld) lede(text string) {
	r, n := utf8.DecodeRuneInString(text)
	inner := `<span class="dc">` + html.EscapeString(string(r)) + `</span>` + html.EscapeString(text[n:])
	b.praw(` class="lede"`, inner, utf8.RuneCountInString(text))
}

// praw takes pre-escaped inline markup.
func (b *bld) praw(attrs, inner string, chars int) {
	id := b.id("p")
	if chars == 0 {
		chars = textLen(inner)
	}
	b.add(id, "p", fmt.Sprintf(`<p id="%s"%s>%s</p>`, id, attrs, inner), ceilDiv(chars, 95))
}

// pj is a CJK paragraph (denser: ~34 chars per line at the reference size).
func (b *bld) pj(text string) {
	id := b.id("p")
	b.add(id, "p", fmt.Sprintf(`<p id="%s">%s</p>`, id, html.EscapeString(text)),
		ceilDiv(utf8.RuneCountInString(text), 34))
}

func (b *bld) h2(text string) {
	id := b.id("h")
	b.add(id, "h2", fmt.Sprintf(`<h2 id="%s">%s</h2>`, id, html.EscapeString(text)), 3)
}

func (b *bld) h2raw(inner string) {
	id := b.id("h")
	b.add(id, "h2", fmt.Sprintf(`<h2 id="%s">%s</h2>`, id, inner), 3)
}

// fig: class is "round", "wide" or "" ; art is e.g. "bay".
func (b *bld) fig(class, art, caption string) {
	id := b.id("f")
	lines := 7
	cls := "fig"
	switch class {
	case "round":
		lines, cls = 5, "fig round"
	case "wide":
		lines, cls = 9, "fig wide"
	}
	b.add(id, "figure", fmt.Sprintf(`<figure class="%s" id="%s"><div class="art art-%s"></div><figcaption>%s</figcaption></figure>`,
		cls, id, art, html.EscapeString(caption)), lines)
}

func (b *bld) quote(text, cite string) {
	b.quoteAttr("", text, cite)
}

func (b *bld) quoteAttr(attrs, text, cite string) {
	id := b.id("q")
	b.add(id, "quote", fmt.Sprintf(`<blockquote class="pull" id="%s"%s><p>%s</p><cite>%s</cite></blockquote>`,
		id, attrs, html.EscapeString(text), html.EscapeString(cite)), ceilDiv(utf8.RuneCountInString(text), 70)+3)
}

func (b *bld) list(ordered bool, items []string) {
	id := b.id("l")
	var sb strings.Builder
	kind, open, closeTag := "list", "ul", "ul"
	attr := ""
	if ordered {
		kind, open, closeTag, attr = "olist", "ol", "ol", ` class="counted"`
	}
	fmt.Fprintf(&sb, `<%s%s id="%s">`, open, attr, id)
	for _, it := range items {
		fmt.Fprintf(&sb, "<li>%s</li>", html.EscapeString(it))
	}
	fmt.Fprintf(&sb, "</%s>", closeTag)
	b.add(id, kind, sb.String(), len(items)+1)
}

func (b *bld) table(caption string, head []string, rows [][]string) {
	id := b.id("t")
	var sb strings.Builder
	fmt.Fprintf(&sb, `<table class="data" id="%s"><caption>%s</caption><thead><tr>`, id, html.EscapeString(caption))
	for _, h := range head {
		fmt.Fprintf(&sb, "<th>%s</th>", html.EscapeString(h))
	}
	sb.WriteString("</tr></thead><tbody>")
	for _, r := range rows {
		sb.WriteString("<tr>")
		for j, c := range r {
			tag := "td"
			if j == 0 {
				tag = "th scope=\"row\""
			}
			end := "td"
			if j == 0 {
				end = "th"
			}
			fmt.Fprintf(&sb, "<%s>%s</%s>", tag, html.EscapeString(c), end)
		}
		sb.WriteString("</tr>")
	}
	sb.WriteString("</tbody></table>")
	b.add(id, "table", sb.String(), len(rows)+2)
}

// articles returns the three bundled stories: coast, kyoto, bidi.
var (
	articlesOnce  sync.Once
	articlesCache []Article
)

func articles() []Article {
	articlesOnce.Do(func() { articlesCache = buildArticles() })
	return articlesCache
}

func buildArticles() []Article {
	return []Article{coastArticle(), kyotoArticle(), bidiArticle()}
}

// articleByID falls back to the first article.
func articleByID(id string) Article {
	all := articles()
	for _, a := range all {
		if a.ID == id {
			return a
		}
	}
	return all[0]
}

func coastArticle() Article {
	b := &bld{}
	b.lede("The boats of Penhallow do not so much leave the harbour as get released from it, one at a time, like held breaths. At a quarter to five on a morning in late September the quay is dark except for the sodium lamp over the ice house, and the only sounds are diesel coughing awake and the slap of the incoming swell against the old granite wall.")
	b.p("Maren Tolliver, who has skippered the Girl Evelyn for twenty-six years, stands at her wheelhouse door with a mug of tea gone lukewarm in her fist. She is checking the sky the way other people check a phone. There is a band of pale green low in the east, and above it the stars are going out in ones and twos. “Dry till noon,” she says, to no one in particular. “Then we’ll see.”")
	b.p("Penhallow is a town of eleven hundred people and, on a good day, nineteen working boats. A century ago the harbour held three hundred and the pilchards came in such numbers that the sea off the headland turned the colour of pewter. Now the catch is smaller, the species are different, and the margins are thinner than the ropes. What has not changed is the hour. Everything here still begins in the dark.")
	b.fig("round", "bay", "Penhallow Bay at first light, seen from the end of the north quay.")
	b.p("By five the quay has filled with the small theatre of departure. Deckhands carry crates of ice down the slip in a chain that never seems organised and never drops a box. Somebody’s radio plays a shipping forecast to nobody. A black dog named Biscuit, who belongs to no boat and every boat, makes his round of the gangways in search of crusts, and is greeted by name at each.")
	b.p("Not everyone leaves. Wilf Hosking, seventy-eight, has not gone out since his knees gave up the argument in 2017, but he is on the quay every morning regardless, perched on a bollard in a flat cap with a flask between his boots. He says he comes to keep the boats honest. The skippers, passing him, raise two fingers from the wheel, the way you would to a bishop.")
	b.h2("The ice house")
	b.p("Every morning begins at the ice house, a squat, whitewashed building at the root of the quay that smells of cold iron and salt. Inside, Dai Penrose feeds frozen blocks into a hopper the size of a bathtub, and a rattling conveyor turns them into the glittering flakes that will keep a night’s catch alive until the market. He has done the job for thirty-one years and claims he can tell the weather by the sound the ice makes.")
	b.p("The building is older than the co-operative itself. It was put up in 1911 by a pilchard merchant who understood that a fish unrefrigerated is a fish already lost, and who built the walls two feet thick to prove it. Its original ice came by ship from Norway, cut from frozen lakes and packed in sawdust. Today the machines do the work, but the thick walls still hold the cold like a cellar holds a secret.")
	b.p("“Wet air, it sings,” he says, lifting a shovel of the stuff. “Dry air, it shatters. Hear that? Glass. It’ll be a clear one.” He is right, as it turns out. Nobody argues with Dai about ice. The co-operative that owns the building lost money on it for most of a decade before the last of the supermarket contracts arrived, and the ice house, loudest and least glamorous room in town, is what quietly keeps the fleet solvent.")
	b.quote("You can lie to a bank and you can lie to your wife, but you cannot lie to the ice. It tells you exactly how much fish you are going to have.", "Dai Penrose, ice-house keeper")
	b.p("Down on the water the first lamps are moving. The Girl Evelyn slides past the harbour light with her stern low under the weight of fuel and bait, a crew of three bent to their tasks in the glow of a work lamp. Behind her comes the Saoirse, then the blue-hulled Kittiwake, then a gap, then the rest in a ragged string, each one swallowed in turn by the grey beyond the breakwater.")
	b.p("Behind them the quay falls quiet again, and for a few minutes it is possible to hear the town waking: a shutter rattled up on the chandlery, the first bread van grinding down the hill, a woman somewhere singing over a kettle. The light on the water turns from lead to pearl. It is, the old men will tell you, the best twenty minutes of the day, and the only ones that cost nothing.")
	b.h2("What the sea gives now")
	b.p("The fishery has been reinvented more than once in Maren’s lifetime. Her father fished for pilchard and herring with drift nets and a stubborn faith in tradition. She grew up on crab and lobster pots, and on the long, miserable winters of trawling for whiting. These days a Penhallow boat is likely to work three or four methods in a season, switching with the tides, the quotas and the price of fuel.")
	b.p("The catch itself has migrated. Warmer water has carried red mullet and john dory into the bay, species that older fishermen remember seeing perhaps once in a decade, and has pushed the cod north to colder ground. Sea bass, once a summer rarity, now arrives in spring and lingers into November. Some of the changes are gifts. Others, like the vanishing of the autumn herring that gave the town its festival, are plain loss.")
	b.p("Maren is careful not to sound like a scientist, and careful, too, not to sound like a sceptic. “I don’t know why it’s happening,” she says. “I know the bass are here, and they weren’t when I started, and the cod are gone, and they were. You can call that what you like. I call it Tuesday.” The fishery adapts, because it has to; a skipper who waits for certainty waits ashore.")
	b.table("Landings at Penhallow by species, tonnes per month, summer 2025", []string{"Species", "Jun", "Jul", "Aug", "Sep"}, [][]string{
		{"Brown crab", "14.2", "16.8", "18.4", "15.1"},
		{"Lobster", "3.1", "4.0", "4.6", "3.7"},
		{"Sea bass", "2.4", "3.3", "3.9", "5.2"},
		{"Red mullet", "0.8", "1.9", "3.4", "4.6"},
		{"Mackerel", "21.5", "17.0", "9.2", "6.3"},
		{"Whiting", "5.6", "4.1", "3.2", "2.8"},
	})
	b.p("The table above comes from the co-operative’s ledger and is, as the secretary admits, “honest to the nearest crate.” The mackerel decline across the summer is seasonal and expected. The climb in red mullet is not. Three years ago the co-operative did not bother to record the species at all, and the line for it in the ledger was added in a different pen.")
	b.p("Behind the numbers sits the unglamorous question of who may catch what. Quotas for the main species are set far away and traded like currency, and a small boat such as the Girl Evelyn often leases the right to land a fish she can already see in her nets. The co-operative pools its allowances so that no single boat is stranded, an arrangement the secretary calls “communism with better manners.”")
	b.h2("Out beyond the breakwater")
	b.p("Beyond the breakwater the swell lifts the Girl Evelyn with a long, easy motion, and the lights of the town shrink to a thin gold seam along the cliff. Maren hands the wheel to her son Jory, who is nineteen and has been fishing since he could be trusted not to fall off the boat. She goes aft to inspect the pots, running a gloved hand along the lines.")
	b.p("The pots are hauled by a hydraulic winch that groans like an old door, and each one comes up streaming, a wicker-and-steel cage of crabs, whelks and the occasional furious lobster. Jory measures each against a brass gauge, tosses the undersized back with a practised flick, and stacks the keepers in a tank of circulating seawater. His mother watches the rhythm of it and says nothing, which from her is praise.")
	b.p("The crew works in a silence that is not unfriendly. Jory handles the pots, a deckhand named Teague baits and stacks, and Maren reads the sounder, calling out depths in a flat, unemphatic voice. Nothing is said that does not need saying. Every so often one of them hums a few bars of something, and the others ignore it, the way you ignore a clock you have learned to live with.")
	b.fig("wide", "boats", "The inshore fleet strings out beyond the breakwater as the light grows.")
	b.p("There is a craft in all of this that does not survive being written down. Where to set a string of pots depends on the bottom, the run of the tide, the memory of last year’s weather and a dozen things Maren could not list if you paid her. She calls it “knowing the ground.” Her notebooks, thick with pencilled numbers and smudged compass bearings, are the closest she has come to writing it down, and she keeps them locked in the wheelhouse.")
	b.p("By seven the sun has cleared the headland, and the sea changes character. The grey goes out of it, replaced by a hard, sparkling blue shot through with long copper bars of light. Gannets begin to fold themselves into the water in white arrows. A seal rises, considers the Girl Evelyn, and sinks again with an air of having expected better of her.")
	b.p("They have been out almost three hours when the first mackerel shoal shows on the sounder, a dense smear of orange across the screen, thirty fathoms down. Jory looks at his mother. She shakes her head. The quota for the week is nearly filled, and a boat that takes what it should not will be remembered for it. The smear drifts off the screen and out of the story.")
	b.h2("The auction")
	b.p("Back on the quay the auction begins at half past nine, though “auction” is generous for what happens. Buyers in rubber boots and fleece jackets walk the line of crates with their hands in their pockets, nodding at each other and at the fish, while the market clerk chalks prices on a board that has been repainted so many times its surface is the texture of bark.")
	b.p("The bidding is almost silent. A raised eyebrow, a finger lifted from a coat sleeve, and a price changes. Visitors who stumble on it at the wrong moment tend to stand very still, afraid they will accidentally buy a ton of pollack. Priya Raman, who runs the seafood counter at three restaurants in the city and drives down twice a week, says it is the only market she has ever visited where she had to be taught not to wave.")
	b.p("The clerk, a brisk woman named Olwen Carne who has chalked the board since the old clerk retired, keeps the pace brisk and the temper even. She knows every buyer by his boots and every skipper by her handwriting on the crate labels. A disputed grade is settled in two sentences. A genuine grievance, which is rarer, is carried quietly into the back office and not mentioned again.")
	b.quote("People think the sea is the hard part. The hard part is that the sea does not care what the price is.", "Maren Tolliver, skipper of the Girl Evelyn")
	b.p("By eleven the crates are gone, loaded into refrigerated vans that will reach Bristol by teatime and London by dinner. A fish that was swimming at dawn will be on a plate before dark. This is the part of the story the diners never see, and the part the fishermen would most like them to understand: the distance between the sea and the table is now measured in hours, and the whole distance is walked by hand.")
	b.p("Priya, loading her own van, lifts a bass to the light and turns it so the scales flash. “Look at the eye,” she says. “Clear as water. That’s the whole secret, and nobody believes it’s that simple.” She pays a fair price without haggling, and for that the skippers rate her above any other buyer on the quay, cheap restaurants and expensive ones alike.")
	b.fig("", "market", "Crates of bass, mullet and mackerel wait for the clerk’s chalk.")
	b.h2("A town in the margin")
	b.p("Penhallow is not a picturesque town by accident, but neither is it a museum. The harbour front has a chandlery, a chip shop that closes when the fish run out, and a pub called the Lamp that opens at six for the night men coming home. Above the quay the terraces step up the hill in pastel rows, and the washing hangs between them, and everyone knows whose it is.")
	b.p("The sea itself has no sentiment about any of it. A gale in March took the roof off the net loft and sent a pontoon wandering across the harbour like a drunk. The repair bill came to more than the co-operative makes in a month, and was met without a meeting, simply because three skippers went round with a bucket. That, too, is part of how the place survives.")
	b.p("Second homes have changed the arithmetic. Of the two hundred and forty houses in the old town, nearly a third stand dark through the winter, their owners in Surrey or Zurich. The primary school has forty-one pupils. The bus runs three times a day. Jory, who would like to stay, has looked at the price of a flat above the chandlery and laughed in the way you laugh at a joke that is also a bill.")
	b.p("Yet the harbour has held on, and for reasons that are not sentimental. The co-operative owns the ice house, the fuel pump and the market hall outright. When a boat is lost, as the Morwenna was lost in the January gale two winters ago, the fleet clubs together within a day to lend a hull and a crew. It is an old and clumsy system, which is to say a system that works.")
	b.p("There is a younger generation, too, though fewer of them than the town would like. Nia Carne, twenty-two, trained as a marine biologist in Plymouth and came home to run the co-operative’s data. She tags a sample of every landing, files it with the research council, and is the reason the ledger now has a line for red mullet. “Somebody has to write it down,” she says, “before it turns into folklore.”")
	b.p("The numbers are there for anyone who wants to read them. The fleet is smaller than it was, yet the value of what it lands has risen steadily, as fish are sold fresher and closer, with fewer hands between the hook and the plate. Here is how the co-operative’s plan for the next five years breaks down, in order of the cost to the members:")
	b.list(false, []string{
		"Replace the sixty-year-old fuel pump and its leaking tank before the insurers insist.",
		"Install solar panels on the market hall roof to cut the ice house’s power bill by a third.",
		"Fund two apprenticeships a year for under-twenty-fives from the town.",
		"Rebuild the south slip, which has not been safe at low water since 2019.",
		"Open a small shop on the quay selling direct to residents and visitors.",
	})
	b.p("None of it is glamorous. None of it appears in the brochures that bring the walkers in August. But Maren, asked what would keep Penhallow alive, does not mention tourism or heritage or a clever scheme. She says, flatly, “Boats that make money. Everything else follows from that.”")
	b.p("The argument about the future runs, as it always has, across the pub tables. Some want to sell the market hall for flats and be done with it. Others want to turn the whole quay into an attraction with a gift shop and a glass-bottomed boat. A third party, the most stubborn, wants simply to be left alone. All three are sincere, and none of them will win outright, which is, again, how the town survives.")
	b.h2("The walk home")
	b.p("Late in the morning, with the catch sold and the decks hosed down, the crews of the Girl Evelyn and the Saoirse sit on upturned crates outside the Lamp with mugs of tea, their oilskins steaming in the sun. It is the one hour of the day when nobody is in a hurry. The talk is of engines, tides, a nephew’s wedding, a rumour about a new quota. Biscuit the dog sleeps across three pairs of boots.")
	b.p("Maren does not sit for long. She walks the length of the north quay, as she does every day, checking mooring lines, nodding at the gulls, and stopping at the end where the wall turns in on itself to form a little round pool of sheltered water. A few kids dangle lines for crabs. She has done the same on the same stones, a long time ago, with her father’s hand on the back of her coat.")
	b.p("This is, in the end, what the place gives you: not a view, though the view is good, but a sense that the day has a shape and you are inside it. People come from the city to photograph the boats and leave oddly quiet. They cannot say why. Maren could tell them. The boats are doing something, all day, that is plainly worth doing, and a visitor does not often see that.")
	b.fig("", "harbour", "The inner harbour at slack water, Penhallow’s oldest quay on the left.")
	b.p("Before she goes she makes the same small ritual of looking out at the bay, shading her eyes against the glare. There is a boat on the horizon, small and dark, working a line she cannot quite make out. It might be the Kittiwake. It might be one of the visiting trawlers from the east. In the end it does not matter. The water is lit, the tide is turning, and tomorrow there will be another dark morning to start in.")
	b.p("She tosses the cold dregs of her tea over the wall and turns toward home, a short, square, unhurried figure going up the hill between the pastel houses. Behind her the harbour settles into its afternoon stillness, the hulls ticking gently against the fenders, the last ice melting into the drains. The town does not exactly sleep. It waits, as it always has, for the light to fail and the lamps to come on.")
	b.h2("How a morning runs")
	b.p("Visitors often ask what a working day on the quay actually looks like. It is less a sequence than a set of overlapping routines, each depending on the one before it. The harbour master keeps the official version on a card pinned inside the ice house door, and Dai keeps a better one in his head. Roughly, the order goes like this:")
	b.list(true, []string{
		"Four-thirty: the ice house opens and the first boats take on flake ice and fuel.",
		"Five o’clock: the earliest boats clear the breakwater with the tide behind them.",
		"Seven-thirty: the first strings of pots are hauled and the grading begins on deck.",
		"Nine-thirty: the boats return and the market clerk starts chalking the board.",
		"Eleven o’clock: the vans leave for the city and the quay is washed down.",
		"Noon: tea at the Lamp, and the argument about tomorrow’s weather begins.",
	})
	b.p("Nobody on the quay would describe any of this as a schedule. Ask Maren and she will say that it is simply what time it is. The tide does not wait for the kettle, and a boat that misses its window loses a whole day. That discipline, learned young and enforced by the water itself, is perhaps the real inheritance of a fishing town, and the one thing that cannot be sold to a second-home buyer.")
	b.p("The evening brings its own quiet. When the light goes amber the quay empties, the lamp over the ice house flickers on, and the swell against the granite takes up its slow, patient conversation again. Somewhere out beyond the headland a late boat is turning for home. Somebody will be on the quay to take its lines, as somebody always is, and the harbour of Penhallow will begin once more to hold its breath.")
	return Article{
		ID:     "coast",
		Kicker: "Harbour Life",
		Title:  "Along the coast, before the sun",
		Deck:   "In Penhallow, nineteen small boats still slip out into the dark each morning. The town’s fortunes depend on what comes back.",
		Byline: "Words and pictures by the OwnPress desk",
		Lang:   "en",
		Blocks: b.out,
	}
}

func kyotoArticle() Article {
	b := &bld{}
	b.pj("午前六時、京都の空はまだ薄い青に沈んでいた。鴨川のほとりに立つと、川面を渡る風がひんやりと頬に触れ、遠くの東山の稜線が墨絵のようにゆっくりと浮かび上がってくる。観光客の姿はまだない。聞こえるのは水の音と、橋の下で羽を休める鷺の小さな羽ばたきだけだった。")
	b.pj("私は宿を出て、四条通を東へ歩き始めた。旅行ガイドには「早朝の散歩がおすすめ」と書いてあったが、実際に歩いてみると、その意味がよくわかる。昼間はバスと人であふれる通りも、この時間は静かで、シャッターの降りた商店の軒先に、昨夜の雨の名残が丸く光っていた。")
	b.h2("祇園の朝")
	b.pj("花見小路に入ると、石畳の道に打ち水の跡が続いていた。どこかの料亭の若い見習いが、桶を抱えて黙々と道を清めている。目が合うと、彼は小さく会釈をして、すぐにまた手を動かした。その仕草には、千年の都の朝を守ってきた人々の、誇りとも慎ましさともつかないものがあった。")
	b.quote("朝の京都は、まだ誰のものでもない。歩く者が、そのときだけの主人になる。", "散歩の途中で出会った老僧の言葉")
	b.pj("八坂神社の赤い門をくぐると、境内には線香の香りが漂っていた。本殿の前では、白髪の女性が静かに手を合わせている。賽銭箱に落ちた硬貨の音が、広い杉木立にやわらかく吸い込まれていく。私もそっと頭を下げ、旅の無事と、この朝の静けさに感謝した。")
	b.fig("round", "lantern", "八坂神社の石灯籠。朝の光が苔の上に落ちる。")
	b.pj("円山公園を抜けて、坂道をゆるやかに登る。二年坂、三年坂と呼ばれる古い石段には、まだ人影がなく、土産物屋の暖簾が風にかすかに揺れていた。「こんなに静かな清水寺は初めてだ」と、すれ違った地元の男性が笑った。彼は毎朝6時30分に、犬を連れてここまで歩くのだという。")
	b.h2("清水の舞台から")
	b.pj("清水寺の本堂に着いたのは7時過ぎだった。舞台に立つと、眼下に広がる京都の町並みが、朝霧の向こうに銀色に霞んでいる。遠くにJR京都駅のタワーが見え、その手前に、東寺の五重塔が静かに空へ伸びていた。新しいものと古いものが、同じ朝の光のなかで並んでいる。")
	b.pj("音羽の滝では、三本の水が細く落ちていた。柄杓で水を受け、口に含むと、驚くほど冷たくて、甘い。この水が千二百年もの間、絶えることなく流れ続けているのだと思うと、手のなかの小さな柄杓が、急に重みを持ったように感じられた。")
	b.quote("京都では、新しいものほど、古い顔をしている。", "地元の職人、Tanakaさんの言葉")
	b.pj("帰りは、細い路地を選んで歩いた。町家の格子の向こうから、味噌汁の湯気と、ラジオの音がもれてくる。路地の突き当たりに小さなカフェがあり、Wi-Fi の看板の隣に、手書きで「朝ごはん 8時から」と貼り紙が出ていた。私は迷わず扉を押した。")
	b.pj("窓際の席に座り、熱いほうじ茶と焼きたての卵サンドを注文する。窓の外では、自転車に乗った学生たちが次々に通りすぎていった。ガラスに映る朝の光はもう黄金色で、さきほどの静けさが、まるで夢のなかの出来事のように遠くなっていく。")
	b.pj("京都の朝は短い。けれども、その短い時間のなかに、この町のすべてが凝縮されているように思う。旅を終えても、きっと私は、あの打ち水の道と、冷たい滝の水の味を、何度でも思い出すだろう。明日もまた、夜明けとともに歩き出すつもりだ。")
	return Article{
		ID:       "kyoto",
		Kicker:   "旅",
		Title:    "京都、朝の散歩",
		Deck:     "観光客が目を覚ます前の一時間。鴨川から清水寺まで、静かな古都を歩く。",
		Byline:   "文・オウンプレス編集部",
		Lang:     "ja",
		Vertical: true,
		Blocks:   b.out,
	}
}

func bdi(s string) string { return "<bdi dir=\"ltr\">" + html.EscapeString(s) + "</bdi>" }

func bidiArticle() Article {
	b := &bld{}
	b.praw("", "في ساعة متأخرة من الليل، حين تهدأ شوارع الإسكندرية ويخفت ضجيج الكورنيش، تبقى أنوار مكتبة "+bdi("Bibliotheca Alexandrina")+" مضاءة كأنها سفينة راسية على حافة البحر. كان ذلك في عام "+bdi("2025")+"، وكنت أحمل حقيبتي الصغيرة وأبحث عن مكان أقرأ فيه حتى الفجر.", 0)
	b.h2raw("مدخل المكتبة")
	b.praw("", "عند البوابة استقبلني حارس مبتسم، سألني عن وجهتي، ثم أشار إلى قاعة القراءة الكبرى. يحتوي المبنى على أكثر من "+bdi("8")+" طوابق من الرفوف، وتتسع القاعة لنحو "+bdi("2,000")+" قارئ. يقول الدليل المعلق على الجدار إن التصميم أنجزه مكتب "+bdi("Snøhetta")+" النرويجي، وإن سقف القاعة مائل نحو البحر مثل قرص الشمس.", 0)
	b.praw("", "جلست قرب نافذة تطل على الميناء، وفتحت على الطاولة كتابًا قديمًا للمتنبي. كانت الحروف تتلألأ تحت المصباح، والعبارات تنساب من اليمين إلى اليسار كما تنساب الأمواج نحو الشاطئ. وفي الهامش وجدت ملاحظة قديمة بقلم رصاص: «القراءة سفر لا يحتاج إلى جواز».", 0)
	b.quoteAttr(` lang="ar" dir="rtl"`, "القراءة سفر لا يحتاج إلى جواز، والكتاب وطن صغير نحمله حيثما ذهبنا.", "ملاحظة بقلم رصاص في هامش الكتاب")
	b.h2raw("لغات كثيرة تحت سقف واحد")
	b.praw("", "في الطابق الثاني التقيت بالباحثة ليلى، وهي تعمل على مخطوطات بثلاث لغات. أرتني صفحة من مجموعة عبرية قديمة وقرأت لي سطرها الأول بصوت خافت. قالت إن الحروف العبرية والعربية أختان تجمعهما جذور واحدة، وإن اتجاه الكتابة من اليمين إلى اليسار ليس سوى بداية القصة.", 0)
	hid := b.id("p")
	b.add(hid, "p", fmt.Sprintf(`<p id="%s" lang="he" dir="rtl">שלום עולם, זוהי שורה בעברית בתוך מאמר בערבית. הספר הוא הבית הראשון שלנו.</p>`, hid), 2)
	b.praw("", "ثم انتقلت إلى حاسوبها المحمول، وفتحت ملفًا اسمه "+bdi("manuscript_v2.pdf")+" يضم صورًا رقمية عالية الدقة. «لقد مسحنا ما يقارب "+bdi("1,200")+" صفحة حتى الآن»، قالت وهي تبتسم، «وسنكمل بقيتها قبل نهاية "+bdi("December")+"».", 0)
	b.h2raw("الفجر على الميناء")
	b.praw("", "حين خرجت من المكتبة كان الفجر قد بدأ يلوّن البحر بلون الورد. ركبت سيارة أجرة إلى محطة القطار، وكان الرقم "+bdi("A-17")+" مكتوبًا على الرصيف بطلاء أبيض باهت. جلست أنتظر وأنا أفكر أن المدن كالكتب، لا نفهمها حقًا إلا حين نقرأها بلغاتها كلها.", 0)
	return Article{
		ID:     "bidi",
		Kicker: "ثقافة",
		Title:  "ليلة في مكتبة الإسكندرية",
		Deck:   "بين العربية والعبرية والإنجليزية، تحت سقف واحد يطل على البحر المتوسط.",
		Byline: "بقلم فريق أوون برس",
		Lang:   "ar",
		RTL:    true,
		Blocks: b.out,
	}
}

// artCSS returns painterly gradient placeholders for figure images.
var (
	artOnce  sync.Once
	artCache string
)

func artCSS() string {
	artOnce.Do(func() { artCache = buildArtCSS() })
	return artCache
}

func buildArtCSS() string {
	return `
.art{display:block;width:100%;height:100%;min-height:60px;box-sizing:border-box;border-radius:inherit}
.art-bay{background:radial-gradient(circle at 70% 24%,#fff3c4 0,#ffd27a 7%,rgba(255,196,110,0) 22%),linear-gradient(180deg,#f6c58f 0,#e89a7c 28%,#7a8fb5 52%,#2f5d7e 54%,#1d4663 78%,#10293d 100%)}
.art-harbour{background:radial-gradient(ellipse at 28% 82%,#2a2f3a 0,#2a2f3a 10%,rgba(42,47,58,0) 11%),radial-gradient(circle at 80% 18%,#fff6dc 0,#f9deb0 8%,rgba(249,222,176,0) 24%),linear-gradient(180deg,#bcd3dd 0,#e9e0cc 40%,#8aa9b6 41%,#4f7b8e 70%,#2c4d5e 100%)}
.art-boats{background:radial-gradient(ellipse at 22% 66%,#1c2733 0,#1c2733 5%,rgba(28,39,51,0) 6%),radial-gradient(ellipse at 52% 72%,#24313f 0,#24313f 4%,rgba(36,49,63,0) 5%),radial-gradient(ellipse at 78% 68%,#1c2733 0,#1c2733 6%,rgba(28,39,51,0) 7%),radial-gradient(circle at 50% 30%,#ffeab8 0,#ffc47e 12%,rgba(255,170,100,0) 38%),linear-gradient(180deg,#f4b182 0,#e58a79 30%,#9a86a8 48%,#3b6684 50%,#1e4260 100%)}
.art-market{background:linear-gradient(90deg,rgba(255,255,255,.18) 0,rgba(255,255,255,0) 30%),radial-gradient(circle at 20% 60%,#e0553d 0,#e0553d 9%,rgba(224,85,61,0) 10%),radial-gradient(circle at 45% 70%,#f2b441 0,#f2b441 8%,rgba(242,180,65,0) 9%),radial-gradient(circle at 70% 58%,#3f8f8b 0,#3f8f8b 10%,rgba(63,143,139,0) 11%),radial-gradient(circle at 85% 76%,#e0553d 0,#e0553d 7%,rgba(224,85,61,0) 8%),linear-gradient(180deg,#d9c7a3 0,#b99b6b 60%,#7d6542 100%)}
.art-lantern{background:radial-gradient(circle at 50% 46%,#ffe9a6 0,#ffb54a 14%,#e2572b 28%,rgba(226,87,43,0) 46%),radial-gradient(circle at 50% 100%,#3b4a2f 0,rgba(59,74,47,0) 50%),linear-gradient(180deg,#1b1a2b 0,#2e2740 55%,#14131f 100%)}
.art-temple{background:radial-gradient(ellipse at 50% 22%,#d9433a 0,#d9433a 12%,rgba(217,67,58,0) 13%),radial-gradient(ellipse at 50% 34%,#2b2220 0,#2b2220 18%,rgba(43,34,32,0) 19%),radial-gradient(circle at 78% 14%,#fff8e6 0,#ffe9b8 9%,rgba(255,233,184,0) 20%),linear-gradient(180deg,#f0d9b5 0,#d9b98e 45%,#6f8a64 46%,#3f5c3f 80%,#233a2a 100%)}
`
}
