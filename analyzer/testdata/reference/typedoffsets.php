<?php
namespace Typedoffsets;
/** @param array<string, int>|null $n
 * @param array<class-string, int> $c
 * @param array<string, int> $sa
 * @param array<int, int> $ia
 * @param array<int, int> $wa
 * @param list<int>|null $l
 * @param array{a: int}|null $sh
 * @param array<string, int>|false $f
 * @param array{0: string, 1?: string} $o
 * @param 0|1 $z
 * @param string|null $sn
 * @param array<string, int>|string $as
 * @param int|string $is
 * @param array-key $ak
 */
function t($n, $c, $sa, $ia, array $wa, $l, $sh, $f, $o, int $z, ?string $sn, string $s, int $i, $as, $is, $ak, mixed $m): void {
  echo $n['a'];
  echo $n[$s];
  echo $n[$sn];
  echo $n[$m];
  echo $c[$sn];
  echo $c[$s];
  echo $sa[$sn];
  echo $ia[$sn];
  echo $ia[$is];
  echo $ia[$ak];
  echo $l[$i];
  echo $l[0];
  echo $l[$s];
  echo $sh['a'];
  echo $sh[$s];
  echo $sh[$i];
  echo $f[$s];
  echo $o[$z];
  echo $sn[$i];
  echo $sn[-1];
  echo $sn[0];
  echo $s[$z];
  echo $as[$s];
  echo $sa[$is];
  echo $sa[$i];
  echo $c[$i];
  if (isset($n[$s])) { echo $n[$s]; }
  echo $n[$s] ?? 1;
  $n[$s] = 1;
}
/** @param array<string, int>|null $n */
function u($n, string $s): void { $n[$s]++; }
/** @param array<string, int>|null $n */
function v($n, string $s): void { $n[$s][] = 1; }
/** @param array<string, array<string, int>>|null $n */
function w($n, string $s): void { echo $n[$s][$s]; }
/** @param array<string, array<string, int>|null> $n */
function x($n, string $s): void { echo $n[$s][$s]; }
