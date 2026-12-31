<?php
namespace UnresolvedTemplates;
/**
 * @template X
 */
class Coll {
  /**
   * @param array<X> $a
   */
  function __construct(private array $a = []) {}
  /**
   * @return X
   */
  function first() { foreach ($this->a as $x) return $x; throw new \Exception; }
  /**
   * @return X|null
   */
  function maybe() { foreach ($this->a as $x) return $x; return null; }
  /**
   * @param callable(X): bool $f
   */
  function each(callable $f): void {}
  /**
   * @template M
   * @param callable(X): M $f
   * @return Coll<M>
   */
  function map(callable $f) { return new Coll(array_map($f, $this->a)); }
}
/**
 * @template T
 * @param T $a
 * @return T
 */
function id($a) { return $a; }
function r1(): int {
  $c = new Coll();
  $x = $c->first();
  $x;
  return 1;
}
function r2(): int {
  $c = new Coll();
  $c->first();
  return 1;
}
function r3(): int {
  $c = new Coll();
  $c->each(fn ($z) => $z);
  $c->each(function ($z) { id($z); echo 1; return true; });
  $c->map(fn ($z) => $z);
  $c->map(fn ($z) => [$z]);
  $c->maybe();
  if ($c->maybe()) { echo 2; }
  if ($c->maybe() === null) { echo 2; }
  foreach ([] as $k) { id($k); echo 1; }
  return 1;
}
function r4(): int {
  (new Coll())->first();
  return 1;
}
function r5(): int {
  $a = new \ArrayObject();
  $a[] = 1;
  $a['x'] = 2;
  $a->append(3);
  foreach ($a as $k => $v) { $k; $v; }
  $a['x'];
  $s = new \SplObjectStorage();
  $s;
  $s[new \stdClass] = 1;
  $q = new \SplStack();
  $q->push(1);
  $q;
  $q->pop();
  $it = new \ArrayIterator([]);
  $it->current();
  foreach ($it as $v) { $v; }
  return 1;
}
/**
 * @template T of object
 */
class Bag {
  /** @var list<T> */
  private array $items = [];
  /** @param iterable<T> $items */
  function __construct(iterable $items = []) { foreach ($items as $i) { $this->add($i); } }
  /** @param T $item */
  function add(object $item): void { $this->items[] = $item; }
  /** @return T|null */
  function first(): ?object { return $this->items[0] ?? null; }
  function fill(): void { $this->items = unserialize('x'); }
}
/**
 * @template B of Bag
 * @param B $bag
 * @return B
 */
function filled(Bag $bag): Bag { $bag->add(new \ArrayObject()); return $bag; }
function plain(Bag $bag): void { $bag->add(new \ArrayObject()); }
function emptied(): void {
  $added = new Bag();
  $added->add(new \ArrayObject());
  $added->first();
  $given = filled(new Bag());
  $given->first();
  $handed = new Bag();
  plain($handed);
  $handed->first();
  $changed = new Bag();
  $changed->fill();
  $changed->first();
  $untouched = new Bag();
  $untouched->first();
}
