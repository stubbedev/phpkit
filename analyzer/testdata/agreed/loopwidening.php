<?php
namespace Agreed\Loopwidening;
/** @param list<string> $a */
function e1(array $a): void { $x = null; foreach ($a as $s) { if ($x === null) { $x = ['a' => $s, 'n' => 1]; } else { $x['n']++; } } \Agreed\shown($x); }
/** @param list<string> $a */
function e2(array $a): void { $x = []; foreach ($a as $s) { $x[$s][] = 1; }  $y = []; foreach ($a as $i => $s) { $y[$i] = ['p' => $y, 'q' => $i]; }  }
/** @param list<string> $a */
function e3(array $a): void { $x = false; foreach ($a as $s) { $x = [$s, 1]; }  $y = 0; foreach ($a as $s) { $y = [$y]; }  $z = []; foreach ($a as $s) { $z = [$z, $s]; }  }
/** @param list<string> $a */
function e4(array $a): void { $t = ['c' => []]; foreach ($a as $s) { $t['c'][] = ['n' => $s, 'k' => count($t['c'])]; } \Agreed\shown($t); $w = [1]; foreach ($a as $s) { $w[] = 2; $w[] = 3; } \Agreed\shown($w); $v = $a; foreach ($a as $s) { $v[] = 5; } \Agreed\shown($v); }
/** @param array<string, list<int>> $m */
function e5(array $m, string $k): void { foreach ($m as $q => $l) { $m[$k][] = 'a'; }  $r = [0 => 1.5]; while (rand(0, 1)) { $r[] = count($r) * 2; }  }
