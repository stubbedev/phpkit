<?php

namespace ClosureUses;

function uses1(int $a, int $b, int $c, int $d, int $e): void {
    $f = function () use ($a): int { return 1; };
    $g = function () use ($b): int { $b = 1; return $b; };
    $h = function () use (&$c): int { return 1; };
    $i = function () use (&$c): void { $c = 1; };
    $j = function () use ($d): int { $z = $d; return 1; };
    $k = function () use ($e): int { $e++; return 1; };
    $l = function () use ($e): int { return $GLOBALS['x'] ?? 1; };
    $m = function () use ($e): int { extract(['a' => 1]); return 1; };
    $n = function () use ($e): array { return get_defined_vars(); };
    $o = function () use ($e): int { return ${'e'}; };
    $p = function () use ($e): array { return compact('e'); };
    $q = function () use ($e): \Closure { return fn () => $e; };
    $r = function () use ($e): \Closure { return function () use ($e) { return 1; }; };
    $s = function () use ($e): int { if (rand(0, 1) === 1) { $e = 2; } return $e; };
    $t = function () use ($e): int { $e = $e + 1; return 1; };
    $u = static function () use ($a, $b): int { return $a; };
    $v = function () use ($e): int { $e .= 'a'; return 1; };
    $w = function () use ($e) { unset($e); };
    $x = function () use ($e): int { eval('echo 1;'); return 1; };
    $y2 = function () use ($e): \Generator { yield 1; };
    $y3 = function () use ($e): void { static $e2 = 1; echo $e2; };
    $y4 = function (int $z) use ($e): void { isset($e); };
    var_dump($f, $g, $h, $i, $j, $k, $l, $m, $n, $o, $p, $q, $r, $s, $t, $u, $v, $w, $x, $y2, $y3, $y4);
}
class UsesC { public function m(int $a): \Closure { return function () use ($a): int { return 1; }; } }
$top = 1;
$fn = function () use ($top): int { return 1; };
$fn2 = function () use ($undefinedTop): int { return 1; };

function onlyFed(int $a, int $b): \Closure
{
    return function () use ($a, $b): int {
        $c = $a;
        while (rand(0, 1) === 1) {
            $c = $c + $b;
        }

        return 1;
    };
}
