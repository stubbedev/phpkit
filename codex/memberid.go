package codex

import "cmp"

// MemberID tells a member from the others of its file, in each form that the file is kept in.
type MemberID struct {
	at   uint32
	from memberList
	_    [3]byte
}

func (m Member) ID() MemberID { return MemberID{at: m.i, from: m.from} }

// Member gives the member that has the ID in this file.
func (f *File) Member(id MemberID) Member { return Member{f, id.at, id.from} }

// Compare orders the members of a file.
func (id MemberID) Compare(other MemberID) int {
	return cmp.Or(cmp.Compare(id.from, other.from), cmp.Compare(id.at, other.at))
}
