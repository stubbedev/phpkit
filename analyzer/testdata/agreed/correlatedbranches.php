<?php
namespace Agreed\Correlatedbranches;
class V {
  function p(bool $b, bool $c): void {
    if ($b) { $o = rand(); }
    if ($o || $c) { echo $o; } else { echo $o; }
    if ($b) { $q = rand(); }
    if ($q && $c) { echo $q; } else { echo $q; }
    if ($b) { $r = rand(); }
    if ($r > 5 && $c) { echo $r; } else { echo $r; }
    if ($b) { $s = rand(); }
    if ((($s = rand()) && $b) || $c) { echo $s; }
    if ($b) { $t = rand(); }
    if (isset($t) || $c) { echo $t; }
    if (($u = $b) || $c) { echo $u; }
    if (($w = $b) && $c) { echo $w; } else { echo $w; }
    if (($b && $x = 5) || $c) { echo $x; }
    if (($b || $y = 5) || $c) { echo $y; }
    if (($b && $z = 5) || ($c && $z = 6) || ($z = rand())) { echo $z; }
  }
}
