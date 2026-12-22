<?php
namespace Agreed\Comparednulls;
/** @param array<string, class-string>|false $o
 * @param array<int>|null $n
 * @param list<string>|false $z */
function a($o, $n, $z, string $k, int $i, ?int $ni, ?float $nf, ?string $ns): void {
 $p = $o; unset($p[$k]); 
 $p = $o; foreach ($p as $q) { \Agreed\shown($q); } \Agreed\shown($p);
 $p = $o; foreach ($p as $q) { unset($p[$k]); } 
 $p = $n; unset($p[$i]); \Agreed\shown($p);
 $p = $n; foreach ($p as $q) {} \Agreed\shown($p);
 $p = $n; foreach ($p as $q) { unset($p[$i]); } \Agreed\shown($p);
 $p = $z; unset($p[$i]); 
 $p = $z; foreach ($p as $q) { foreach ($p as $r) { unset($p[$i]); } } 
 if ($ni > null) { \Agreed\shown($ni); } else { \Agreed\shown($ni); }
 if ($ni < null) { \Agreed\shown(1); } else { \Agreed\shown($ni); }
 if ($ni >= null) { \Agreed\shown($ni); }
 if ($ni <= null) { \Agreed\shown($ni); } else { \Agreed\shown($ni); }
 
}
/** @param int|bool|null $x
 * @param int<1,5> $r
 * @param 0|1|false $z */
function cmp($x, int $r, $z, bool $b): void {
 if ($x > 0) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x > 1) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x >= 1) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x >= 0) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x < 1) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x < 0) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x <= 0) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x > $r) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($x >= $r) { \Agreed\shown($x); } else { \Agreed\shown($x); }
 if ($z > 0) { \Agreed\shown($z); } else { \Agreed\shown($z); }
 if (0 < $z) { \Agreed\shown($z); } else { \Agreed\shown($z); }
 if ($z <= 0) { \Agreed\shown($z); } else { \Agreed\shown($z); }
 if ($b > 0) { \Agreed\shown($b); } else { \Agreed\shown($b); }
 if ($x > 1.5) {  } else {  }
}
