package console

// broadcaster_card.go — how the console draws a card in its lane: the lane's
// row, the box and its rule, the card's titles, tone and ground (0.16.0 D-52).
// Moved from broadcaster.go whole, to hold that file to its size (0.19.6 D-130).

import (
	"strings"

	"github.com/branden-thompson/watchpost/modes/tty/internal/frame"
	"github.com/branden-thompson/watchpost/platform/category"
	"github.com/branden-thompson/watchpost/platform/lineup"
	"github.com/branden-thompson/watchpost/platform/plaintext"
	"github.com/branden-thompson/watchpost/platform/render"
)

// cardLane renders every card in one lane, at that lane's width
// (0.16.0 D-52).
//
// IT IS BUILT ONCE PER FRAME, NOT ONCE PER CARD, and that is not a
// micro-optimisation: a row constructed per card puts the console frame at 70
// allocations against a budget of 14. The lane's width does not change between
// the cards in it, so neither should the thing that measures it.
//
// IT TAKES THE LANE, NOT A CLASS. A fixed width picked from a class is the
// hard-coded geometry the HUM LEAD ruled out: "this layout can dynamically
// resize in between our breakpoints".
// The class still decides the FRAME; it does not decide the card's arithmetic.
//
// THE ANCHORING RULE, and it is the whole of the mock:
//
//	title    centred, and truncates KIND-FIRST so the SUBJECT survives — the
//	         kind repeats down the whole lane, the subject is what tells one
//	         card from another
//	badge    right-anchored, inboard of the handle
//	handle   right-most and fixed. IT IS THE ADDRESS THE OPERATOR TYPES, so it
//	         is the one thing that never truncates and never moves
//
// A GO-STUDS ROW, per the standing rule, and it earns its place rather than
// merely satisfying it: the fill column is sized with the badge's width ALREADY
// RESERVED, so a centred title cannot run into the badge. A centred title can
// fit BY LENGTH and still collide by POSITION — "…(COASTAL)D•". Here that is
// structural rather than policed.
type cardLane struct {
	// o is the render options the lane draws with. It carries the CHIP
	// renderer, which the handle needs: `[ 6 ]` in the reference is a chip, not
	// text wearing brackets (HUM LEAD, 2026-09-10).
	o render.Opts

	// row is the title row on the table kit (render.CardRow): the inset or
	// the fabricated-event mark, the headline, the badge and handle.
	row  render.CardRow
	lane int
	g    render.Glyphs
}

// newCardLane prepares the renderer for a lane of the given width.
func newCardLane(lane int, g render.Glyphs) cardLane {
	if lane <= 0 {
		return cardLane{lane: 0, g: g}
	}
	// THE CARD'S OWN INSET (0.16.0 D-87): every row of a card's interior begins
	// three cells in, the title row included, so the one line naming the card
	// lines up with the rest of it. The mark's width is the fabricated-event
	// mark's.
	return cardLane{
		lane: lane, g: g, o: render.Opts{ASCII: g.Rule == "-"},
		row: render.NewCardRow(lane, len(bcCardInset), render.Width(frame.TestEventMark), g.Ellipsis),
	}
}

