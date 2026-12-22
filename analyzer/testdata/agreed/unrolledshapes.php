<?php
namespace Agreed\Unrolledshapes;
/** @param non-empty-list<int> $l
 * @param non-empty-array<string, int> $a
 * @param array{int, string} $s
 * @param array{a?: int} $o */
function r(array $l, array $a, array $s, array $o, array $m): void {
 reset($l); \Agreed\shown($l); end($a); \Agreed\shown($a); next($s); \Agreed\shown($s); reset($o); \Agreed\shown($o);
 $c = [1, 2]; reset($c); \Agreed\shown($c); \Agreed\shown(reset($c));
 if ($m) { \Agreed\shown($m); reset($m); \Agreed\shown($m); }
 key($c); current($c); \Agreed\shown($c);
}
/** @param list<int> $l */
function s(array $l): void { if ($l === []) { return; } $x = reset($l); \Agreed\shown([$x, $l]); $y = end($l); \Agreed\shown([$y, $l]); }
/** @param array<'v', int> $p
 * @return array{v?: int} */
function n(array $p): array { return $p; }
/** @param array<'v', int> $p
 * @return array{v: int} */
function n2(array $p): array { return $p; }
/** @param array<string, int> $p
 * @return array{v?: int} */
function n3(array $p): array { return $p; }
/** @param array $p
 * @return array{v?: int} */
function n4($p): array { if (!\is_array($p)) { throw new \Exception; } foreach ($p as $k => $v) { if ($k !== 'v') { throw new \Exception; } if (!is_int($v)) { throw new \Exception; } } return $p; }
/** @param mixed $p
 * @return array{v?: int} */
function n5($p): array { if (!\is_array($p)) { throw new \Exception; } foreach ($p as $k => $v) { if ($k !== 'v') { throw new \Exception; } if (!is_int($v)) { throw new \Exception; } } return $p; }
