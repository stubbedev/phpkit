<?php

namespace DeadWrites\Offsets;

class B
{
    public int $p = 0;
    const K = 'x';
    /** @param array<string,int> $m */
    function a(array $m, object $o, string $s): int
    {
        $a = ['x' => 1, 'y' => 2];
        unset($a['x']);
        echo $a['y'];
        $b = ['x' => 1, 'y' => 2];
        unset($b['x']);
        echo $b['x'] ?? 1;
        $c = 1;
        unset($c);
        $d = $o;
        unset($d);
        $e = [$o];
        unset($e);
        $f = [1];
        unset($f);
        $f = 2;
        echo $f;
        $g = ['x' => 1];
        $g[self::K] = 2;
        echo $g['x'];
        $h = ['x' => 1];
        $h[$s] = 2;
        echo $h['x'];
        $i = [];
        $i[$s] = 2;
        $j = [self::K => 1, 'z' => 1];
        echo $j['z'];
        $k = 'z';
        $l = [$k => 1];
        $l[$k] = 2;
        echo $l[$k];
        $n = [];
        $n[] = 1;
        $n[] = 2;
        echo $n[1];
        $q = [];
        $q['a']['b'] = 1;
        $q['a']['c'] = 2;
        echo $q['a']['b'];
        $r = $m;
        $r['x']++;
        $r['x'] = 3;
        echo $r['x'];
        $t = ['a' => 1];
        $t['a'] += 2;
        $t['a'] = 3;
        echo $t['a'];
        $u = $m;
        unset($u['x']);
        echo count($u);
        $v = [1, 2, 3];
        foreach ($v as $w => $x) {
            $v[$w] = $x + 1;
        }
        return 1;
    }
    function b(int $n): int
    {
        for ($i = 0; $i < 10; $i++) {
            $last = $i;
        }
        $x = 0;
        while ($n-- > 0) {
            $x = $x + $n;
            $y = $x;
        }
        $total = 0;
        foreach ([1, 2] as $k => $v) {
            $total += $k * $v;
        }
        $s = 0;
        $t = $s;
        $t = $t;
        $f = 0;
        $g = 0;
        for ($j = 0; $j < 5; $j++) {
            [$f, $g] = [$g, $f];
        }
        $arr = ['x' => $n];
        $arr2 = $arr;
        $arr3 = $arr2['x'];
        $l1 = $n;
        $l2 = ['p' => $l1, 'q' => 3];
        echo $l2['q'];
        $c = true;
        if ($c && $n) {
            echo 1;
        }
        $u = $n ? 'a' : 'b';
        $u2 = $u;
        $m1 = 1;
        $m2 = max($m1, 2);
        if ($z = $n) {
            echo 1;
        }
        $w1 = $w2 = $n;
        $ff = fn($x) => $x + $n;
        try {
            $q = 1;
            $r = $q;
        } catch (\Throwable $e) {
            $e2 = $e->getMessage();
        }
        return $n;
    }
}
