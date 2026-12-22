<?php
namespace Assertedmembers;
/** @template T */
class C {
  /** @phpstan-assert-if-true T $this->first()
   *  @phpstan-assert-if-false null $this->first()
   *  @return bool */
  function a1() { return true; }
  /** @phpstan-assert-if-true T $this->first()
   *  @return bool */
  function a2() { return true; }
  /** @phpstan-assert-if-false null $this->first()
   *  @return bool */
  function a3() { return true; }
  /** @phpstan-assert-if-true T $this->first() */
  function a4(): bool { return true; }
  /** @phpstan-assert-if-true string $this->first()
   *  @return bool */
  function a5() { return true; }
  /** @phpstan-assert-if-true string $this->ps()
   *  @return bool */
  function a6() { return true; }
  /** @phpstan-assert-if-true string $this->pi()
   *  @return bool */
  function a7() { return true; }
  /** @phpstan-assert-if-true string $this->ni()
   *  @return bool */
  function a8() { return true; }
  /** @phpstan-assert-if-true string $this->i
   *  @return bool */
  function a9() { return true; }
  /** @phpstan-assert-if-true int $this->pi()
   *  @return bool */
  function b1() { return true; }
  /** @phpstan-assert-if-true int $this->i
   *  @return bool */
  function b2() { return true; }
  /** @phpstan-assert-if-true int $this->ni()
   *  @return bool */
  function b3() { return true; }
  /** @phpstan-assert-if-true !null $this->first()
   *  @return bool */
  function b4() { return true; }
  /** @phpstan-assert-if-false null $this->nl()
   *  @return bool */
  function b5() { return true; }
  /** @phpstan-assert-if-true T $this->nl()
   *  @return bool */
  function b6() { return true; }
  /** @phpstan-assert-if-true T $this->t()
   *  @return bool */
  function b7() { return true; }
  /** @phpstan-assert-if-true string $this
   *  @return bool */
  function b8() { return true; }
  /** @phpstan-assert-if-true D $this
   *  @return bool */
  function b9() { return true; }
  /** @phpstan-assert-if-true E $this
   *  @return bool */
  function c1() { return true; }
  /** @return T|null */
  function first() { return null; }
  /** @return T */
  function t() { throw new \Exception; }
  /** @phpstan-pure
   * @return string */
  function ps() { return 'a'; }
  /** @phpstan-pure
   * @return int */
  function pi() { return 1; }
  /** @return int */
  function ni() { return rand(); }
  /** @return null */
  function nl() { return null; }
  public int $i = 1;
}
/** @extends C<int> */
class D extends C {}
final class E {}
/** @param C<never> $n
 *  @param C<int> $i
 *  @param C<string> $s */
function run(C $n, C $i, C $s): void {
  if ($n->a1()) { echo 1; }
  if ($n->a2()) { echo 1; }
  if ($n->a3()) { echo 1; }
  if ($n->a4()) { echo 1; }
  if ($n->a5()) { echo 1; }
  if ($i->a5()) { echo 1; }
  if ($i->a6()) { echo 1; }
  if ($i->a7()) { echo 1; }
  if ($i->a8()) { echo 1; }
  if ($i->a9()) { echo 1; }
  if ($i->b1()) { echo 1; }
  if ($i->b2()) { echo 1; }
  if ($i->b3()) { echo 1; }
  if ($n->b4()) { echo 1; }
  if ($i->b5()) { echo 1; }
  if ($i->b6()) { echo 1; }
  if ($i->b7()) { echo 1; }
  if ($n->b7()) { echo 1; }
  if ($i->b8()) { echo 1; }
  if ($i->b9()) { echo 1; }
  if ($i->c1()) { echo 1; }
  if ($s->a1()) { echo 1; }
}
