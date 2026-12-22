<?php
namespace Agreed\Bitwiseranges;
/** @param int<0,3> $a
 * @param int<0,511> $b
 * @param int<0,max> $c
 * @param int<-5,5> $d
 * @param int<0,128> $e
 * @param int<0,129> $f
 * @param 1|2|int<5,9> $g */
function f(int $a, int $b, int $c, int $d, int $e, int $f, int $i, float $x, string $s, $m, $g, ?int $n): void {
 \Agreed\shown($a & 1);
 \Agreed\shown($a | $a);
 \Agreed\shown($a ^ 8);
 \Agreed\shown($b & ~4);
 \Agreed\shown($b | 1024);
 \Agreed\shown($b & $a);
 \Agreed\shown($b & $i);
 \Agreed\shown($i & $b);
 \Agreed\shown($c & $b);
 \Agreed\shown($c | $b);
 \Agreed\shown($c & $i);
 \Agreed\shown($c | $i);
 \Agreed\shown($d & 1);
 \Agreed\shown($d & $i);
 \Agreed\shown($e & 1);
 \Agreed\shown($f & 1);
 \Agreed\shown($f | 1);
 \Agreed\shown($x & 1);
 \Agreed\shown($x & $i);
 \Agreed\shown($g & $i);
 \Agreed\shown($g & 1);
 \Agreed\shown($g | 1);
 \Agreed\shown($a << 2);
 \Agreed\shown($a >> 1);
 \Agreed\shown($c << 2);
 \Agreed\shown($c >> 2);
 \Agreed\shown($i >> 2);
 \Agreed\shown($i << 2);
 \Agreed\shown($i << $i);
 \Agreed\shown($d << 62);
 \Agreed\shown($b << 3);
 \Agreed\shown($g << 3);
 \Agreed\shown($g << 64);
 \Agreed\shown($x << 3);
 
 
 \Agreed\shown($n << 3);
 \Agreed\shown($n & 3);
 \Agreed\shown($m & 3);
 \Agreed\shown($m & $b);
 \Agreed\shown($m | 3);
 
}
