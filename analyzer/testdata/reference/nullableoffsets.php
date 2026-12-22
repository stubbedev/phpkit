<?php
namespace Nullableoffsets;
/** @param null $o
 * @param array{a: int}|null $sh
 * @param list<int>|null $l
 * @param \ArrayObject<string, int>|null $ao
 * @param array{a: int, b?: int}|array{c: int}|null $u
 */
function t($o, $sh, $l, $ao, $u, string $s, ?string $sn, int $i): void {
  $x = null;
  echo $x['a'];
  echo $o['a'];
  echo $o[$s];
  echo $sh['zz'];
  echo $l['zz'];
  echo $l[3];
  echo $ao['a'];
  echo $ao[$i];
  echo $u['a'];
  echo $u['b'];
  echo $u['c'];
  echo $sn['a'];
  echo $sn[$s];
  echo $sn[7];
  [$q] = $l;
  ['a' => $r] = $sh;
  if ($sh['a']) { echo 1; }
  $sh['a'] ??= 3;
  if (is_array($l) || $i) { echo $l[0]; }
  $k = $i ? ['a' => 1] : null;
  echo $k['a'];
  while (rand()) { echo $z['m'] ?? 1; $z = ['m' => 1]; }
}
class P { /** @var array<string, int>|null */ public $p; function m(string $s): int { return $this->p[$s]; } function n(): int { return $this->p['x']; } }
