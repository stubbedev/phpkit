<?php

namespace Features\SetHooks;

use function PHPStan\dumpType;

class Hooked
{
    /** @var list<int> */
    public array $a = [] {
        set(int|array $value) => (array) $value;
    }
    /** @var list<int> */
    public array $b = [] {
        set(int|array $value) { dumpType($value); $this->b = (array) $value; }
    }
    /** @var list<int> */
    public array $c = [] {
        set => $value;
    }
    /** @var list<int> */
    public array $d = [] {
        set => 'x';
    }
    /** @var list<int> */
    public array $e = [] {
        set(array $value) => $value;
    }
    /** @var list<int> */
    public array $f = [] {
        set(array $value) { dumpType($value); $this->f = $value; }
    }
    /** @var list<int> */
    public array $g = [] {
        set(array $value) { $this->g = ['a' => 'x']; }
    }
}
function outside(Hooked $h, array $any, mixed $m): void
{
    $h->a = $any;
    $h->c = $any;
    $h->e = $any;
    $h->e = ['a' => 'b'];
    $h->a = 5;
    $h->e = $m;
}
interface Named {}
class Impl implements Named { public string $n = ''; }
/** @template T of object */
class Bag
{
    /** @var Impl */
    public Named $i {
        set(Named|string $v) { dumpType($v); $this->i = $v instanceof Impl ? $v : new Impl(); }
    }
    /** @var T */
    public object $t {
        set(object $v) { dumpType($v); $this->t = $v; }
    }
    /** @var non-empty-string|null */
    public ?string $s = null {
        set(int|string|null $v) { dumpType($v); $this->s = 'x' . $v; }
    }
    /** @var array<string, int> */
    public array $doc = [] {
        /** @param array<string, int>|list<string> $v */
        set(array $v) { dumpType($v); $this->doc = []; }
    }
    public int $p {
        set(int|string $v) { dumpType($v); $this->p = (int) $v; }
    }
}
/** @param Bag<Impl> $b */
function bags(Bag $b, Named $n, string $s): void
{
    $b->i = $n;
    $b->i = 'x';
    $b->i = 5;
    $b->t = $n;
    $b->s = $s;
    $b->s = 5;
    $b->s = 1.5;
    $b->doc = ['a' => 1];
    $b->doc = ['a'];
    $b->p = 'x';
    $b->p = 1.5;
}

class Mutated
{
    public int $computed { get => 1; }
    public int $stored { set { $this->stored = $value; } }
    /** @var array<int, int> */
    public array $list = [] { get => $this->list; set => $value; }
    private int $back = 1;
    public int $reference { &get => $this->back; }
}

function mutates(Mutated $m): void
{
    $m->computed++;
    unset($m->computed);
    $held = &$m->computed;
    $m->stored++;
    unset($m->stored);
    $m->list[] = 1;
    $m->list = [1];
    $byReference = &$m->reference;
}

class DocParameter
{
    /** @var array<int> */
    public array $narrowed = [] { /** @param array<string> $value */ set(array $value) { $this->narrowed = []; } }
    /** @var array<int> */
    public array $widened = [] { /** @param array<int|string> $value */ set(array $value) { $this->widened = []; } }
    public int $positive = 1 { /** @param positive-int $value */ set(int $value) { $this->positive = $value; } }
}

class FinalHooks
{
    public int $a { final get => 1; }
    public int $b { get => 1; final set => 1; }
}

class OverridesFinalHooks extends FinalHooks
{
    public int $a { get => 2; }
    public int $b { get => 2; set => 2; }
}
