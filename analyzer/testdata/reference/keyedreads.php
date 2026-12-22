<?php
namespace Keyedreads;
use function PHPStan\dumpType;
/** @param list<string> $list
 * @param array<int, string> $ints
 * @param array{a: int} $shape
 * @param array<string, string> $strs */
function f(array $list, array $ints, array $shape, array $strs): void {
  if (!empty($list['q'])) { dumpType($list); dumpType($list['q']); echo $list['q']; }
  if (isset($list['q'])) { dumpType($list); dumpType($list['q']); echo $list['q']; }
  if (!empty($ints['q'])) { dumpType($ints); dumpType($ints['q']); echo $ints['q']; }
  if (isset($ints['q'])) { dumpType($ints); dumpType($ints['q']); echo $ints['q']; }
  if (!empty($shape['q'])) { dumpType($shape); dumpType($shape['q']); echo $shape['q']; }
  if (isset($shape['q'])) { dumpType($shape); dumpType($shape['q']); echo $shape['q']; }
  if (!empty($strs[1])) { dumpType($strs); dumpType($strs[1]); echo $strs[1]; }
  if (isset($strs[1])) { dumpType($strs); dumpType($strs[1]); echo $strs[1]; }
  if (!empty($list[-1])) { dumpType($list); dumpType($list[-1]); echo $list[-1]; }
  if (isset($list[-1])) { dumpType($list); dumpType($list[-1]); echo $list[-1]; }
}
