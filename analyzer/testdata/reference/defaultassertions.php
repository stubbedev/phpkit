<?php
namespace Defaultassertions;
use function PHPStan\dumpType;
/** @template TK of array-key
 *  @template-covariant TV */
class C {
  /** @var array<TK, TV> */
  protected $items = [];
  /** @param iterable<TK, TV>|null $v */
  function __construct($v = []) {}
  /** @phpstan-assert-if-true null $this->first()
   *  @phpstan-assert-if-true null $this->last()
   *  @phpstan-assert-if-false TV $this->first()
   *  @phpstan-assert-if-false TV $this->last()
   *  @return bool */
  function isEmpty() { return true; }
  /**
   * @template TFirstDefault
   *
   * @param  (callable(TV, TK): bool)|null  $callback
   * @param  TFirstDefault|(\Closure(): TFirstDefault)  $default
   * @return TV|TFirstDefault */
  function first(?callable $callback = null, $default = null) { throw new \Exception; }
  /**
   * @template TLastDefault
   *
   * @param  (callable(TV, TK): bool)|null  $callback
   * @param  TLastDefault|(\Closure(): TLastDefault)  $default
   * @return TV|TLastDefault */
  function last(?callable $callback = null, $default = null) { throw new \Exception; }
  /**
   * @param  (callable(TV, TK): bool)|null  $callback
   * @return static */
  function filter(?callable $callback = null) { return $this; }
}
/** @param C<string, non-empty-list<string>> $o
 *  @param C<string, int> $i
 *  @param bool $b */
function run(C $o, C $i, $b): void {
  dumpType($o->first()); dumpType($o->last()); 
  dumpType($i->first()); dumpType($i->last()); 
  if ($o->isEmpty()) { dumpType(1); }
  if ($i->isEmpty()) { dumpType(1); }
  $q = (new C(['a' => $b ? ['a','b'] : null]))->filter();
  dumpType($q); dumpType($q->first());
  if ($q->isEmpty()) { dumpType(1); }
  if ($q->isEmpty()) { throw new \Exception; }
  dumpType($q->first()); 
}
