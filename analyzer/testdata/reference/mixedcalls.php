<?php
namespace Mixedcalls;
/** @template TV */
class C {
    /** @param TV $v
     *  @param TV|int $w
     *  @param array<int, mixed> $arr */
    public function r1($v, mixed $m, $w, $arr): void {
      echo $m / 2;
      echo $m + 2;
      echo $m . 'a';
      echo $m[0] / 2;
      echo $m[0] + 2;
      echo $m[0] . 'a';
      echo $m / $m;
      echo $m[0] / $m[1];
      echo $v / 2;
      echo $v[0] / 2;
      echo $v[0] . 'a';
      echo $w / 2;
      echo $w + 2;
      echo $arr[0] / 2;
      echo $arr[0] + 2;
      echo 2 / $m;
      echo 2 - $m;
      echo $m - 2;
      echo $m * 2;
      echo $m % 2;
      echo 2 % $m;
      echo $m ** 2;
      echo $m | 2;
      echo $m << 2;
      echo $v % 2;
      echo $v * 2;
      echo 2 / $v;
    }
}
