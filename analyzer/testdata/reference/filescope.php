<?php

namespace Filescope;

if ($a > 5) { echo $a; }
if ($b != 5) { echo $b; }
if ($c == $d) { echo $c; echo $d; }
if (in_array($e, [1, 2], true)) { echo $e; }
if (strlen($f) > 1) { echo $f; }
switch ($g) { case 1: break; default: break; }
echo $g;
switch ($h) { case 'x': echo $h; break; case 'y': echo $h; }
echo $h;
if ($i['x'] === 5) { echo $i; }
if (isset($j['x'])) { echo $j; }
if ($k->x) { echo $k; }
if (count($l)) { echo $l; }
if ($m == 'x') { echo $m; }
if ($n == null) { echo $n; }
if ($o === $p) { echo $o; echo $p; }
if (is_array($q) || is_string($q)) { echo $q; }
echo $r ? 1 : 2; echo $r;
echo $s ?: 2; echo $s;
echo $t ?? 2; echo $t;
$v ??= 3; echo $v;
echo match ($w) { 1 => 2, 2 => 3, default => 4 }; echo $w;
if ($x && $x->a) { echo $x; } echo $x;
if (!isset($y)) { echo $y; }
if (empty($z)) { echo $z; }
foreach ($aa as $ab) {} echo $aa; echo $ab;
if ($ac['x']) { echo $ac; }
