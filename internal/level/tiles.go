// Package level describes levels: tiles, entities, secrets and the JSON and
// ASCII formats they are stored in.
package level

// Tile is a tile id as stored in the JSON files.
type Tile = uint8

const (
	Empty Tile = iota
	Ground
	Hard
	Brick
	QCoin      // ? with a coin
	QPower     // ? with a mushroom or a flower
	BrickPower // brick hiding a mushroom or a flower
	BrickStar
	BrickCoins // brick with several coins
	Brick1Up
	Hidden1Up
	HiddenCoin
	BrickVine
	Used
	PipeTL
	PipeTR
	PipeBL
	PipeBR
	HPipeTL // mouth of a sideways pipe, opening to the left
	HPipeBL
	HPipeTR // its body
	HPipeBR
	Coin
	LavaTop
	Lava
	WaterTop
	Water
	Bridge
	CastleBridge // falls when the axe is touched
	Chain
	TreeL
	TreeM
	TreeR
	Trunk
	CannonTop
	CannonBase
	Coral
	Ice
	DoorTop
	DoorLock
	Spike
	Cloud
	QFeather
	QShield
	QMagnet
	tileCount
)

// Def is what the rest of the game needs to know about a tile.
type Def struct {
	Char   byte
	Sprite string // name inside a tileset, empty for invisible tiles
	Solid  bool
}

// Defs is indexed by Tile.
var Defs = [tileCount]Def{
	Empty:        {'.', "", false},
	Ground:       {'#', "ground", true},
	Hard:         {'X', "hard", true},
	Brick:        {'B', "brick", true},
	QCoin:        {'?', "q", true},
	QPower:       {'M', "q", true},
	BrickPower:   {'b', "brick", true},
	BrickStar:    {'*', "brick", true},
	BrickCoins:   {'C', "brick", true},
	Brick1Up:     {'1', "brick", true},
	Hidden1Up:    {'h', "", false},
	HiddenCoin:   {'H', "", false},
	BrickVine:    {'V', "brick", true},
	Used:         {'U', "used", true},
	PipeTL:       {'[', "pipe_tl", true},
	PipeTR:       {']', "pipe_tr", true},
	PipeBL:       {'{', "pipe_bl", true},
	PipeBR:       {'}', "pipe_br", true},
	HPipeTL:      {'<', "hpipe_tl", true},
	HPipeBL:      {'(', "hpipe_bl", true},
	HPipeTR:      {'-', "hpipe_tr", true},
	HPipeBR:      {'_', "hpipe_br", true},
	Coin:         {'o', "coin", false},
	LavaTop:      {'~', "lavatop", false},
	Lava:         {'L', "lava", false},
	WaterTop:     {'w', "watertop", false},
	Water:        {'W', "water", false},
	Bridge:       {'=', "bridge", true},
	CastleBridge: {':', "castlebridge", true},
	Chain:        {'&', "chain", false},
	TreeL:        {'/', "treetop_l", true},
	TreeM:        {'T', "treetop_m", true},
	TreeR:        {'\\', "treetop_r", true},
	Trunk:        {'|', "trunk", false},
	CannonTop:    {'G', "cannon_top", true},
	CannonBase:   {'g', "cannon_base", true},
	Coral:        {'c', "coral", true},
	Ice:          {'I', "ice", true},
	DoorTop:      {'D', "doortop", true},
	DoorLock:     {'d', "doorlock", true},
	Spike:        {'^', "spike", false},
	Cloud:        {'S', "cloud", true},
	QFeather:     {'Q', "q", true},
	QShield:      {'s', "q", true},
	QMagnet:      {'m', "q", true},
}

var byChar = func() (m [256]int) {
	for i := range m {
		m[i] = -1
	}
	for i, d := range Defs {
		m[d.Char] = i
	}
	return
}()

// Valid reports whether t is a known tile id.
func Valid(t Tile) bool { return t < tileCount }

// IsSolid reports whether a tile blocks movement from every side.
func IsSolid(t Tile) bool { return Defs[t].Solid }

// IsHidden reports blocks that exist only for a head hitting them from below.
func IsHidden(t Tile) bool { return t == Hidden1Up || t == HiddenCoin }

// IsBrick reports breakable looking bricks, whatever they contain.
func IsBrick(t Tile) bool {
	switch t {
	case Brick, BrickPower, BrickStar, BrickCoins, Brick1Up, BrickVine:
		return true
	}
	return false
}

// IsQuestion reports blinking question blocks.
func IsQuestion(t Tile) bool {
	switch t {
	case QCoin, QPower, QFeather, QShield, QMagnet:
		return true
	}
	return false
}
