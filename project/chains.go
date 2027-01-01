package project

import "slices"

type fileID uint32

type entryRef uint32

const (
	endOfList entryRef = 0
	// fewestSlots is a power of two, as is every number of slots.
	fewestSlots = 16
	// spareShare is which part of the entries there is more room for where they are copied.
	spareShare = 16
)

// entry is a symbol of a file by the hash of its name, or the file itself by that of its path.
type entry struct {
	hash   uint32
	file   fileID
	symbol uint32
	next   entryRef
}

// chains find entries by their hashes. Heads has the first entry of each slot, which leads to the others. Both are plain, so
// that they can be stored as they are and read where they are stored.
type chains struct {
	heads   []entryRef
	entries []entry
	free    entryRef
	// lent tells that heads and entries belong to somebody else, and are copied before they change.
	lent bool
}

func (c *chains) entry(r entryRef) *entry { return &c.entries[r-1] }

func (c *chains) head(hash uint32) *entryRef { return &c.heads[hash&uint32(len(c.heads)-1)] }

// first gives the first entry that has a hash.
func (c *chains) first(hash uint32) entryRef {
	if len(c.heads) == 0 {
		return endOfList
	}
	return c.from(*c.head(hash), hash)
}

// after gives the next entry with the hash that this one has.
func (c *chains) after(r entryRef) entryRef {
	e := c.entry(r)
	return c.from(e.next, e.hash)
}

func (c *chains) from(r entryRef, hash uint32) entryRef {
	for r != endOfList && c.entry(r).hash != hash {
		r = c.entry(r).next
	}
	return r
}

func (c *chains) reserve(entries int) {
	if len(c.entries) > 0 {
		return
	}
	slots := fewestSlots
	for slots < entries {
		slots *= 2
	}
	c.heads, c.entries = make([]entryRef, slots), slices.Grow(c.entries, entries)
}

// own copies what is lent, as something is about to change.
func (c *chains) own() {
	if !c.lent {
		return
	}
	entries := make([]entry, len(c.entries), len(c.entries)+len(c.entries)/spareShare+1)
	copy(entries, c.entries)
	c.heads, c.entries, c.lent = slices.Clone(c.heads), entries, false
}

func (c *chains) hasFree() bool { return c.free != endOfList }

// insert puts an entry behind another one with its hash, or in front of all.
func (c *chains) insert(e entry, before entryRef) {
	c.makeRoom()
	if before == endOfList {
		head := c.head(e.hash)
		e.next = *head
		*head = c.alloc(e)
		return
	}
	e.next = c.entry(before).next
	r := c.alloc(e)
	c.entry(before).next = r
}

func (c *chains) alloc(e entry) entryRef {
	if !c.hasFree() {
		c.entries = append(c.entries, e)
		return entryRef(len(c.entries))
	}
	r := c.free
	c.free = c.entry(r).next
	*c.entry(r) = e
	return r
}

// makeRoom has a slot for each entry when one more comes. Each slot becomes two, which have its entries in their order.
func (c *chains) makeRoom() {
	c.own()
	if c.hasFree() || len(c.entries) < len(c.heads) {
		return
	}
	slots := len(c.heads)
	if slots == 0 {
		c.heads = make([]entryRef, fewestSlots)
		return
	}
	c.heads = append(c.heads, make([]entryRef, slots)...)
	for slot := range slots {
		r := c.heads[slot]
		ends := [...]*entryRef{&c.heads[slot], &c.heads[slot+slots]}
		for r != endOfList {
			e := c.entry(r)
			end := &ends[e.hash/uint32(slots)%uint32(len(ends))]
			**end, *end = r, &e.next
			r = e.next
		}
		for _, end := range ends {
			*end = endOfList
		}
	}
}

// remove takes out the entries of a file in the slot of a hash.
func (c *chains) remove(file fileID, hash uint32) {
	c.own()
	for at := c.head(hash); *at != endOfList; {
		r := *at
		e := c.entry(r)
		if e.file != file {
			at = &e.next
			continue
		}
		*at = e.next
		e.next, c.free = c.free, r
	}
}
