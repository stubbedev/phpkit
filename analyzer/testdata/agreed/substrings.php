<?php
namespace Agreed\Substrings;
/** @param non-empty-string $n
 * @param non-falsy-string $f
 * @param lowercase-string $l
 * @param numeric-string $u
 * @param int<1,3> $r
 * @param int<2,3> $q
 * @param array{a: int, b?: string} $x
 * @param array{b: float, c?: int} $y
 * @param list<int> $z */
function s(string $n, string $f, string $l, string $u, int $r, int $q, int $i, array $x, array $y, array $z): void {
  \Agreed\shown([substr($n, 0, 1), substr($n, 0, $r), substr($f, 0, $r), substr($f, 0, $q), substr($f, 0, 2), substr($f, -1), substr($f, -3, 2), substr($l, 1), substr($u, 0, 1), substr($n, $i), substr($f, 0), substr($l, 0, 1)]);
  \Agreed\shown([substr('abc', 5), substr('abc', -5), substr('abc', 1, 1), substr('abc', 1, -1), substr('abc', 2, -2), substr('abc', 1, 9), mb_substr('æøå', 1), mb_substr('æøå', 1, 1), mb_substr($n, 0, 1), substr('abc', 3), substr($i ? 'abc' : 'x', 0, 1), substr('abc', 1, null)]);
       
}