// render is one card as the operator reads it.
func (l cardLane) render(c lineup.Card, handle, badge string) string {
	if !l.row.Ready() {
		return ""
	}
	// THE HEADLINE, NOT THE SUBJECT. The headline is what the card is ABOUT in
	// the words a person reads; the subject is its key.
	headline := kindFirst(cardTitle(c, l.g), l.lane, l.g)
	// A TAKEOVER NAMES ITSELF IN ITS BORDER (0.16.0 D-87), so repeating the
	// headline inside it would say the same thing twice on a box whose whole job
	// is to be read at a glance. What the row still carries is the badge and the
	// handle.
	if c.Slot == lineup.BreakingAlert {
		// Its handle is at the bottom, where the reference draws it:
		// "A  Details / Full Read / Manage". A chip in the title row as well would
		// be the same key offered twice on one box.
		headline = ""
		handle = ""
	}
	mark := ""
	if c.Test {
		// A FABRICATED TAKEOVER SAYS SO, AND SAYS IT FIRST (0.16.0 FR-4.4,
		// D-55).
		//
		// THE SAME MARK THE BAND AND THE SEVERE WINDOW USE — one constant, so
		// the three surfaces cannot come to say different things about one
		// event. It is its own NON-TRUNCATABLE column (render.CardRow), so the
		// headline's truncation can never eat it.
		mark = frame.TestEventMark
	}
	// THE BADGE AND THE HANDLE TRAVEL AS ONE right-anchored unit, which is how
	// the reference draws them: two cells apart, the handle outermost. Every
	// badge in the set is the same width, so the space the row reserves for one
	// is the space it reserves for all — the cards stay aligned down the lane,
	// marked and unmarked alike.
	// THE HANDLE IS A CHIP, NOT TEXT WEARING BRACKETS (HUM LEAD, 2026-09-10:
	// "[ 1 ] is a chip in the card(s)"). `KeyCap` paints " 6 " with the chip
	// background in colour and falls back to "[6]" without it — so the
	// reference's five cells ARE the chip, and hand-written brackets would draw
	// its costume while losing everything it is: the palette, --ascii's word
	// forms, and every future state a control can show.
	//
	// THE TRAILING SPACE IS THE REFERENCE'S: the mock leaves ONE cell between
	// the handle and the card's right border, and the component right-aligns a
	// badge flush.
	// AND A CARD WITH NO HANDLE WEARS NO CHIP. An empty `KeyCap` paints an empty
	// chip — "[]" without colour — which is a control offering no key: worse than
	// the absent one it stands for. The takeover's way in is the row at the BOTTOM
	// of its box, so its title row has no handle to show.
	chip := l.g.Bullet + badge + l.g.Bullet
	if handle != "" {
		chip += "  " + l.o.KeyCap(handle)
	}
	out := render.PadTo(render.TruncateCells(l.row.Render(headline, mark, chip+" "), l.lane), l.lane)
	// A CARD THAT CANNOT BE LABELLED HONESTLY IS NOT DRAWN AT ALL
	// (0.16.0 D-55).
	//
	// THE CLAMP ABOVE RUNS AT EVERY WIDTH, INCLUDING BELOW THE FLOOR, where it
	// can chop the mark into "**TEST E" — the one output that is
	// worse than no mark, because a reader takes a broken label for rendering
	// damage and the warning beside it for real. Dropping the row is the safe
	// direction: a fabricated takeover drawn WITHOUT its mark is the screenshot
	// hazard itself, so the only remaining choice is to draw nothing.
	//
	// It is unreachable in a supported configuration — below 100 columns the
	// console renders its notice and never reaches a card (0.16.0 D-50) —
	// which is exactly why it is a check and not a layout.
	if c.Test && !strings.Contains(out, frame.TestEventMark) {
		return ""
	}
	return out
}

// boxOf is the card, with whatever the region puts INSIDE it below the first
// row (0.16.0 D-68).
//
// THE READ CARDS ARE TALLER THAN THE SCHEDULED ONES, which is the reference and
// the HUM LEAD's UAT ruling (2026-09-10): "the LIVE CARD should be bigger to
// support showing at least most the script being played … UP NEXT should also be
// bigger." A card the operator READS FROM needs the words on it; a card they are
// merely deciding the ORDER of needs its name and its handle.
//
// boxOf is a card as a BOX: the borders name it, and the body is whatever the
// caller puts inside.
//
// THERE IS NO TITLE ROW. The reference puts the headline and the badge in
// the RULE and the handle at the BOTTOM beside the presenter, so a row carrying
// all three would say what the frame and the footer say, and cost
// the manifest a line to do it.
//
// ONE DRAWER FOR BOTH, because everything except the interior is the same card.
// A second box function would be a second place for a corner or a tint to drift,
// which is the 0.16.0 D-56 shape.

