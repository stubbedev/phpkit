<?php
namespace Agreed\Maskoperands;
class A { const X_A = 1; const X_B = 2; const MAP = [1 => 'a', 4 => 'b']; const S = ['a' => 1]; }
enum E: int { case A = 1; case B = 2; }
class T {
 /** @template T of int
  * @param int-mask-of<T> $x
  * @param int-mask<T, 1> $y */
 public function a(int $x, int $y): void {}
 /** @param int-mask-of<int> $x */ public function b(int $x): void {}
 /** @param int-mask-of<0|1> $x */ public function c(int $x): void {}
 /** @param int-mask-of<int<0,3>> $x */ public function d(int $x): void {}
 /** @param int-mask-of<Missing::X_*> $x */ public function e(int $x): void {}
 /** @param int-mask-of<A::NOPE_*> $x */ public function f(int $x): void {}
 /** @param int-mask-of<A::NOPE> $x */ public function g(int $x): void {}
 /** @param int-mask-of<key-of<A::MAP>> $x */ public function h(int $x): void {}
 /** @param int-mask-of<key-of<A::S>> $x */ public function i(int $x): void {}
 /** @param int-mask-of<A::*> $x */ public function j(int $x): void {}
 /** @param int-mask-of<value-of<E>> $x */ public function k(int $x): void {}
 /** @param int-mask<A::X_A, A::X_B> $x */ public function l(int $x): void {}
 /** @param int-mask<A::NOPE> $x */ public function m(int $x): void {}
 /** @param int-mask<Missing::X> $x */ public function n(int $x): void {}
 /** @param int-mask<1, Missing::X> $x */ public function o(int $x): void {}
}
