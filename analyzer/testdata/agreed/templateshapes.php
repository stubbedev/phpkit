<?php
namespace Agreed\Templateshapes;
class M { public function __get($k) { return 1; } }
class P { }
/** @template T of M
 *  @template U of P = P
 * @template A of string = 'pivot' */
class R {
 /** @var T */ private $m;
 /** @return T&object{b: U} */ function a() { return $this->m; }
 /** @return T&object{A: U} */ function b() { return $this->m; }
 /** @return object{A: U} */ function c() { return $this->m; }
 /** @return object{A: P} */ function d() { return $this->m; }
 /** @return object{A: int} */ function e() { return $this->m; }
 /** @return object{A: int} */ function f(M $m) { return $m; }
 /** @return object{b: int} */ function g(M $m) { return $m; }
}
