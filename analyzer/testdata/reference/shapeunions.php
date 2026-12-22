<?php
namespace Shapeunions;
use function PHPStan\dumpType;
class NA { public int $x = 1;
/** @return array<string, mixed> */
function js(): array { return ['n' => 'a'] + get_object_vars($this); }
/** @return array<string, mixed> */
function jt(array $a): array { return ['n' => 'a'] + $a; }
/** @return array<string, int>
 * @param array<int> $a */
function ju(array $a): array { return ['n' => 1] + $a; }
/** @return array<string, int>
 * @param array<int, int> $a */
function jv(array $a): array { return ['n' => 1] + $a; }
/** @return array<string, int>
 * @param array<int> $a */
function jw(array $a): array { return $a + ['n' => 1]; }
}
/** @param list<int> $l
 * @param array<int> $s
 * @param array<string,int>|list<string> $u
 * @param non-empty-array<string,int> $ne */
function h($l, $s, $u, $ne, array $e = []) { dumpType([] + $l); dumpType([] + $s); dumpType(['a'] + $l); dumpType(['n' => 1] + $l); dumpType(['n' => 1] + $u); dumpType(['n' => 1] + $ne); dumpType((rand(0, 1) ? ['n' => 1] : ['m' => 'b']) + $s); 
 $x = ['n' => 1] + $s; dumpType($x['n']); dumpType($x['q']); dumpType($x + ['q' => 'z']); foreach ($x as $k => $v) { dumpType($k); dumpType($v); } $x['r'] = 5; dumpType($x); unset($x['n']); dumpType($x); }
