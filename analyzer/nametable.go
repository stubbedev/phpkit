package analyzer

import (
	"hash/maphash"

	"github.com/stubbedev/phpkit/token"
)

const (
	missing          = -1
	firstNameSlots   = 64
	nameSlotsPerName = 2
)

type nameSlot struct {
	hash  uint32
	at    int32
	epoch uint32
}

// nameTable numbers the names the scopes of one body hold, so that every scope
// keeps what it holds of a name at one place.
type nameTable struct {
	names []string
	slots []nameSlot
	seed  maphash.Seed
	epoch uint32
	key   []byte
}

func newNameTable() *nameTable {
	return &nameTable{slots: make([]nameSlot, firstNameSlots), seed: maphash.MakeSeed(), epoch: 1}
}

func (t *nameTable) reset() {
	t.names = t.names[:0]
	t.epoch++
	if t.epoch == 0 {
		clear(t.slots)
		t.epoch = 1
	}
}

func (t *nameTable) slot(name string) (at, hash uint32) {
	hash = uint32(maphash.String(t.seed, name))
	mask := uint32(len(t.slots) - 1)
	for at = hash & mask; ; at = (at + 1) & mask {
		if s := &t.slots[at]; s.epoch != t.epoch || s.hash == hash && t.names[s.at] == name {
			return at, hash
		}
	}
}

// labelledKey gives the name of a path under a label, which holds until the next one is built.
func (t *nameTable) labelledKey(label, path string) []byte {
	t.key = append(append(append(t.key[:0], label...), token.TextVariablePrefix...), path...)
	return t.key
}

func (t *nameTable) find(name string) int {
	at, _ := t.slot(name)
	if s := t.slots[at]; s.epoch == t.epoch {
		return int(s.at)
	}
	return missing
}

func (t *nameTable) number(name string) int {
	at, hash := t.slot(name)
	if s := t.slots[at]; s.epoch == t.epoch {
		return int(s.at)
	}
	n := len(t.names)
	t.names = append(t.names, name)
	t.slots[at] = nameSlot{hash: hash, at: int32(n), epoch: t.epoch}
	if len(t.names)*nameSlotsPerName > len(t.slots) {
		t.grow()
	}
	return n
}

func (t *nameTable) grow() {
	old := t.slots
	t.slots = make([]nameSlot, nameSlotsPerName*len(old))
	mask := uint32(len(t.slots) - 1)
	for _, s := range old {
		if s.epoch != t.epoch {
			continue
		}
		at := s.hash & mask
		for t.slots[at].epoch == t.epoch {
			at = (at + 1) & mask
		}
		t.slots[at] = s
	}
}
