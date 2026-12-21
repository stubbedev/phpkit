<?php
namespace Checks\OffsetWrites;
class Obj {}
/** @implements \ArrayAccess<int, Obj> */
class Ints implements \ArrayAccess {
    public function offsetExists(mixed $offset): bool { return true; }
    public function offsetGet(mixed $offset): Obj { return new Obj; }
    public function offsetSet(mixed $offset, mixed $value): void { $this->x(); }
    public function offsetUnset(mixed $offset): void { $this->x(); }
    private function x(): void { echo 1; }
}
class Native implements \ArrayAccess {
    public function offsetExists($offset): bool { return true; }
    public function offsetGet($offset): string { return ''; }
    /** @param string $offset
     * @param int $value */
    public function offsetSet($offset, $value): void { echo 1; }
    public function offsetUnset($offset): void { echo 1; }
}
/**
 * @template K
 * @template V
 * @param mixed $m
 * @param array<string> $as
 * @param list<string>|string $ls
 * @param int|string $is
 * @param K $k
 * @param V $v
 * @param \ArrayObject<int, string> $ao
 * @param \ArrayObject<K, V> $aot
 * @param \SplObjectStorage<Obj, int> $sos
 * @param numeric-string $ns
 * @param array{0: string} $sh
 * @param 'a'|'b' $lits
 * @param non-empty-string $nes
 * @param Native|string $nst
 * @param \ArrayAccess<int, string>|array<int, string> $aaa
 */
function f($m, $im, string $s, int $i, float $f, bool $b, ?int $ni, array $as, $ls, $is, Ints $o, Native $n, $k, $v, $ao, $aot, $sos, $ns, $sh, $lits, $nes, $nst, $aaa, ?string $nus, ?Native $nn, \stdClass $std): void {
    $s1 = $s; $s1['a'] = 'x';
    $s1 = $s; $s1[$s] = 'x';
    $s1 = $s; $s1[$i] = 'x';
    $s1 = $s; $s1[1] = 'x';
    $s1 = $s; $s1[] = 'x';
    $s1 = $s; $s1[$m] = 'x';
    $s1 = $s; $s1[$im] = 'x';
    $s1 = $s; $s1[$f] = 'x';
    $s1 = $s; $s1[$b] = 'x';
    $s1 = $s; $s1[$ni] = 'x';
    $s1 = $s; $s1['1'] = 'x';
    $s1 = $s; $s1[$is] = 'x';
    $s1 = $s; $s1[$k] = 'x';
    $s1 = $s; $s1[$ns] = 'x';
    $s1 = $s; $s1[$i] = [];
    $s1 = $s; $s1[$i] = 5;
    $s1 = $s; $s1[$i] = 'xyz';
    $s1 = 'abc'; $s1[1] = 'xyz';
    $s1 = 'abc'; $s1[-1] = 'x';
    $s1 = 'abc'; $s1['q'] = 'x';
    $s1 = ''; $s1[] = 'x';
    $ls1 = $ls; $ls1[] = 'x';
    $ls1 = $ls; $ls1[0] = 'x';
    $ls1 = $ls; $ls1['a'] = 'x';
    $is1 = $is; $is1['a'] = 'x';
    $x1 = $as; $x1['a']['b'] = 'x';
    $x2 = $as; $x2['a'][] = 'x';
    $x3 = $as; $x3[$i]['b']['c'] = 'x';
    $x4 = $sh; $x4[0]['a'] = 'x';
    $l1 = $lits; $l1['a'] = 'x';
    $l1 = $lits; $l1[] = 'x';
    $n1 = $nes; $n1['a'] = 'x';
    $x5 = $o; $x5['a'] = new Obj;
    $x6 = $o; $x6[1] = new Obj;
    $x7 = $o; $x7[1] = 5;
    $x8 = $o; $x8[] = new Obj;
    $x9 = $o; $x9[$m] = $m;
    $x10 = $o; $x10[$im] = $im;
    $x11 = $n; $x11[1] = 1;
    $x12 = $n; $x12['a'] = 1;
    $x13 = $n; $x13['a'] = 'b';
    $x14 = $n; $x14[] = 1;
    $x15 = $n; $x15[$m] = 1;
    $x16 = $n; $x16[$is] = 1;
    $x17 = $n; $x17[$k] = 1;
    $x18 = $n; $x18['a'] = $is;
    $x19 = $n; $x19['a'] = $m;
    $x20 = $n; $x20['a'] = $v;
    $x21 = $ao; $x21['a'] = 'x';
    $x22 = $ao; $x22[1] = 'x';
    $x23 = $ao; $x23[1] = 1;
    $x24 = $ao; $x24[] = 'x';
    $x25 = $aot; $x25[$k] = $v;
    $x26 = $aot; $x26[1] = $v;
    $x27 = $aot; $x27[$k] = 1;
    $x28 = $aot; $x28[] = $v;
    $x29 = $sos; $x29[$std] = 1;
    $x30 = $sos; $x30[new Obj] = 1;
    $x31 = $sos; $x31[new Obj] = 'x';
    $x32 = $sos; $x32[$m] = 1;
    $x33 = $nst; $x33[1] = 1;
    $x34 = $aaa; $x34['x'] = 'x';
    $x35 = $aaa; $x35[] = 'x';
    $x36 = $aaa; $x36[1] = 5;
    $x37 = $nus; $x37['a'] = 'x';
    $x38 = $nn; $x38[1] = 1;
    $x39 = $n; $x39[1][2] = 1;
    $x40 = $n; $x40['a']['b'] = 1;
    $x41 = $n; $x41[1] .= 'x';
    $x42 = $n; $x42['a'] .= 'x';
    $x43 = $n; $x43[1] ??= 1;
    $x44 = $n; $x44['a'] ??= 'x';
    $x46 = $n; $x46[1]++;
    $x47 = $n; [$x47[1]] = [1];
    $x48 = $n; [$x48['a']] = ['x'];
    $x49 = $n; foreach ([1, 2] as $x49[1]) {}
    $x50 = $n; foreach ([1, 2] as $x50[2] => $x50['a']) {}
    $x51 = $n; $x51[1] = &$i;
    $s2 = $s; $s2['a'] .= 'x';
    $s2 = $s; $s2[] .= 'x';
    $x52 = $n; unset($x52[1]);
    $y1 = $aaa; $y1['x'] = 'x'; $y1[1] = 5;
    $y2 = $aaa; $y2[1] = 5; $y2['x'] = 'x';
    $y3 = $as; $y3['a']['b'] = 'x'; $y3['a'][] = 'x';
    $y4 = $n; $y4['a'] = $s; $y4['b'] = $s; \PHPStan\dumpType($y4['a']);
    $y5 = $sos; $y5[new \stdClass] = 1;
    $y6 = $s; $y6['a'] = 'x';
    $z1 = $n; $z1['a'] += 1.5;
    $z2 = $n; $z2['b'] = $s + 1;
    $z3 = $n; $z3['b'] = $i + 1.5;
}
