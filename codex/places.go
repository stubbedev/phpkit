package codex

import (
	"math"

	"github.com/stubbedev/phpkit/internal/namehash"
	"github.com/stubbedev/phpkit/symbols"
	"github.com/stubbedev/phpkit/token"
)

// memberPlaces is an open-addressed table of the members of a class by name,
// each as its place plus one. Classes with few members have none.
type memberPlaces []uint16

// ancestorPlaces is such a table of the ancestors of a class.
type ancestorPlaces []uint16

const (
	scannedMembers   = 8
	scannedAncestors = 16
	placesPerName    = 2
)

// placeAncestor adds the last of the ancestors to the table, which is made anew where that one
// is too many for it.
func placeAncestor(places ancestorPlaces, ancestors []ancestor) ancestorPlaces {
	if len(ancestors) <= scannedAncestors {
		return nil
	}
	from := len(ancestors) - 1
	if len(places) < placesPerName*len(ancestors) {
		places, from = make(ancestorPlaces, max(2*len(places), 2*placesPerName*scannedAncestors)), 0
	}
	for i := from; i < len(ancestors); i++ {
		at := startOf(places, namehash.Of(0, ancestors[i].cls.decl.Name()))
		for places[at] != 0 {
			at = after(places, at)
		}
		places[at] = uint16(i + 1)
	}
	return places
}

func (p ancestorPlaces) find(ancestors []ancestor, name string) int {
	for at := startOf(p, namehash.Of(0, name)); p[at] != 0; at = after(p, at) {
		if i := int(p[at] - 1); ancestors[i].named(name) {
			return i
		}
	}
	return ownClass
}

func startOf(places []uint16, hash uint32) uint32 { return hash & uint32(len(places)-1) }

func after(places []uint16, at uint32) uint32 { return (at + 1) & uint32(len(places)-1) }

func (cl *class) placeMembers(members []resolved) memberPlaces {
	if len(members) <= scannedMembers || len(members) >= math.MaxUint16 {
		return nil
	}
	size := scannedMembers
	for size < placesPerName*len(members) {
		size *= 2
	}
	places := make(memberPlaces, size)
	for i := range members {
		at := startOf(places, hashMember(members[i].kind, cl.nameOf(&members[i])))
		for places[at] != 0 {
			at = after(places, at)
		}
		places[at] = uint16(i + 1)
	}
	return places
}

func hashMember(kind symbols.MemberKind, name string) uint32 { return namehash.Of(uint32(kind), name) }

func (p memberPlaces) find(in *class, hash uint32, kind symbols.MemberKind, name string) (*resolved, bool) {
	for at := startOf(p, hash); p[at] != 0; at = after(p, at) {
		if r := &in.members.held[p[at]-1]; in.names(r, kind, name) {
			return r, true
		}
	}
	return nil, false
}

func (cl *class) names(r *resolved, kind symbols.MemberKind, name string) bool {
	if r.kind != kind {
		return false
	}
	held := cl.nameOf(r)
	return len(held) == len(name) && (held == name || kind == symbols.Method && token.EqualFoldASCII(held, name))
}
