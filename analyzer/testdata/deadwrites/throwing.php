<?php

namespace DeadWrites\Throwing;

function f(): int
{
    return rand();
}
/** @throws \RuntimeException */
function g(): int
{
    throw new \RuntimeException();
}
/** @throws void */
function h(): int
{
    return 1;
}
class S
{
    function __toString(): string
    {
        return 'a';
    }
}
class T
{
    /** @var array<int,int> */
    public array $a = [];
    public ?T $n = null;
    public int $k = 0;
    function a(S $s): int
    {
        $x = 1;
        try {
            echo $s;
            $x = 2;
        } catch (\Exception $e) {
            echo $x;
        }
        return 1;
    }
    function b(): int
    {
        $ok = false;
        try {
            f();
            $ok = true;
        } finally {
            if (!$ok) {
                echo 1;
            }
        }
        return 1;
    }
    function c(): int
    {
        $x = 1;
        try {
            $x = h();
            $x = 3;
        } catch (\Exception $e) {
            echo $x;
        }
        return 1;
    }
    function d(): int
    {
        $x = 1;
        try {
            $x = g();
            $x = 3;
            g();
            $x = 4;
        } catch (\RuntimeException $e) {
            echo $x;
        }
        $x = 5;
        return 1;
    }
    function e(array $ids): int
    {
        $e = null;
        foreach ($ids as $i) {
            try {
                $e = null;
                $v = $this->a[$i];
                $e = f();
            } catch (\Exception $e) {
            }
            if ($e) {
                echo $v;
            }
        }
        return 1;
    }
    function j(array $ids): int
    {
        $v = null;
        foreach ($ids as $i => $v) {
            echo $i;
        }
        foreach ($ids as $i) {
            try {
                $v = $this->a[$i];
                f();
            } catch (\Exception $e) {
            }
            echo $v;
        }
        return 1;
    }
    function k(): int
    {
        $tag = 'a';
        foreach ($this->a as $tag => $_v) {
            echo 1;
        }
        while (($this->a[$tag = f()] ?? 1) > 3) {
            echo $tag;
        }
        return 1;
    }
    function l(): int
    {
        $x = 1;
        $q = $this->n?->a[$x = 2];
        $x = 3;
        return $q;
    }
    function m(array $p): array
    {
        $v = 3;
        echo $v;
        foreach ($p as $k => &$v) {
            $p[$k] =& $v;
        }
        unset($v);
        $v = 1;
        foreach ($p as $k => &$v) {
            $v = 2;
        }
        return $p;
    }
    function n(array $p): int
    {
        $c = 0;
        $i = 5;
        $f = function () use (&$c) {
            $c++;
        };
        $f();
        foreach ($p as $c) {
            echo 1;
        }
        sort($p);
        foreach ($p as $i) {
            echo $i;
        }
        return $c + $i;
    }
    function o(): int
    {
        $x = 1;
        try {
            return f();
        } finally {
            $x = 2;
        }
    }
    function p(): int
    {
        $r = null;
        try {
            $r = f();
            return $r;
        } catch (\Throwable $t) {
            $r = 3;
            throw $t;
        } finally {
            echo $r;
        }
    }
    function q(array $p): int
    {
        $n = 0;
        $w = 1;
        do {
            $n++;
            $w = $n;
        } while ($n < 5);
        $z = 1;
        switch ($n) {
            case 1:
                $z = 2;
                break;
            case 2:
                $z = 3;
            default:
                $z = 4;
        }
        return $z;
    }
    function r(array $p): int
    {
        $i = 0;
        $m = 1;
        while (true) {
            $i++;
            if ($i > 5) {
                break;
            }
            $m = $i;
        }
        $t = $this->k;
        $this->k = $t = 5;
        return $i;
    }
    function s(string $s): string
    {
        $last = '';
        $out = '';
        for ($i = 0, $n = strlen($s); $i < $n; ++$i) {
            $last = $s[$i];
            $out .= $last;
        }
        $i = 3;
        return $out;
    }
    function t(): void
    {
        $a = $b = [];
        $a[] = 1;
        $b['x'][] = 2;
        $c['z'] = 1;
        print_r($c);
        [, $d] = [1, 2];
        ['k' => $e] = ['k' => 1];
        [[$f1], $g1] = [[1], 2];
        echo $g1;
    }
}
