<?php

namespace App\Implicit\UndefinedMethods;

interface One { public function name(): string; public function both(): int; }
interface Two { public function other(): int; public function both(): string; }
interface Three { public function other(): float; }
final class Bare {}
/** @template TKey of array-key
 * @template TValue
 * @implements \ArrayAccess<TKey, TValue> */
final class Bag implements \ArrayAccess {
    /** @param array<TKey, TValue> $items */
    public function __construct(private array $items = []) {}
    public function offsetExists(mixed $offset): bool { return isset($this->items[$offset]); }
    public function offsetGet(mixed $offset): mixed { return $this->items[$offset]; }
    public function offsetSet(mixed $offset, mixed $value): void { $this->items[$offset] = $value; }
    public function offsetUnset(mixed $offset): void { unset($this->items[$offset]); }
}
function str(string $s): void {}
/**
 * @param Bag<int, int> $bag
 * @param \Traversable<int, int> $t
 */
function f(One|Two $u, One|Two|Three $w, One|Two|null $n, One&Two $i, Bare $b, One|string $s, Bag $bag, \Traversable $t, bool $c): void
{
    str($u->name());
    str($u->nope());
    str($w->other());
    str($n->name());
    str($s->name());
    str($b->nope());
    $b->nope()->x();
    str($b?->nope());
    str(Bare::made());
    $bag[$b->nope()] = 1;
    $bag[$t->key()] = $t->current();
    $bag[1] = $b->nope();
    foreach ($b->nope() as $x) { str($x); }
    $m = $c ? new Bare : $u;
    str($m->both());
    echo $b->nope()['x'];
}
