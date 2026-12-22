<?php
namespace Ng;
use function PHPStan\dumpType;
/** @param array<string>|bool|string|null $p
 * @param array<string>|\UnitEnum $u
 * @param array<string>|null $n
 * @param array<string, true> $h */
function f($p, $u, $n, mixed $m, array $h): void {
  dumpType(array_flip($p));
  dumpType(array_flip($u));
  dumpType(array_flip($n));
  dumpType(array_flip($m));
  $a = $h; $a += array_flip($p); dumpType($a);
  $b = $h; $b += array_flip($m); dumpType($b);
  $c = $h; $c += array_flip($n); dumpType($c);
  $d = $h; $d += $m;
  $e = $h + array_flip($p);
}
