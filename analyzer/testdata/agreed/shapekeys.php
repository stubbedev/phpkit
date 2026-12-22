<?php
namespace Agreed\Shapekeys;
class M { public function __get($k) { return 1; } }
/** @template A of string = 'pivot'
 * @template Z of string */
class R {
 /** @return object{A: int} */ function f(M $m) { return $m; }
 /** @return array{A: int} */ function g() { return ['A' => 1]; }
 /** @return object{A: int, x: int} */ function h(M $m) { return $m; }
}
