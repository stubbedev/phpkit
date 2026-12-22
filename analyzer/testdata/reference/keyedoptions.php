<?php
namespace Keyedoptions;
use function PHPStan\dumpType;
class C {
  /** @param array{a?: int, b: string, ...} $o
   * @param array{a?: int, b: string, ...<string, int>} $p
   * @param array{a?: int, c: bool, ...<int, bool>} $q
   * @param array{a?: int, c: bool, d?: float} $r
   * @param array{a?: int, ...} $t
   * @param array{x: int}|array{y: int, ...} $v */
  function a(array $o, array $p, array $q, array $r, array $t, array $v, string $s): void {
    dumpType($o + $r); dumpType($r + $o); dumpType($p + $r); dumpType($r + $p); dumpType($p + $q); dumpType($o + $p); dumpType($p + $o); dumpType($q + $p);
    dumpType($t + ['z' => 1]); dumpType(['z' => 1] + $t); dumpType($t + $r); dumpType($v + $r);
    $x = $t; $x[$s] = 1; dumpType($x); $x = $t; $x['z'] = 1; dumpType($x); $x = $t; $x['a'] = 1; dumpType($x);
    if ($s) { $x = $t; } else { $x = $t; $x['z'] = 1; } dumpType($x);
    if ($s) { $x = $o; } else { $x = $t; } dumpType($x);
    if ($s) { $x = $o; } else { $x = $p; } dumpType($x);
    if ($s) { $x = $o; } else { $x = $r; } dumpType($x);
    if ($s) { $x = $o; } else { $x = $o; unset($x['b']); } dumpType($x);
    dumpType([...$o]); dumpType([...$o, 'b' => 1]); dumpType(array_merge($o, $r)); dumpType(array_merge($r, $p));
  }
}
