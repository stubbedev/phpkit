<?php

namespace PastIterators;

/** @implements \Iterator<int, \stdClass> */
final class Children implements \Iterator
{
    /** @param \Iterator<int, \stdClass> $children */
    public function __construct(private \Iterator $children)
    {
    }

    public function current(): \stdClass
    {
        return $this->children->current();
    }

    public function key(): int
    {
        return $this->children->key();
    }

    public function next(): void
    {
        $this->children->next();
    }

    public function rewind(): void
    {
        $this->children->rewind();
    }

    public function valid(): bool
    {
        return $this->children->valid();
    }

    /** @param \Generator<int, \stdClass> $produced */
    public function produced(\Generator $produced): \stdClass
    {
        return $produced->current();
    }

    public function count(): int
    {
        $count = 0;
        foreach ($this->children as $key => $child) {
            $count += $key + \count((array) $child);
        }

        return $count;
    }
}

/** @extends \FilterIterator<int, \SplFileInfo, \Iterator<int, \SplFileInfo>> */
final class Files extends \FilterIterator
{
    public function accept(): bool
    {
        return $this->current()->isFile();
    }
}
