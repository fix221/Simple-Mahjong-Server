package rules

import (
	"testing"

	"mahjong/internal/game/universal"
)

func tile(s universal.Suit, n int) universal.Tile { return universal.Tile{Suit: s, Num: n} }

func TestGuiyangSevenPairsQingYiSe(t *testing.T) {
	hand := []universal.Tile{
		tile(universal.Wan, 1), tile(universal.Wan, 1),
		tile(universal.Wan, 2), tile(universal.Wan, 2),
		tile(universal.Wan, 3), tile(universal.Wan, 3),
		tile(universal.Wan, 4), tile(universal.Wan, 4),
		tile(universal.Wan, 5), tile(universal.Wan, 5),
		tile(universal.Wan, 6), tile(universal.Wan, 6),
		tile(universal.Wan, 7), tile(universal.Wan, 7),
	}
	fs, ok := Evaluate("guiyang", hand, nil, WinContext{Que: -1})
	if !ok {
		t.Fatal("七对清一色应可胡")
	}
	if fs.Fan != 6 {
		t.Fatalf("贵阳七对清一色应为 6 番，得到 %d (%v)", fs.Fan, fs.Names)
	}
}

func TestGuiyangMinFan(t *testing.T) {
	hand := []universal.Tile{
		tile(universal.Wan, 1), tile(universal.Wan, 2), tile(universal.Wan, 3),
		tile(universal.Wan, 4), tile(universal.Wan, 5), tile(universal.Wan, 6),
		tile(universal.Wan, 7), tile(universal.Wan, 8), tile(universal.Wan, 9),
		tile(universal.Tong, 1), tile(universal.Tong, 2), tile(universal.Tong, 3),
		tile(universal.Tong, 5), tile(universal.Tong, 5),
	}
	if _, ok := Evaluate("guiyang", hand, nil, WinContext{Que: -1}); ok {
		t.Fatal("贵阳平胡 2 番不应达到 3 番起胡")
	}
}

func TestGuangdongThirteenOrphans(t *testing.T) {
	hand := []universal.Tile{
		tile(universal.Wan, 1), tile(universal.Wan, 1), tile(universal.Wan, 9),
		tile(universal.Tong, 1), tile(universal.Tong, 9),
		tile(universal.Tiao, 1), tile(universal.Tiao, 9),
		tile(universal.Feng, 1), tile(universal.Feng, 2), tile(universal.Feng, 3), tile(universal.Feng, 4),
		tile(universal.Jian, 1), tile(universal.Jian, 2), tile(universal.Jian, 3),
	}
	fs, ok := Evaluate("guangdong", hand, nil, WinContext{Que: -1})
	if !ok {
		t.Fatal("国士无双应可胡")
	}
	if fs.Fan != 13 {
		t.Fatalf("十三么应为 13 番，得到 %d", fs.Fan)
	}
}

func TestSichuanSevenPairsAfterQueCleared(t *testing.T) {
	hand := []universal.Tile{
		tile(universal.Wan, 1), tile(universal.Wan, 1),
		tile(universal.Wan, 2), tile(universal.Wan, 2),
		tile(universal.Wan, 3), tile(universal.Wan, 3),
		tile(universal.Wan, 4), tile(universal.Wan, 4),
		tile(universal.Tiao, 1), tile(universal.Tiao, 1),
		tile(universal.Tiao, 2), tile(universal.Tiao, 2),
		tile(universal.Tiao, 3), tile(universal.Tiao, 3),
	}
	fs, ok := Evaluate("sichuan", hand, nil, WinContext{Que: 1})
	if !ok {
		t.Fatal("定缺清干净后七对应可胡")
	}
	if fs.Fan != 7 {
		t.Fatalf("川麻七对应为 7 番，得到 %d", fs.Fan)
	}
	// 定缺花色未清干净时不能胡。
	hand[0] = tile(universal.Tong, 1)
	hand[1] = tile(universal.Tong, 1)
	if _, ok := Evaluate("sichuan", hand, nil, WinContext{Que: 1}); ok {
		t.Fatal("手牌仍有定缺花色时不应可胡")
	}
}
