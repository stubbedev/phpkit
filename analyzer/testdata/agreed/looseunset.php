<?php
namespace Agreed\Looseunset;
function u1(bool $c, int $e, ?string $s, mixed $m): void {
 if ($c) { $t = rand(); }
 if ($t != 1) { echo $t; }
 if ($c) { $u = rand(); }
 if ($u == 1) { echo $u; }
 if ($c) { $v = $s; }
 if ($v != '') { echo $v; }
 if ($c) { $w = $s; }
 if ($w == '') { echo $w; }
 if ($c) { $x = $m; }
 if ($x == null) { echo $x; }
 if ($c) { $y = $m; }
 if ($y != null) { echo $y; }
 if ($c) { $z = $s; }
 if ($z == true) { echo $z; }
 if ($c) { $a = $s; }
 if ($a == 'a') { echo $a; }
}
function u2(mixed $x): void { if ($x != '') {  } if ($x != 0) {  } if ($x != 1) {  } if ($x != 'a') {  } if ($x != '0') {  } }
function u3(?array $a): void { if ($a != []) { \Agreed\shown($a); } if ($a !== []) { \Agreed\shown($a); } }
