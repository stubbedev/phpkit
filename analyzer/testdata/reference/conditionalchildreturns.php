<?php
namespace Nf;
use function PHPStan\dumpType;
/** @template V = mixed
 * @template R = mixed */
interface PI {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return PI<($f is null ? V : A), R> */
  function then(?callable $f = null): PI;
}
/** @template V = mixed
 * @template R = mixed
 * @implements PI<V, R> */
class P implements PI {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return PI<($f is null ? V : A), R> */
  function then(?callable $f = null): PI {
    /** @var PI<($f is null ? V : A), R> $p */
    $p = $this->mk($f);
    dumpType($p);
    return $p;
  }
  function mk(mixed $f): mixed { return $f; }
}
/** @template V = mixed
 * @template R = mixed
 * @extends P<V, R> */
class Q extends P {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return ($f is null ? self<V, R> : PI<A, R>) */
  function then(?callable $f = null): PI { return $this; }
}
/** @template V = mixed
 * @template R = mixed
 * @implements PI<V, R> */
class F implements PI {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return ($f is null ? self<V, R> : PI<A, R>) */
  function then(?callable $f = null): PI { return $this; }
}
/** @template V = mixed
 * @template R = mixed
 * @implements PI<V, R> */
class G implements PI {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return PI<V|A, R> */
  function then(?callable $f = null): PI { return $this; }
}
/** @template V
 * @implements PI<V, int> */
class H implements PI {
  /** @template A = never
   * @param (callable(V): A)|null $f
   * @return PI<A, int> */
  function then(?callable $f = null): PI { return $this; }
}
