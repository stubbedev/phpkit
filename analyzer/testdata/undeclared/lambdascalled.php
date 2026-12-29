<?php

declare(strict_types=1);

namespace Undeclared\LambdasCalled;

$doubled = fn($n) => $n * 2;
$two = $doubled(1);
$named = function ($name, $times = 2) {
    return [$name, $times];
};
$pair = $named('a');
$pairs = [$named('b', 3.5)];
$most = array_map(fn($n) => $n, [1, 2]);

$made = (function ($n) {
    return $n;
})(5);
$quoted = (fn($text) => $text)('a');

$reached = fn($n) => $n;
$known = $reached(1);
$handed = fn($n) => $n;
$first = $handed(1);
$others = array_map($handed, ['a']);
$captured = fn($n) => $n;
$own = $captured(1);
$later = function () use ($captured) {
    return $captured('a');
};
$text = $later();
$copied = fn($n) => $n;
$number = $copied(1);
$copy = $copied;
$letter = $copy('a');
$referred = fn($n) => $n;
$one = $referred(1);
$reference = &$referred;
$reference = fn($n) => 'a';

function reaching(): mixed
{
    global $reached;
    $given = $reached('a');

    return $given;
}

function called(int $n): array
{
    $made = (function ($given) use (&$n) {
        $n = 'a';

        return $given;
    })($n);
    $after = $n;
    $summed = (fn($x, ...$rest) => $x)(1.5, 2);
    $nested = (fn($x) => (fn($y) => $y)($x))('a');

    return [$made, $after, $summed, $nested];
}
