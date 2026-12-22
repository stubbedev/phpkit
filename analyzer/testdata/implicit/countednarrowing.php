<?php
namespace Countednarrowing;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @param int<0, max> $i
   * @param list<int>|false $c */
  public function a(int $i, $c, int $j, ?int $z, int $q, int|float|null $f): void {
    $n = \count($c);
    if ($i < $n) { show($n); show($c); }
    if ($n > $i) { show($n); show($c); }
    if ($n > 0) { show($n); show($c); }
    if ($n) { show($n); show($c); }
    if ($n >= 2) { show($n); show($c); }
    if ($i + 3 < $n) { show($n); show($c); }
    if ($n === 3) { show($n); show($c); }
    if ($n !== 0) { show($n); show($c); }
    if ($i < $j) { show($i); show($j); } else { show($i); show($j); }
    if ($j <= $i) { show($i); show($j); } else { show($i); show($j); }
    if ($z <= $i) { show($i); show($z); } else { show($i); show($z); }
    if ($z > $i) { show($i); show($z); } else { show($i); show($z); }
    if ($z < 0) { show($z); } else { show($z); }
    if (0 > $z) { show($z); } else { show($z); }
    if ($z < $q) { show($z); } else { show($z); }
    if ($f < $i) { show($f); } else { show($f); }
    if ($f > $i) { show($f); } else { show($f); }
    if (5 > $f) { show($f); } else { show($f); }
    if (($a = $j) > ($b = $i)) { show($a); show($b); show($j); }
  }
}
