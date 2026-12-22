<?php
namespace Undefinedoffsets;
class U {
  public function a(array $a, bool $c): void {
    if ($c) { $x = 1; $y = 2; $z = 3; $w = 4; $v = 5; $u = 6; }
    echo $a[$x] ?? '';
    echo isset($a[$y]);
    $f = function () use ($z) { return $z; };
    $f = fn () => $w;
    $f = function () use (&$v) { return $v; };
    echo empty($a[$u]);
    if ($c) { $x1 = 1; $y1 = 2; $z1 = 3; }
    echo $x1 ?? 5;
    echo isset($y1);
    echo $a[$z1 ?? 1] ?? 2;
    $f = function () use ($nope) { return $nope; };
    echo $a[$nope2] ?? '';
    echo $a[$nope2]['x'] ?? '';
    if ($c) { $q = 1; }
    if (isset($a[$q])) { echo $q; }
    unset($a[$q]);
  }
}
