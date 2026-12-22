<?php
namespace Methodassertions;
use function PHPStan\dumpType;
/** @template K
 *  @template T */
class C {
  /** @param array<K, T> $v */
  function __construct(public array $v = []) {}
  /** @phpstan-assert-if-true T $this->first()
   *  @phpstan-assert-if-false null $this->first()
   *  @return bool */
  function isNotEmpty() { return $this->v !== []; }
  /** @phpstan-assert-if-true !null $this->first() */
  function b(): bool { return $this->v !== []; }
  /** @phpstan-assert-if-true T $x */
  function has(mixed $x): bool { return true; }
  /** @phpstan-assert-if-true string $this->first() */
  function strs(): bool { return true; }
  /** @phpstan-assert-if-true null $this->first() */
  function nul(): bool { return true; }
  /** @return T|null */
  function first() { return null; }
  /** @phpstan-assert T $x */
  function must(mixed $x): void {}
}
/** @param C<never, never> $n
 *  @param C<int, int> $i */
function run(C $n, C $i, mixed $m, int $z): void {
  $c = new C;
  if ($c->isNotEmpty()) { echo 1; }
  if ($n->isNotEmpty()) { echo 1; }
  if ($i->isNotEmpty()) { echo 1; }
  if ($n->has($m)) { echo 1; }
  if ($i->has($z)) { echo 1; }
  if ($n->has($z)) { echo 1; }
  if ($i->strs()) { echo 1; }
  if ($i->nul()) { echo 1; }
  if ($n->nul()) { echo 1; }
  if ($n->b()) { echo 1; }
  if (!$n->isNotEmpty()) { echo 1; }
  $q = $n->isNotEmpty();
}
function run2(C $x): void {
  $c = new C;
  if ($x->b()) { $c->v[1] = 1; }
  while ($x->b()) { $c = new C; }
  if ($c->isNotEmpty()) { echo 1; }
}
