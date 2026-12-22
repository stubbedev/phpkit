<?php
namespace Mixeddisjuncts;
use function PHPStan\dumpType;
function f(mixed $l, mixed $m, mixed $n, mixed $o, mixed $p, mixed $q, mixed $r, mixed $t, mixed $u, mixed $v, bool $b): void {
  if ($l['a'] >= 4) { echo 1; } elseif ($l['a'] >= 3) { echo 2; }
  if ($l['a'] >= 4) { echo 1; }
  $h = (bool) $m['c'];
  echo $m['c'] ? 1 : 2;
  echo $h ? 1 : 2;
  echo $m['c'];
  if ($n['x']) { echo 1; }
  echo $n['x'];
  if ($o['x'] === 5) { echo 1; }
  echo $o['x'];
  if ($p['x'] == $b) { echo 1; }
  echo $p['x'];
  if (isset($q['x'])) { echo 1; }
  echo $q['x'];
  if (isset($r['x'], $r['y'])) { echo $r['x']; }
  echo $r['x']; echo $r['y'];
  if (!isset($t['x'])) { echo 1; }
  echo $t['x'];
  $k = (bool) $u['c'];
  $j = $k ? 'a' : 'b';
  echo $u['c'];
  if (isset($v['x'])) { if ($v['y']) { echo 1; } echo $v['y']; }
  echo $v['y'];
}
function g(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e): void {
  $k = (bool) $a['c'];
  $x = $k && 'e' === $a['s'];
  $j = $k ? 'a' : 'b';
  $i = $k ? 'a' : null;
  if ($x) { echo 1; }
  echo $a['c'];
  if (is_string($b['c'])) { echo 1; }
  echo $b['c'];
  if ($c['c'] instanceof \Countable) { echo 1; }
  echo $c['c'];
  echo $d['c'] > 1 ? 1 : 2; echo $d['c'];
  echo $e['c'] ?? 1; echo $e['c']; 
}
