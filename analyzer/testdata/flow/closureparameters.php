<?php

namespace ClosureParameters;

function closures(): void {
    $a = function (int $a, int $b): int { return $a; };
    $b = function (int $a, int $b): int { return $b; };
    $c = fn (int $a, int $b): int => 1;
    $d = function (int $a, int $_b, int $unusedC): int { return 1; };
    $e = function (int $a, int &$b): int { return $a; };
    $f = function (int $a, int ...$b): int { return $a; };
    $g = fn (int $a, int $b): \Closure => fn (int $c): int => $a;
    $h = function (int $a): int { return func_num_args(); };
    $i = function (int $unused): int { return 1; };
    $j = function (int $a, int $b): int { $b = 1; return $a; };
    $k = function (int $a): int { $a = 1; return $a; };
    $l = function (int $a): void { };
    echo count([$a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l]);
}
