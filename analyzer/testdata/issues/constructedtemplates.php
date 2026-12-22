<?php
namespace ConstructedTemplates;
class Att { public string $name = ''; }
/**
 * @template K
 * @template V
 */
abstract class Lz {
  /**
 * @return \Traversable<K, V>
 */
  abstract function getIterator(): \Traversable;
  /**
 * @return \CachingIterator
 */
  function c() { return new \CachingIterator($this->getIterator(), 1); }
  function c2(): void { $x = new \CachingIterator($this->getIterator(), 1); $x; }
}
/**
 * @template X
 */
class Coll {
  /**
 * @param array<X> $a
 */
  function __construct(array $a = []) {}
  /**
 * @param X ...$values
 * @return $this
 */
  function push(...$values) { return $this; }
  /**
 * @param iterable<X> $items
 * @return static
 */
  function merge($items) { return $this; }
  /**
 * @template M
 * @param callable(X): M $cb
 * @return Coll<M>
 */
  function map(callable $cb) { return new Coll([]); }
}
/**
 * @param Coll<string> $r
 */
function f(object $o, ?callable $cb, \Closure $c, Coll $r) {
  $a = (new \ReflectionClass($o))->getAttributes(Att::class);
  $a;
  if ($a) { $a[0]->newInstance(); }
  $x = new Coll();
  $x;
  $x->push('a');
  $x;
  $x->push('a');
  $x->merge(['a']);
  (new Coll())->merge($r);
  $r->map($c);
  if ($cb) $r->map($cb);
  (new Coll())->map(fn ($q) => $q);
}
