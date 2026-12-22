<?php
namespace Conditionalboxes;
use function PHPStan\dumpType;
/** @template-covariant TValue
 *  @template-covariant TReason */
interface PI {
  /**
   * @template F = never
   * @template R = never
   * @param (callable(TValue): F)|null $onF
   * @param (callable(TReason): R)|null $onR
   * @return PI<($onF is null ? TValue : F)|($onR is null ? never : R), ($onF is null ? never : \Throwable)|($onR is null ? TReason : \Throwable)>
   */
  function then(?callable $onF = null, ?callable $onR = null): PI;
}
/** @template T */ interface Box {}
/** @template TValue
 * @template TReason
 * @implements PI<TValue, TReason> */
abstract class Pr implements PI {
  /**
   * @template F = never
   * @template R = never
   * @param (callable(TValue): F)|null $onF
   * @param (callable(TReason): R)|null $onR
   * @return PI<($onF is null ? TValue : F)|($onR is null ? never : R), ($onF is null ? never : \Throwable)|($onR is null ? TReason : \Throwable)>
   */
  function then(?callable $onF = null, ?callable $onR = null): PI {
    /** @var PI<($onF is null ? TValue : F)|($onR is null ? never : R), ($onF is null ? never : \Throwable)|($onR is null ? TReason : \Throwable)> $p */
    $p = foo();
    dumpType($p);
    return $p;
  }
  /** @template F
   * @param F|null $x
   * @return Box<($x is null ? int : F)> */
  function a($x) { /** @var Box<($x is null ? int : F)> $p */ $p = foo(); dumpType($p); return $p; }
  /** @template F
   * @param F|null $x
   * @return ($x is null ? int : F) */
  function b($x) { /** @var ($x is null ? int : F) $p */ $p = foo(); dumpType($p); return $p; }
  /** @template F
   * @param F|null $x
   * @return Box<($x is null ? int : F)> */
  function c($x) { /** @var Box<int|F> $p */ $p = foo(); dumpType($p); return $p; }
  /** @template F
   * @param F|null $x
   * @return Box<($x is null ? int : F)> */
  function d($x) { /** @var Box<int> $p */ $p = foo(); dumpType($p); return $p; }
}
/** @return mixed */ function foo() { return 1; }