// inner is the box's interior width — everything between the two rails.
//
// ONE OWNER, because two things measure it: the box that draws the borders and
// the script window that has to fit inside them. `bandWidth` follows the same
// rule (0.16.0 D-80): a number that agrees with the others only by coincidence
// puts a band cells over its frame.
func (l cardLane) inner() int { return l.lane - 2 }

func (l cardLane) boxOf(c lineup.Card, badge string, body []string) []string {
	return l.shell(cardBoxTitle(c, l.g), l.badgeOf(badge), body, cardTone(c))
}

// badgeOf is how a card's grade reads in the box's own rule: `• STANDARD •`.
func (l cardLane) badgeOf(badge string) string {
	if badge == "" {
		return ""
	}
	return l.g.Bullet + " " + badge + " " + l.g.Bullet
}

// shell is a box of the card's shape, around whatever is put in it, painted on
// one ground.
//
// SHARED BY BOTH CALLERS (0.16.0 D-89), which is the standing modularity rule.
// The LIVE slot's empty state is a box with no card in it — no title row, no
// badge, no handle — and drawing it through a second copy of these six lines
// would be two places for a corner, a rule or a tint to drift. What differs
// between a card and an empty slot is the CONTENTS, and that is the only thing
// that differs.
func (l cardLane) shell(boxTitle, boxBadge string, body []string, ground string) []string {
	if l.lane < 4 {
		return nil
	}
	inner := l.inner()
	// THE MASTHEAD'S BOX (HUM LEAD 2026-09-11): "Remove the rounded
	// corners -> straight corners … All Main track cards should have BOLD lines
	// (like the masthead)." That is `render.HeavyBox`, which the masthead
	// draws — shared rather than copied, so the console and the
	// header cannot come to disagree about what a border looks like.
	bx := render.HeavyBox(l.o.ASCII)
	rows := []string{bx.TL + boxRule(bx.Rule, boxTitle, boxBadge, inner) + bx.TR}
	for _, r := range body { // bounded by the card's own height (P10-02)
		rows = append(rows, bx.Rail+render.PadTo(render.TruncateCells(r, inner), inner)+bx.Rail)
	}
	rows = append(rows, bx.BL+strings.Repeat(bx.Rule, inner)+bx.BR)
	// THE WHOLE BOX IS PAINTED, BORDERS INCLUDED (0.16.0 D-86). A card is one
	// object; a ground that stopped at the border would draw a coloured window
	// inside a colourless frame, which reads as a fill rather than as a card.
	for i, r := range rows { // bounded by the card's own height (P10-02)
		rows[i] = render.TintKeeping(r, ground)
	}
	return rows
}

// bcStandbyNotice is the HUM LEAD's wording, verbatim (0.16.0 D-89): "empty
// state needs to be a grey box with a centered text of: NO REPORTS READ OR
// ACTIVE IN STANDBY MODE". The SENTENCE is what the LIVE row says, without the
// box (0.16.0 D-95).
const bcStandbyNotice = "NO REPORTS READ OR ACTIVE IN STANDBY MODE"

func cardTitle(c lineup.Card, g render.Glyphs) string {
	head := plaintext.Text(c.Headline)
	kind := strings.ToUpper(c.Slot.String())
	switch {
	case kind == "":
		return head
	case head == "":
		return kind
	}
	// THE SEPARATOR COMES FROM THE GLYPH SET, never a literal, so --ascii's
	// parity gate holds.
	return kind + " " + g.Bullet + " " + head
}

// cardRuleTitle is what a box's rule NAMES: the card, with a fabricated event
// saying so before anything else.
//
// THE MARK IS IN THE RULE, WITH THE TITLE, and it is non-truncatable so
// the headline can never eat it. Drawn anywhere the title is not, the mark would
// simply be absent, which is the screenshot hazard 0.16.0 FR-4.4 exists
// to prevent: a test event that looks exactly like a real one.
//
// FIRST, AND BEFORE THE HEADLINE CAN GIVE WAY. `boxRule` drops the whole title
// when the box is too narrow for it, so a rule that fits ANYTHING fits the mark —
// and a box too narrow for even that draws no title at all rather than a title
// with the mark cut off it, which is 0.16.0 D-55's own direction.
func cardRuleTitle(c lineup.Card, g render.Glyphs) string {
	title := cardTitle(c, g)
	if !c.Test {
		return title
	}
	if title == "" {
		return frame.TestEventMark
	}
	return frame.TestEventMark + " " + title
}

