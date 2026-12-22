<?php

namespace DeadWrites\ValueFlow;

/** @return array<string,int> */
function m(): array
{
    return [];
}
class B
{
    public int $p = 0;
    /** @var array<string,int> */
    public array $q = [];
    function a(): int
    {
        $a = ['x' => 1];
        $a['x'] = 1;
        $b = ['x' => 1];
        $b['x'] = 1;
        echo $b['x'];
        $c = m();
        $c['x'] = 1;
        if (rand()) {
            $c['x'] = 1;
        }
        echo $c['x'];
        $d = [];
        $d['x'] = 1;
        $d['x'] = 1;
        $d['y'] = 2;
        echo $d['x'];
        $e = ['n' => ['m' => 1]];
        $e['n']['m'] = 1;
        echo $e['n']['m'];
        $f = [];
        $f[] = 1;
        $f[0] = 1;
        echo $f[0];
        $g = [];
        for ($i = 0; $i < 3; $i++) {
            $g[$i] = $i;
        }
        $h = 'abc';
        $h[0] = 'a';
        echo $h;
        $k = 'x';
        $l = ['x' => 1];
        $l[$k] = 1;
        echo $l['x'];
        return 1;
    }
    function b(int $n): int
    {
        $x = $n;
        $y =& $x;
        $x = 3;
        $x = 4;
        $arr = [&$n];
        $arr = 3;
        $t = $n ? $n : 1;
        $u = $n ?: 1;
        $u2 = $u ?? 3;
        $v = null;
        $v ??= $n;
        $w = $n && $u;
        $w = !$w;
        $s = "a {$n}";
        $s2 = "b {$s}";
        $o = (string) $n;
        $o2 = $o . $o;
        $h = m()['a'];
        $h2 = m()[$h];
        $mm = match ($n) {
            1 => $n,
            default => $h,
        };
        $z = $this->p;
        $z2 = $this->q[$z];
        $c = clone $this;
        $c2 = $c;
        $i1 = 1;
        $i2 = -$i1;
        $i3 = $i2 + $i1;
        $i4 = $i3 <=> $i2;
        return 0;
    }
    function c(int $n): int
    {
        $a = 1;
        $b = $c = $a;
        $d = 1;
        use2($e = $d);
        $f = 1;
        $g = [$f, 'k' => $f];
        echo $g['k'];
        $h = 0;
        $i = 0;
        $h = $i++;
        $j = 0;
        echo $j++;
        $k = 0;
        $l = ++$k;
        $m = 1;
        $m += $n;
        $o = 1;
        $o += $n;
        $o = 2;
        echo $o;
        $p = 1;
        $p .= 'x';
        $p .= 'y';
        static $q = 1;
        $q = 2;
        global $r;
        $r = 1;
        foreach ([1, 2] as $s) {
            $t = $s;
            if ($s) {
                break;
            }
        }
        try {
            $u = 1;
            may();
            $u = 2;
        } catch (\Exception $e) {
            echo $u;
        } finally {
            $u = 4;
        }
        do {
            $v = rand();
        } while ($v > 3);
        $w = 1;
        unset($w);
        $w = 2;
        for ($x = 0, $y = 10; $x < $y; $x++) {
        }
        for ($ii = 0;; $ii++) {
            if (rand()) {
                break;
            }
        }
        return $n;
    }
    function d(int $n): void
    {
        $i = 5;
        $k = 1;
        $v = 2;
        if ($n) {
            for ($i = 0; $i < 3; $i++) {
            }
        }
        echo $i;
        foreach (m() as $k => [$v]) {
        }
        echo $k;
        $z = 1;
        foreach (m() as $z => $q) {
            $z = 3;
        }
        echo $z;
        $w = 1;
        foreach (m() as $w) {
            foreach (m() as $w) {
            }
        }
        echo $w;
        foreach (m() as [$aa, $bb]) {
            echo $aa;
        }
        foreach (m() as $cc => ['a' => $dd]) {
            echo 1;
        }
        foreach (m() as $this->p) {
            echo 1;
        }
        $arr = [];
        foreach (m() as $arr['x']) {
            echo 1;
        }
    }
    function e(int $n): \Generator
    {
        $x = 1;
        $y = yield $x;
        $z = 3;
        yield $n;
        $g = 1;
        $f = fn() => $g;
        $f2 = function () use ($g) {
            return $g;
        };
        compact('n');
        return 1;
    }
    function g(int $n): void
    {
        $x = 1;
        $x = $x;
        $y = 2;
        $y = $y + 1;
        $a = [1, 2, [3]];
        $a = [1, 2];
        echo $a[0];
        $b = ['x' => 1, 'x' => 2];
        echo $b['x'];
        $c = ['x' => $n];
        $c['x'] = 1;
        $c['x']++;
        $d['z'] = 1;
        $d['z'] = 2;
        print_r($d);
    }
}
function use2(int $x): void
{
    echo $x;
}
function may(): void
{
    throw new \Exception();
}
$top = 1;
$top = 2;
