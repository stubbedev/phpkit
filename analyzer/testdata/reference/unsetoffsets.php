<?php
namespace Unsetoffsets;
use function PHPStan\dumpType;
class O { public ?int $n = null; /** @var array{a?: int, b?: int|null, c: int} */ public array $p = ['c' => 1]; }
class C {
  /** @param array{a?: int, b?: int|null, c: int, d: ?int, e?: array{x?: int, y: int}} $s
   * @param array{a?: int, ...} $u
   * @param array{a: int}|array{b: int} $w
   * @param array<string, int> $g
   * @param array<string, ?int> $gn
   * @param array{a?: int|null, ...<string, int>} $v */
  function a(array $s, array $u, array $w, array $g, array $gn, array $v, O $o, ?int $n, int $i, ?O $on): void {
    if (!isset($s['a'])) { dumpType($s); }
    if (!isset($s['b'])) { dumpType($s); }
    if (!isset($s['c'])) { dumpType($s); }
    if (!isset($s['d'])) { dumpType($s); }
    if (!isset($s['e'])) { dumpType($s); }
    if (!isset($s['e']['x'])) { dumpType($s); dumpType($s['e'] ?? 1); }
    if (!isset($s['zz'])) { dumpType($s); }
    if (!isset($u['a'])) { dumpType($u); }
    if (!isset($u['zz'])) { dumpType($u); }
    if (!isset($w['a'])) { dumpType($w); }
    if (!isset($g['a'])) { dumpType($g); dumpType($g['a'] ?? 'no'); }
    if (!isset($gn['a'])) { dumpType($gn); }
    if (!isset($v['a'])) { dumpType($v); }
    if (!isset($o->p['a'])) { dumpType($o->p); }
    if (!isset($o->n)) { dumpType($o->n); }
    if (!isset($n)) { dumpType($n); }
    if (!isset($on->n)) { dumpType($on); }
    if (!isset($s['a'], $s['b'])) { dumpType($s); }
    if (isset($s['a']) || isset($s['b'])) { echo 1; } else { dumpType($s); }
    if (empty($s['a'])) { dumpType($s); }
    if (($s['a'] ?? null) === null) { dumpType($s); }
    if (!isset($u['a'])) { $u['a'] = 'str'; } dumpType($u);
    if (!isset($s['a'])) { $s['a'] = 'str'; } dumpType($s);
  }
  /** @param array{a?: int, b?: int|null} $s */
  function b(array $s): void { if (isset($s['a'])) { $x = $s['a']; unset($s['a']); } else { $x = 1; } dumpType($s); dumpType($x); }
  /** @param array{a?: int, b?: int|null} $s */
  function c(array $s): void { if (!array_key_exists('a', $s)) { dumpType($s); } if (!array_key_exists('b', $s)) { dumpType($s); } }
  /** @param list<int> $s */
  function d(array $s): void { if (!isset($s[0])) { dumpType($s); } if (!isset($s[1])) { dumpType($s); } if (!isset($s['a'])) { dumpType($s); } }
}