// cardBoxTitle is what a card carries in its TOP RULE, or nothing.
//
// ONLY THE TAKEOVER HAS ONE (0.16.0 D-87), and the reference is emphatic
// about it: `┏━━━ ! ALERT ! - TAKEOVER ━━━┓`. A hazard interrupting the
// programme announces itself in the frame around it, not in a row inside it
// — which is what lets the box be read as an interruption at a glance, from
// the shape rather than from the words.
func cardBoxTitle(c lineup.Card, g render.Glyphs) string {
	if c.Slot == lineup.BreakingAlert {
		// A TAKEOVER NAMES WHAT IT IS, NOT WHICH ONE. It interrupts the programme,
		// and what the operator needs off the frame is that something has — the
		// hazards themselves are the list inside it.
		if c.Test {
			return frame.TestEventMark + " " + bcTakeoverTitle
		}
		return bcTakeoverTitle
	}
	// EVERY OTHER CARD NAMES ITSELF IN THE RULE: the reference puts
	// `LOCATION REPORT • Oceanside, CA 92057` in the border.
	return cardRuleTitle(c, g)
}

// bcTakeoverTitle is the takeover box's own name, from the v2 reference.
const bcTakeoverTitle = "! ALERT ! - TAKEOVER"

// boxRule is a card's top border: its title at the left and its grade badge at
// the right, drawn with the masthead's own rule (render.TitledRule, 0.19.5
// D-18), so a card's frame and the masthead's are one shape. The corners
// always land: a rule too narrow for both drops the badge, then the title.
func boxRule(mark, title, badge string, inner int) string {
	// THE TITLE READS AS A MODAL'S DOES (0.16.0 D-118, HUM LEAD 2026-09-13:
	// "Let's make the Title 'LOCATION REPORT * <location>' Bold and White like
	// the Modals").
	//
	// `ModalTitle` IS THAT TREATMENT, and it is the panel's own: `PanelColored`
	// tints every window title with it, so a box that named itself in the ground's
	// base grey would be the one titled thing on the frame not doing so — and with
	// the box wearing the modal's tile (0.16.0 D-114), that would be the only
	// thing telling them apart.
	//
	// THE RULE'S MARKS KEEP THE GROUND'S TONE. What is being picked out is the
	// NAME, not the border it sits in.
	if title != "" {
		title = render.Tint(title, render.Tok(render.ModalTitle))
	}
	// The badge rides the same rule, at the right. The reference
	// draws both boxes that way — `┏━━ LOCATION REPORT • Oceanside, CA 92057 ━━━
	// • STANDARD • ━━┓` — so what the card IS and how it is GRADED are read off
	// the frame, and the manifest has the row instead.
	//
	// IT GIVES WAY FIRST, because the title says WHICH card and the badge only
	// says what kind: a box too narrow for both keeps the one that identifies it.
	return render.TitledRule(mark, title, badge, inner)
}

// cardTone is the ground a card is painted on, and the empty string for a slot
// that holds no card (0.16.0 D-86).
//
// AN EMPTY SLOT IS NOT A CARD. The waiting placeholder and the LIVE slot on a
// station at rest carry no identity, and painting them would give the operator a
// coloured card that is not there.
//
// A HAZARD WEARS ITS CATEGORY, and it is the [w] window's own tint rather than a
// second palette: "Alert cards should be color coded to match the most severe
// alert based on the [w] category bkgs in Observer (they should match)" (HUM
// LEAD, 2026-09-11). `category.Of(...).Tint` IS that background, so the two
// match by construction and cannot drift.
//
// EVERYTHING ELSE WEARS ITS ORIGIN, narrow by ruling: the station's own
// proposals on one ground and the operator's requests on another.
func cardTone(c lineup.Card) string {
	if c.ID == "" {
		return ""
	}
	return render.Tok(render.CardText) + ";" + render.Tok(cardGroundToken(c))
}

