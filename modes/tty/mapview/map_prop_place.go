package mapview

// map_prop_place.go — a reader's place in the Propagation mode's words
// (0.19.0 D-211, BUILD red team AX-5). A refresh, an hour step or an answer landing
// adds, drops and rewraps sentences above the scroll; a reader kept at the
// same line number would find another sentence there. The window remembers
// the sentence at its top, by its kind, and keeps it at the top wherever it
// moved, until the reader scrolls: a target that is being worked out again
// after a refresh is found again once it is answered.

import (
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/branden-thompson/watchpost/platform/render"
)

// wordsPlace is where a reader is in the words: the kinds of the sentence at
// the window's top, and how many of its rows are scrolled past.
type wordsPlace struct {
	keys   []string
	within int
}

// wordsShown reports whether the window shows the Propagation mode's words
// in place of the picture: the only time a place is kept.
func (mm MapModel) wordsShown(e MapEnv) bool {
	return e.Window == MapModalMap && mm.mapMode(e) == modePropagation && !mm.mapPicture(e) && !mm.mapPane.menuOn
}

// wordSentencesAll are the window's sentences in the Propagation mode, with
// their kinds: the mode's, then the place's heading and the layers' (0.19.0 D-210).
func (mm MapModel) wordSentencesAll(e MapEnv) []wordSentence {
	all := mm.describeLinesAll(e)
	loc := mm.mapPlace(e)
	if loc == nil {
		return nil
	}
	out := mm.propSentences(loc.Lat, loc.Lon, e)
	for i, l := range all[min(len(out), len(all)):] {
		out = append(out, said("after:"+strconv.Itoa(i), l)) // the heading, then each layer's sentence
	}
	return out
}

// sentenceStarts are the rows of the window's lines each sentence begins at,
// in order - a row that begins a sentence is the start of its text, however
// the window wrapped it - and -1 for one not found.
func (mm MapModel) sentenceStarts(lines []string, sentences []wordSentence) []int {
	starts := make([]int, len(sentences))
	from := 0
	for i, s := range sentences {
		starts[i] = -1
		for r := from; r < len(lines); r++ { // bounded by the window's lines (P10-02)
			if row := strings.TrimSpace(render.Plain(lines[r])); row != "" && strings.HasPrefix(s.text, row) {
				starts[i], from = r, r+1
				break
			}
		}
	}
	return starts
}

// sentenceRows is how many rows a sentence found at a start takes: to the
// next sentence found, or the end.
func sentenceRows(starts []int, i, lines int) int {
	for _, next := range starts[i+1:] {
		if next >= 0 {
			return next - starts[i]
		}
	}
	return lines - starts[i]
}

// readersScroll reports whether a message is the reader's own scroll.
func (mm MapModel) readersScroll(msg tea.Msg, e MapEnv) bool {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || e.Window != MapModalMap {
		return false
	}
	act, bound := mm.mapKeys.Lookup(key.String())
	return bound && (act == actMapScrollUp || act == actMapScrollDown)
}

// WordsPlace is the reader's place before a message is handled: the one
// kept since the reader last scrolled - held while the words grow short
// enough to need no scroll, and found again when they grow back - else the
// sentence at the top now; false when none is kept: the words not shown, at
// their top, or the message the reader's own scroll.
func (mm MapModel) WordsPlace(msg tea.Msg, e MapEnv) (wordsPlace, bool) {
	if !mm.wordsShown(e) || mm.readersScroll(msg, e) {
		return wordsPlace{}, false
	}
	if kept := mm.mapPane.wordsAt; len(kept.keys) > 0 {
		return kept, true
	}
	if e.Scroll == 0 {
		return wordsPlace{}, false
	}
	return mm.wordsTop(e)
}

// wordsTop is the sentence at the window's top and the rows of it scrolled
// past.
func (mm MapModel) wordsTop(e MapEnv) (wordsPlace, bool) {
	sentences := mm.wordSentencesAll(e)
	starts := mm.sentenceStarts(mm.WindowLines(e), sentences)
	top := -1
	for i, at := range starts {
		if at >= 0 && at <= e.Scroll {
			top = i
		}
	}
	if top < 0 {
		return wordsPlace{}, false
	}
	return wordsPlace{keys: sentences[top].keys, within: e.Scroll - starts[top]}, true
}

// FollowReader keeps the reader's place after a message (0.19.0 D-211): after
// their own scroll, the place they scrolled to; after anything else, the
// place they were at, put back at the top.
func (mm MapModel) FollowReader(msg tea.Msg, place wordsPlace, keep bool, e MapEnv) (MapModel, MapWant) {
	var w MapWant
	switch {
	case !mm.wordsShown(e):
		mm.mapPane.wordsAt = wordsPlace{} // the words not shown: nothing to keep
	case mm.readersScroll(msg, e) && e.Scroll == 0:
		mm.mapPane.wordsAt = wordsPlace{} // scrolled to the top: the reader is at the start
	case mm.readersScroll(msg, e):
		top, ok := mm.wordsTop(e)
		if !ok {
			top = wordsPlace{} // no sentence at the top to keep
		}
		mm.mapPane.wordsAt = top
	case keep:
		if anchor := mm.wordsAnchorNow(e); anchor != mm.mapPane.wordsAnchored {
			w = mm.keepWordsPlace(place, e) // the words may have moved: find the place again
			mm.mapPane.wordsAnchored = anchor
		}
		mm.mapPane.wordsAt = place
	}
	return mm, w
}

// wordsAnchor is what the words' layout is made from: the map's generation,
// which every answer, refresh and hour step raises, the window's size, and
// the minute, which the words' ages count in. While it stands the place kept
// is where it was, so a message that changes none - the visualiser's tick -
// lays out no words (0.19.0 D-211).
type wordsAnchor struct {
	gen    uint64
	w, h   int
	minute time.Time
}

// wordsAnchorNow is the words' anchor as the dashboard stands.
func (mm MapModel) wordsAnchorNow(e MapEnv) wordsAnchor {
	return wordsAnchor{gen: mm.mapPane.gen, w: e.Width, h: e.Height, minute: e.Now().Truncate(time.Minute)}
}

// keepWordsPlace puts the sentence the reader was at back at the window's
// top: by its own kind first - a target by its first name - then by any
// kind it shared, else the scroll is left as it is.
func (mm MapModel) keepWordsPlace(p wordsPlace, e MapEnv) MapWant {
	if !mm.wordsShown(e) || len(p.keys) == 0 {
		return MapWant{}
	}
	sentences := mm.wordSentencesAll(e)
	lines := mm.WindowLines(e)
	starts := mm.sentenceStarts(lines, sentences)
	primary := p.keys[0]
	if len(p.keys) > 1 {
		primary = p.keys[1] // a target line's first name, before the kind every target line shares
	}
	for _, want := range append([]string{primary}, p.keys...) {
		for i, s := range sentences {
			if starts[i] < 0 || !slices.Contains(s.keys, want) {
				continue
			}
			rows := sentenceRows(starts, i, len(lines))
			return MapWant{Scroll: min(starts[i]+min(p.within, max(rows-1, 0)), max(len(lines)-e.rows(), 0)), ScrollSet: true}
		}
	}
	return MapWant{}
}
