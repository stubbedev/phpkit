<?php

namespace Inspect\SignedZeros;

/**
 * @param 1|2 $few
 * @param positive-int $positive
 * @return array<mixed>
 */
function folded(int $number, int $few, int $positive): array
{
    return [
        1 * -0.0,
        -0.0 * 1,
        0.0 * -1.5,
        -0.0 + -0.0,
        -0.0 + 0.0,
        -0.0 - 0,
        0.0 / -2,
        -1 / INF,
        +(-0.0),
        -(0.0),
        -1e-320 * 1e-10,
        $few * -0.0,
        $positive * -0.0,
        $number * 0.0,
        0.0 / $positive,
        $number ? 0.0 : -0.0,
        $number ? -0.0 : 0.0,
        floor(-0.0),
        ceil(-0.5),
        round(-0.0),
        sqrt(-0.0),
        fmod(-1.0, 1.0),
        array_product([-0.0]),
        array_sum([-0.0]),
        INF - INF,
        INF * 0,
        INF * -1,
        NAN * 0,
        1.0e308 * 10,
        (string) -0.0,
        'a' . (1 * -0.0),
    ];
}

folded(3, 1, 7);
folded(-3, 2, 1);
folded(0, 2, 1);

/** @return array<mixed> */
function compared(float $number): array
{
    return [
        $number === 0.0 ? (string) $number : null,
        $number === -0.0 ? 'a' . $number : null,
        $number == 0 ? $number : null,
        $number == 0 ? (string) $number : null,
        in_array($number, [0.0, 1.5], true) ? strval($number) : null,
        array_fill_keys($number === 0.0 ? [$number] : [], 1),
        array_intersect($number === 0.0 ? [$number] : [], ['0']),
        array_diff($number === 0.0 ? [$number] : [], ['0']),
    ];
}

compared(0.0);
compared(-0.0);
compared(1.5);
