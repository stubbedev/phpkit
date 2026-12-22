<?php
namespace Falseableoffsets;
use function PHPStan\dumpType;
/** @param list<string>|false $l
 * @param array<int>|false $a
 * @param array<string>|null $n
 * @param array<string>|string $s */
function f($l, $a, $n, $s, int $i, float|int $fi): void {
  $l[$i] .= 'a'; dumpType($l);
  $a[1] |= 5; dumpType($a);
  $n[$i] .= 'x'; dumpType($n);
  $s[$i] .= 'x'; dumpType($s);
}
/** @param list<string>|false $l */
function g($l, int $i): void { echo $l[$i]; $l[$i] .= 'a'; }
/** @param list<string>|false $l */
function h($l, int $i): void { if (false !== stripos($l[$i], 'x')) { return; } $l[$i] .= 'a'; }
/** @param list<string>|false $l */
function k($l, int $i): void { $l[$i] = 'a'; }
/** @param list<string>|false $l */
function m($l, int $i): void { $l[] = 'x'; }
function u(): void { $r = unpack('n*', 'xx'); dumpType($r); $r[1] |= ($r[5] <<= 4) & 0xF0000; dumpType($r); $r[2] |= ($r[5] <<= 4) & 0xF0000; dumpType($r); }
function u2(): void { $r = unpack('n*', 'xx'); $r[1] |= 4; $r[2] |= 5; }
function u3(): void { $r = unpack('n*', 'xx'); $r[1] = 4; dumpType($r); $r[2] = 5; }
function u4(string $f): void { $c = file($f); dumpType($c); $c[2] .= 'x'; dumpType($c); $c[3] .= 'z'; }
/** @template T of list<string>|false
 * @param list<string>|false $l
 * @param list<string>|int|null $a
 * @param array{a: int}|false $b
 * @param array{a: int}|\stdClass $c
 * @param \ArrayObject<int, int>|false $d
 * @param string|false $e
 * @param T $f
 * @param list<string>|bool $g
 * @param false $h
 * @param array<string, list<int>|false> $n
 * @param array<int, int>|callable $o
 * @param iterable<int>|array<int> $p */
function w($l, $a, $b, $c, $d, $e, $f, $g, $h, $n, $o, $p, int $i): void {
  $l[$i] ??= 'a';
  $a[$i] .= 'a';
  $b['a'] += 1;
  $b['z'] += 1;
  $c['a'] += 1;
  $d[1] += 1;
  $e[1] .= 1;
  $g[1] .= 1;
  $h[1] .= 1;
  $n['a'][1] += 1;
  $o[1] += 1;
  $p[1] += 1;
}
