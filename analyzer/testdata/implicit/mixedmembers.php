<?php

namespace App\MixedMembers;

interface A4 {} interface B4 { public int $x { get; } }
class U4 { public $un; public ?int $ty = 1; private $pr; public static $st; public function m($p) {} public function r() { return 1; }
    /** @var mixed */ public $mx;
    public function t(): void {
      \strlen($this->un); \strlen($this->un['a']); $this->un['a']->foo(); echo $this->un->x; $this->un['a']['b'] = 1; $this->un->foo(); $this->un[] = 1;
      \strlen($this->pr['q']); \strlen(self::$st); \strlen(self::$st['a']); foreach ($this->un as $z) { \strlen($z); } $this->un(); ($this->un)();
      \strlen($this->mx); \strlen($this->un . 'x'); echo $this->un + 1; \strlen($this->mx['a']); echo $this->pr;
    }
}
final class F4 { public int $a = 1; }
/** @param A4&\Countable $i
 * @param F4|U4 $u */
function lt(A4&\Countable $i, F4 $f, U4 $v, $u, ?F4 $nf, A4 $a, \stdClass $std): void {
    \strlen($f->nope);
    \strlen($f->nope());
    \strlen($i->nope);
    \strlen($i->nope());
    \strlen($u->nope);
    \strlen($u->a);
    \strlen($u->nope());
    \strlen($v->nope);
    \strlen(F4::$nope);
    \strlen(F4::nope());
    \strlen($nf?->nope);
    \strlen($a->nope());
    \strlen($std->nope);
    $f->nope->x;
    $f->nope->x();
    $f->nope['a'];
    $x = $f->nope; $x->foo(); \strlen($x);
    foreach ($f->nope as $n) { \strlen($n); }
    echo $f->nope + 1;
    if ($f->nope) { \strlen($f->nope); }
    $f->nope['a'] = 1;
    \strlen(F4::NOPE);
    \strlen($v->un);
    \strlen($v->r());
}
function wr(): void {
    $x = []; $x['a']['b'] ??= 1;
    $y = []; $y['a']['b'] .= 'x';
    $z = []; $z['a']['b'] += 1;
    $w = []; $w['a']['b']++;
    $v = []; $v['a'] ??= 1;
    $t = []; $t['a']['b']['c'] ??= 1;
    $s = ['a' => 1]; $s['q']['b'] ??= 1;
}
/** @param array<string, array<string, int>> $g
 * @param array<int, string> $is */
function wr2(array $g, mixed $m, array $is, string $k): void {
    $g['a']['b'] ??= 1; $g['a']['b'] .= 'x'; $g['a']['b']++;
    $m['a']['b'] ??= 1;
    $m['a']['b'] .= 'x';
    $is['a']['b'] ??= 1;
    $x = []; $x[$k]['b'] ??= 1;
    $x = []; $x['a'][] = 1;
    $x = []; --$x['a']['b'];
    $x = []; [$x['a']['b']] = [1];
}
function rd(U4 $u): void {
    \strlen($u->un['a']); \strlen($u->un['a']);
    $z = $u->un; \strlen($z['a']);
    $u->un = 5; \strlen($u->un);
}
