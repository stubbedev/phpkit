<?php
namespace Absentkeys;
/** @param array{a: int} $sh @param array<string, mixed> $ms */
function wr(string $k, int $i, mixed $m, array $sh, array $ms): void {
    $y = []; echo $y[$k]['b'] ?? 1;
    $z = []; echo isset($z[$k]['b']);
    $u = []; echo $u[$k]['b'];
    echo $sh[$k]['b'] ?? 1;
    echo $ms[$k]['b'] ?? 1;
    $r = []; echo empty($r[$k]['b']);
    $t = []; echo $t['z']['b'] ?? 1;
}
/** @param array{a: int, b: string} $s @param array{1: int, 2: string} $l @param array{a: int}|array<int, int> $u @param int|'a' $kk @param array{a?: int} $op @param array{a: int, ...} $un */
function rd(array $s, array $l, array $u, int|string $kk, array $op, array $un, string $k, int $i, ?string $n, bool $b, object $o, array $arr, mixed $m, int|bool $ib): void {
  echo $u[$i]; echo $u[$k]; echo $s[$kk]; echo $l[$kk];
  echo $op[$i]; echo $un[$i]; echo $op[$k];
  echo $s[$ib]; echo $l[$ib];
  if ($i > 5) { echo $l[$i]; echo $l[$i] ?? 1; }
  if ($i > 0) { echo $l[$i]; }
  if ($i > 0 && $i < 3) { echo $l[$i]; }
  if ($i > 1 && $i < 4) { echo $l[$i]; }
  if (isset($s[$i])) { echo $s[$i]; }
  if (isset($s[$k])) { echo $s[$k]; }
  echo $s[$i] ?? 1; echo isset($l[$i]); echo empty($s[$i]);
  $acc = [];
  foreach ($arr as $kx => $v) { if (!isset($acc[$kx])) { $acc[$kx] = 0; } $acc[$kx]++; echo $acc[$kx]; }
  $t = [];
  while ($i--) { echo $t[$i]; $t[$i] = 1; }
  $w = []; echo $w[$i]; echo $w[$k] ?? 1;
  [$k => $z] = $s; [$i => $zz] = $s;
}
