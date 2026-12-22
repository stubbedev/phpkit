<?php
namespace Agreed\Randomranges;
/** @param int<1,5> $a
 * @param int<3,9> $b */
function r(int $a, int $b, int $i, string $s): void {
  \Agreed\shown([rand(), mt_rand(), rand(1, 5), rand(5, 1), rand($a, $b), rand($b, $a), mt_rand($a, $b), random_int($a, $b), random_int($b, $a), rand($i, 5), mt_rand(5, $i), random_int(3, 3), lcg_value(), mt_getrandmax(), rand($s, 5)]);
  \Agreed\shown([array_replace([1], [2]), array_replace(['a' => 1], ['b' => 2]), bin2hex($s), substr(bin2hex(random_bytes(3)), 0, 3), bin2hex(random_bytes(3)), random_bytes(3), substr('abc', 1), substr($s, 1), substr(bin2hex(random_bytes(3)), 1)]);
}
