<?php
namespace Assertedreturns;
/** @template TV */
class C {
  /** @param TV $v */
  function __construct(public $v) {}
  /** @phpstan-assert-if-true null $this->first()
   *  @phpstan-assert-if-false TV $this->first()
   *  @return bool */
  function a() { return true; }
  /** @phpstan-assert-if-false TV $this->first()
   *  @return bool */
  function b() { return true; }
  /** @phpstan-assert-if-false TV $this->first()
   *  @phpstan-assert-if-true null $this->first()
   *  @return bool */
  function c() { return true; }
  /** @phpstan-assert-if-true null $this->first()
   *  @phpstan-assert-if-false int|null $this->first()
   *  @return bool */
  function d() { return true; }
  /** @phpstan-assert-if-false int|null $this->first()
   *  @return bool */
  function e() { return true; }
  /** @phpstan-assert-if-true string $this->first()
   *  @return bool */
  function f() { return true; }
  /** @phpstan-assert-if-true !int $this->first()
   *  @phpstan-assert-if-true !null $this->first()
   *  @return bool */
  function g() { return true; }
  /** @phpstan-assert-if-true string $this->first()
   *  @phpstan-assert-if-true int $this->first()
   *  @return bool */
  function h() { return true; }
  /** @phpstan-assert-if-true null $this->first()
   *  @phpstan-assert-if-true null $this->last()
   *  @phpstan-assert-if-false TV $this->first()
   *  @phpstan-assert-if-false TV $this->last()
   *  @return bool */
  function i() { return true; }
  /** @phpstan-assert-if-true int|string $this->first()
   *  @phpstan-assert-if-true int|null $this->first()
   *  @return bool */
  function j() { return true; }
  /** @return TV|null */
  function first() { return null; }
  /** @return TV|null */
  function last() { return null; }
}
/** @param C<int|null> $m
 * @param C<int> $i */
function run(C $m, C $i): void {
  if ($m->a()) { echo 1; }
  if ($m->b()) { echo 1; }
  if ($m->c()) { echo 1; }
  if ($m->d()) { echo 1; }
  if ($m->e()) { echo 1; }
  if ($m->f()) { echo 1; }
  if ($m->g()) { echo 1; }
  if ($m->h()) { echo 1; }
  if ($m->i()) { echo 1; }
  if ($m->j()) { echo 1; }
  if ($i->a()) { echo 1; }
  if ($i->b()) { echo 1; }
  if ($i->c()) { echo 1; }
  if ($i->d()) { echo 1; }
  if ($i->e()) { echo 1; }
  if ($i->f()) { echo 1; }
  if ($i->g()) { echo 1; }
  if ($i->h()) { echo 1; }
  if ($i->i()) { echo 1; }
  if ($i->j()) { echo 1; }
}
