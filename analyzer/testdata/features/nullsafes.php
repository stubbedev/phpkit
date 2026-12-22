<?php

namespace Features\Nullsafes;

use function PHPStan\dumpType;

class Node
{
    public ?Node $next = null;
    public int $value = 1;
    /** @var array<string, int> */
    public array $map = [];

    public function next(): ?Node
    {
        return $this->next;
    }

    public function sure(): Node
    {
        return $this;
    }

    public function done(): void
    {
    }
}

function types(?Node $n, Node $sure, ?int $i): void
{
    dumpType($n?->value);
    dumpType($n?->next?->value);
    dumpType($n?->next()?->next()?->value);
    dumpType($n?->sure()->value);
    dumpType($n?->map['a']);
    dumpType($n?->map);
    dumpType($sure?->value);
    dumpType($n?->value ?? 'x');
    if ($n?->value) {
        dumpType($n);
    }
    if ($n?->next !== null) {
        dumpType($n);
        dumpType($n->next);
    }
    if ($n?->value === 5) {
        dumpType($n);
    } else {
        dumpType($n);
    }
    dumpType(isset($n?->next->value));
}

function errors(?Node $n, Node $sure, ?int $i, ?object $o): void
{
    $sure?->done();
    echo $sure?->value;
    $n?->missing();
    $n?->missing;
    $n?->next()->done();
    $n?->value = 5;
    $i?->foo;
    $i?->foo();
    $r = &$n?->value;
    unset($n?->value);
    echo $sure?->value ?? 'x';
    foreach ([1] as $n?->value) {
    }
    $n->value;
}

function more(?Node $n, ?Node $m): void
{
    if ($n?->next?->next !== null) {
        dumpType($n->next->next);
        dumpType($n?->next?->next);
    }
    if ($n?->next()?->next) {
        dumpType($n->next());
        dumpType($n->next()->next);
    }
    if ($m?->next === null) {
        dumpType($m);
        return;
    }
    dumpType($m->next);
    $m->next = null;
    dumpType($n?->map['a'] ?? 'x');
    dumpType($n?->next->map['a']);
    dumpType(($n?->map)['a']);
    if ($n?->map['a']) {
        dumpType($n);
    }
    dumpType($n?->map['a']);
    if ($n?->value === 5) {
        dumpType($n->value);
    }
    if (isset($n?->next)) {
        dumpType($n);
        dumpType($n->next);
    }
}

class Counted
{
    public int $y = 1;
}

function comparedCounted(?Counted $x, Counted $sure): void
{
    if ($x?->y > 5) {
        dumpType($x);
    }
    if ($x?->y === null) {
        dumpType($x);
    }
    if ($sure?->y === null) {
        echo 1;
    }
}

function testedCounted(?Counted $x, Counted $sure): void
{
    if (is_null($x?->y)) {
        dumpType($x);
    } else {
        dumpType($x);
    }
    if (!is_int($x?->y)) {
        dumpType($x);
    } else {
        dumpType($x->y);
    }
    if (is_null($sure?->y)) {
        echo 1;
    }
    if (!is_int($sure->y)) {
        echo 1;
    }
    $tested = is_int($sure->y);
    echo $tested;
}
