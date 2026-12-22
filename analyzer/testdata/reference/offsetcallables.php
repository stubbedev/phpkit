<?php
namespace Offsetcallables;
use function PHPStan\dumpType;
class C {
  /** @param array{h: callable(int): int} $c */
  function a(array $c): void { if (!is_callable($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h: callable} $c */
  function b(array $c): void { if (!is_callable($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h: \Closure} $c */
  function c(array $c): void { if (!is_callable($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h?: int} $c */
  function d(array $c): void { if (isset($c['h']) && !is_int($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h?: int, ...} $c */
  function e(array $c): void { if (isset($c['h'])) { if (!is_int($c['h'])) { throw new \Exception('x'); } } }
  /** @param array{h?: callable} $c */
  function f(array $c): void { if (isset($c['h'])) { if (!is_callable($c['h'])) { throw new \Exception('x'); } } }
  /** @param array{h?: string|int} $c */
  function g(array $c): void { if (isset($c['h'])) { if (!is_scalar($c['h'])) { throw new \Exception('x'); } } }
  /** @param array<string, callable> $c */
  function h(array $c): void { if (isset($c['h'])) { if (!is_callable($c['h'])) { throw new \Exception('x'); } } }
  /** @param array{h: iterable<int>} $c */
  function i(array $c): void { if (!is_iterable($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h: array<int>} $c */
  function j(array $c): void { if (!is_array($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h: \Countable} $c */
  function k(array $c): void { if (!is_object($c['h'])) { throw new \Exception('x'); } }
  /** @var callable */ public $p;
  /** @var array{callable} */ public $q;
  function l(): void { if (!is_callable($this->p)) { throw new \Exception('x'); } if (!is_callable($this->q[0])) { throw new \Exception('x'); } }
  /** @param array{h: callable} $c */
  function m(array $c): void { if (is_callable($c['h'])) { throw new \Exception('x'); } }
  /** @param array{h: callable} $c */
  function n(array $c): void { echo is_callable($c['h']) ? 1 : 2; echo is_callable($c['h']); $x = is_callable($c['h']); if (is_callable($c['h']) && $x) { echo 1;} }
}
