<?php
namespace Offsetaccumulation;
use function PHPStan\dumpType;
class C {
  /** @param array{a?: int, b: string, ...} $o
   * @param array{a?: int, b: string, ...<string, int>} $p
   * @param array{a?: int, b: string, ...<int, bool>} $q
   * @param 'x'|'y' $u */
  function a(array $o, array $p, array $q, string $s, int $i, string $u, mixed $m): void {
    $x = $o; $x['s'] = true; dumpType($x);
    $x = $o; $x['a'] = true; dumpType($x);
    $x = $o; $x['b'] = true; dumpType($x);
    $x = $o; $x[$s] = true; dumpType($x);
    $x = $o; $x[$i] = true; dumpType($x);
    $x = $o; $x[] = true; dumpType($x);
    $x = $o; $x[3] = true; dumpType($x);
    $x = $o; $x[$u] = true; dumpType($x);
    $x = $o; $x[$m] = true; dumpType($x);
    $x = $o; $x['s']['t'] = true; dumpType($x);
    $x = $p; $x['s'] = true; dumpType($x);
    $x = $p; $x['s'] = 5; dumpType($x);
    $x = $p; $x[$s] = 5; dumpType($x);
    $x = $p; $x[$s] = 'f'; dumpType($x);
    $x = $p; $x[] = 5; dumpType($x);
    $x = $p; $x[$u] = 5; dumpType($x);
    $x = $q; $x['s'] = true; dumpType($x);
    $x = $q; $x[$s] = true; dumpType($x);
    $x = $q; $x[] = true; dumpType($x);
    $x = $q; $x[] = 5; dumpType($x);
    $x = $q; $x[$i] = 5; dumpType($x);
  }
  /** @param array{a?: int, b: string, ...} $o */
  function l(array $o): void { foreach ([1, 2, 3] as $i) { $o['k' . $i] = 1; } dumpType($o); }
  /** @param array{a?: int, b: string, ...} $o */
  function n(array $o): void { while (rand()) { $o['x'] = ($o['x'] ?? 0) + 1; } dumpType($o); }
  /** @param array{a?: array<int>, b: string, ...} $o */
  function k(array $o): void { $o['a'][] = 4; dumpType($o); $o['z'][] = 4; dumpType($o); unset($o['z']); dumpType($o); $o += ['p' => 1]; dumpType($o); }
}
class E {
  /** @param array{a?: int, b: string, ...} $o */
  function m(array $o): void { while (rand()) { $o[] = 1; } dumpType($o); }
  /** @param array{a?: int, b: string, ...} $o
   * @param list<string> $l */
  function n(array $o, array $l): void { foreach ($l as $i) { $o[$i] = 1; } dumpType($o); foreach ($l as $i) { $o[] = $i; } dumpType($o); }
  /** @param array{a?: int, b: string, ...} $o */
  function p(array $o): void { for ($i = 0; $i < 300; $i++) { $o['x' . $i] = $i; } dumpType($o); }
}
