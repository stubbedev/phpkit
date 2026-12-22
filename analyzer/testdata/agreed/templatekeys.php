<?php
namespace Agreed\Templatekeys;
abstract class M { public function __get(string $k): mixed { return 1; } }
abstract class N { }
class O1 { public int $a = 1; }
/** @template T of M
 *  @template U of N
 * @template V of O1 */
class R {
 /** @var T */ private $m; /** @var U */ private $n; /** @var V */ private $v;
 /** @return T&object{b: int} */ function a() { return $this->m; }
 /** @return U&object{b: int} */ function b() { return $this->n; }
 /** @return V&object{b: int} */ function c() { return $this->v; }
 /** @return object{b: int} */ function d() { return $this->m; }
 /** @return object{b: int} */ function e() { return $this->n; }
 /** @return object{b: int} */ function f(M $x) { return $x; }
 /** @return object{b: int} */ function g(N $x) { return $x; }
 /** @return object{a: int} */ function h(O1 $x) { return $x; }
 /** @return object{b: int} */ function i(O1 $x) { return $x; }
 /** @return M&object{b: int} */ function j(M $x) { return $x; }
 /** @return N&object{b: int} */ function k(N $x) { return $x; }
 /** @return object{b: int} */ function l(\stdClass $x) { return $x; }
 /** @return array<int, T&object{b: int}> */ function m() { return [$this->m]; }
 /** @return array<int, U&object{b: int}> */ function n() { return [$this->n]; }
 /** @return \ArrayObject<int, T&object{b: int}> */ function o() { /** @var \ArrayObject<int, T> $x */ $x = 1; return $x; }
 /** @return \ArrayObject<int, U&object{b: int}> */ function p() { /** @var \ArrayObject<int, U> $x */ $x = 1; return $x; }
}
