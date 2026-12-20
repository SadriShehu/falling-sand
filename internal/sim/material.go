package sim

// Kind identifies what a cell is made of.
type Kind uint8

// The zero Kind is Empty, so a freshly allocated grid is all air.
const (
	Empty Kind = iota
	Sand
	Water
	Stone
	Wood
	Plant
	Oil
	Lava
	Acid
	Gunpowder
	Fire

	// The remaining kinds only appear as the result of reactions.
	Smoke
	Steam
	Glass

	// NumKinds is the number of kinds, for sizing tables indexed by Kind.
	NumKinds
)

func (k Kind) String() string {
	if k < NumKinds {
		return materials[k].name
	}
	return "unknown"
}

// phase decides how a cell moves.
type phase uint8

const (
	gas    phase = iota // rises and drifts
	liquid              // falls and spreads sideways
	powder              // falls and piles up
	solid               // never moves
)

// material describes the behaviour shared by every cell of one kind. Anything
// that can't be expressed here is a special case in World.react.
type material struct {
	name  string
	phase phase

	// density orders everything that isn't solid: heavier cells sink through
	// lighter ones.
	density int

	// flow is how many cells a liquid can spread sideways in one tick.
	flow int

	// viscosity makes a liquid ooze: once it has landed it moves on only one in
	// viscosity ticks. Zero means it flows freely.
	viscosity int

	// ignites is the one-in-n chance per tick of catching fire from each
	// neighbouring heat source. Zero means it doesn't burn.
	ignites int

	// burns is roughly how many ticks the material stays alight.
	burns int

	// acidProof materials are left alone by acid.
	acidProof bool
}

var materials = [NumKinds]material{
	Empty:     {name: "Empty", phase: gas, density: 0, acidProof: true},
	Sand:      {name: "Sand", phase: powder, density: 160},
	Water:     {name: "Water", phase: liquid, density: 100, flow: 16, acidProof: true},
	Stone:     {name: "Stone", phase: solid},
	Wood:      {name: "Wood", phase: solid, ignites: 25, burns: 220},
	Plant:     {name: "Plant", phase: solid, ignites: 10, burns: 45},
	Oil:       {name: "Oil", phase: liquid, density: 80, flow: 8, ignites: 14, burns: 110},
	Lava:      {name: "Lava", phase: liquid, density: 200, flow: 2, viscosity: 5, acidProof: true},
	Acid:      {name: "Acid", phase: liquid, density: 110, flow: 10, acidProof: true},
	Gunpowder: {name: "Gunpowder", phase: powder, density: 140, ignites: 3, burns: 5},
	Fire:      {name: "Fire", phase: gas, density: 1, acidProof: true},
	Smoke:     {name: "Smoke", phase: gas, density: 2, acidProof: true},
	Steam:     {name: "Steam", phase: gas, density: 3, acidProof: true},
	Glass:     {name: "Glass", phase: solid, acidProof: true},
}

// sinksInto reports whether a cell of kind k can fall into a cell of kind
// other, swapping places with it.
func (k Kind) sinksInto(other Kind) bool {
	if other == Empty {
		return true
	}
	o := &materials[other]
	return (o.phase == gas || o.phase == liquid) && o.density < materials[k].density
}

// risesInto reports whether a gas of kind k can float up into a cell of kind
// other. Gases bubble through liquids but don't push past each other.
func (k Kind) risesInto(other Kind) bool {
	return other == Empty || materials[other].phase == liquid
}
