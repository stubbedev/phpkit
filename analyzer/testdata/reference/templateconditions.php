<?php
namespace Templateconditions;
use function PHPStan\dumpType;
/** @template T */ interface Box {}
class Pr {
  /** @template F
   * @param F $x
   * @return Box<(F is null ? int : string)> */
  function a($x) { /** @var Box<(F is null ? int : string)> $p */ $p = foo(); dumpType($p); return $p; }
  /** @template F
   * @param F $x
   * @return (F is null ? int : string) */
  function b($x) { /** @var (F is null ? int : string) $p */ $p = foo(); dumpType($p); return $p; }
  /** @param int|null $x
   * @return ($x is null ? int : string) */
  function c($x) { if ($x === null) { /** @var ($x is null ? int : string) $p */ $p = foo(); dumpType($p); return $p; } return 'a'; }
}
/** @return mixed */ function foo() { return 1; }
