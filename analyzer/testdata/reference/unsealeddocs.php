<?php
namespace Unsealeddocs;
use function PHPStan\dumpType;
/** @param array{...<int, string>} $a
 * @param array{...<string>} $b
 * @param array{...} $c
 * @param list{...<string>} $d
 * @param list{...} $e
 * @param non-empty-array{...<int, string>} $f
 * @param non-empty-list{...<string>} $g */
function f($a, $b, $c, $d, $e, $f, $g): void { dumpType($a); dumpType($b); dumpType($c); dumpType($d); dumpType($e); dumpType($f); dumpType($g); }
/** @param array<string, int> $s
 * @param array{q?: int, ...<int>} $o */
function g($s, $o, string $k): void { $x = ['a' => 1] + $s; if (isset($x['b'])) { dumpType($x); echo $x['b']; } if (isset($x[$k])) { echo $x[$k]; } if (array_key_exists('c', $x)) { echo $x['c']; }
 $x['b'] ??= 4; echo $x['b']; unset($x['a']); echo $x['a']; if (isset($x['a'])) { echo 1; } if (!isset($o['q'])) { echo $o['q']; } echo $o['z'] ?? 2; if (empty($x['t'])) { return; } echo $x['t']; }
