<?php

namespace WrittenReceivers;

/** @param \SplQueue<int> $q */
function queue(\SplQueue $q): void
{
    if ($q->isEmpty()) {
        return;
    }
    $q->count();
    $q->isEmpty();
    $q->dequeue();
    $q->isEmpty();
}

/** @param \SplDoublyLinkedList<int> $list */
function linked(\SplDoublyLinkedList $list): void
{
    if ($list->isEmpty()) {
        return;
    }
    $list->current();
    $list->isEmpty();
    $list->pop();
    $list->isEmpty();
}

function file(\SplFileObject $file): void
{
    if ($file->eof()) {
        return;
    }
    $file->fgets();
    $file->eof();
}

function reader(\XMLReader $reader): void
{
    if ($reader->depth === 1) {
        $reader->read();
        $reader->depth;
    }
}

/** @param \SplFixedArray<int> $fixed */
function fixed(\SplFixedArray $fixed): void
{
    if ($fixed->getSize() === 2) {
        $fixed->setSize(3);
        $fixed->getSize();
    }
}

function date(\DateTime $date): void
{
    if ($date->format('Y') === '2020') {
        $date->getTimestamp();
        $date->format('Y');
        $date->modify('+1 year');
        $date->format('Y');
    }
}

/** @param \ArrayObject<int, int> $object */
function exchanged(\ArrayObject $object): void
{
    if ($object->count() === 0) {
        $object->exchangeArray([1]);
        $object->count();
    }
}

final class Undocumented
{
    /** @var list<int> */
    public array $items = [];

    public int $count = 0;

    public function isEmpty(): bool
    {
        return $this->items === [];
    }

    public function shift(): ?int
    {
        return array_shift($this->items);
    }
}

function undocumented(Undocumented $object): void
{
    if ($object->isEmpty()) {
        return;
    }
    $object->shift();
    $object->isEmpty();
}

function undocumentedProperties(Undocumented $object, Undocumented $other): void
{
    if ($object->items === [] || $object->count !== 1 || $other->items === []) {
        return;
    }
    $object->isEmpty();
    $object->items;
    $object->shift();
    $object->items;
    $object->count;
    $other->items;
}
