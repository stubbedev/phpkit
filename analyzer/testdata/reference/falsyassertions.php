<?php
namespace Falsyassertions;
use function PHPStan\dumpType;
/** @template TV */
class C {
  /** @param array<TV> $v */
  function __construct(public array $v = []) {}
  /** @phpstan-assert-if-true null $this->first()
   *  @phpstan-assert-if-false TV $this->first()
   *  @return bool */
  function isEmpty() { return true; }
  /** @phpstan-assert-if-true string $x
   *  @return bool */
  function str(mixed $x) { return true; }
  /** @phpstan-assert-if-true int $this->n()
   *  @return bool */
  function i() { return true; }
  /** @return string */
  function n() { return ''; }
  /**
   * @template TD
   * @param (callable(TV): bool)|null $cb
   * @param TD|(\Closure(): TD) $d
   * @return TV|TD */
  function first(?callable $cb = null, $d = null) { return $this->v[0] ?? $d; }
  /**
   * @template TD
   * @param TD $d
   * @return TV|TD */
  function sec($d = null) { return $this->v[0] ?? $d; }
  /**
   * @template TD
   * @param TD|array<TD> $d
   * @return TV|TD */
  function sec2($d = null) { return $this->v[0] ?? $d; }
}
/** @phpstan-assert-if-true string $x
 *  @return bool */
function str(mixed $x) { return true; }
/** @param C<int> $c */
function run(C $c, int $i): void {
  dumpType($c->first()); dumpType($c->sec()); dumpType($c->sec2());
  if ($c->isEmpty()) { dumpType(1); }
  if ($c->i()) { dumpType(2); }
  if ($c->str($i)) { dumpType(3); }
  if (str($i)) { dumpType(4); }
  if ($c->i()) { dumpType($c->n()); return; }
  dumpType(5);
}