// cardGroundToken is the ground a card is painted on — the ONE owner of that
// decision, because the card and the WINDOW it opens must not disagree.
//
// HUM LEAD, UAT 2026-09-13: "if the Card on the layout is the [w] orange - when I
// press <shift+a> that modal should MATCH the tone, not be the blue that is
// currently is." With two owners the card wears its category and the window it
// opens wears the standard modal ground — the same hazard in two colours one
// keypress apart.
func cardGroundToken(c lineup.Card) render.Token {
	if c.Slot == lineup.BreakingAlert {
		if worst, ok := worstCategory(c.From); ok {
			return category.Of(worst).Tint
		}
		// A BURST WITH NO ARRIVAL TO READ A CATEGORY FROM keeps the ordinary
		// card ground rather than guessing at a severity. Guessing paints a
		// hazard the wrong colour, which is worse than painting it no colour.
		return render.CardBG
	}
	if c.Origin == lineup.FromOperator {
		return render.CardOperatorBG
	}
	return render.CardBG
}

// cardWindowGround is the ground the card's WINDOW floats on, or "" for the
// standard modal tone.
//
// ONLY A HAZARD CARRIES ITS GROUND INTO THE WINDOW, and that is the narrow
// reading of the ruling on purpose: a burst is the card whose colour MEANS
// something — it is the severity the operator is deciding about. An ordinary
// report's ground is `CardBG`, which is not a severity and not a signal, and
// carrying it in would restyle every other window to say nothing new.
func cardWindowGround(c lineup.Card) string {
	if c.Slot != lineup.BreakingAlert {
		return ""
	}
	if _, ok := worstCategory(c.From); !ok {
		return ""
	}
	return render.Tok(cardGroundToken(c))
}

// worstCategory is the most severe category among a card's alerts.
//
// BY READ RANK, which is the registry's own severity order — the same ladder
// the Producer plans a burst with. A second notion of "most severe" here would
// paint a card one colour and read it in another order.
func worstCategory(from []lineup.Arrival) (category.Category, bool) {
	worst, found := category.Category(0), false
	for _, a := range from { // bounded by the burst (P10-02)
		spec := category.Of(a.Category)
		if spec.ReadRank == 0 {
			continue // not a category the rail reads
		}
		if !found || spec.ReadRank < category.Of(worst).ReadRank {
			worst, found = a.Category, true
		}
	}
	return worst, found
}

// kindFirst drops the card's KIND before it touches the subject.
//
// "LOCATION REPORT • OCEANSIDE, CA 92057" becomes "… • OCEANSIDE, CA 92057"
// before it becomes "LOCATION REPORT • OCEANSID…". The kind is repeated on every
// card in the lane and carries almost no information there; the subject is the
// only part that says which card this is.
//
// Anything that still does not fit is handed to the row's own truncation, which
// owns the arithmetic.
func kindFirst(headline string, lane int, g render.Glyphs) string {
	sep := " " + g.Bullet + " "
	head, sub, split := strings.Cut(headline, sep)
	if !split || head == "" {
		return headline
	}
	// Only when the lane is genuinely too tight for the whole thing: a wide lane
	// keeps the kind, which is what the reference draws.
	if render.Width(headline) <= lane-bcRowTail {
		return headline
	}
	return g.Ellipsis + sep + sub
}

// bcRowTail is what the badge and handle reserve at the right of a card row: the
// badge, its two delimiters, the gutter and the five-cell handle. It is an
// ESTIMATE, used only to decide when the kind is dropped — the row itself owns
// the real arithmetic, and over-estimating here costs a kind, never a subject.
const bcRowTail = 24
