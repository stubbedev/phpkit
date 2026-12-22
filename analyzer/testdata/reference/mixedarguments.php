<?php
namespace Mixedarguments;
/** @template TV */
class C {
    /** @param TV $v */
    public function r1($v, mixed $m, $u, $a): void {
      echo $u + $m;
      echo $m + $u;
      echo $u . $m;
      echo $m . $u;
      echo $u - $m;
      echo $m - $u;
      echo $u + $v;
      echo $v + $u;
      echo $v . $u;
      echo $u . $v;
      echo $v * $m;
      $u += $m;
      $a[0] += $m;
      $a .= $m;
      echo $u % $m;
      echo $m / $a;
    }
}
