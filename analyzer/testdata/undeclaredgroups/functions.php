<?php

namespace Undeclared\Groups;

function isEven($n)
{
    return $n <= 0 ? true : isOdd($n - 1);
}

function isOdd($n)
{
    return $n <= 0 ? 'odd' : isEven($n - 1);
}

function red($n)
{
    if ($n > 3) {
        return green($n - 1);
    }

    return 1;
}

function green($n)
{
    $next = blue($n - 1);

    return $next === null ? 2.5 : $next;
}

function blue($n)
{
    return $n % 2 ? red($n - 1) : null;
}

function endless($n)
{
    if ($n > 2) {
        throw new \LogicException();
    }

    return without($n + 1);
}

function without($n)
{
    return endless($n + 1);
}

function inner($n)
{
    return $n > 0 ? [outer($n - 1)] : [];
}

function outer($n)
{
    return $n > 0 ? ['in' => inner($n - 1)] : null;
}

function counts($n)
{
    return $n > 0 ? raises($n - 1) + 1 : 0;
}

function raises($n)
{
    return $n > 0 ? counts($n - 1) * 2 : 1;
}

function caught($n)
{
    try {
        return throws($n);
    } catch (\RuntimeException $e) {
        return 'caught';
    }
}

function throws($n)
{
    if ($n > 1) {
        throw new \RuntimeException();
    }
    caught($n + 1);
    throw new \RuntimeException();
}

function builds($n)
{
    return $n > 0 ? asks($n - 1) : new Box();
}

function asks($n)
{
    return builds(0)->open($n - 1);
}

function given($n)
{
    return $n > 0 ? $n : handed($n);
}

function handed($n)
{
    return $n > 0 ? 1 : ($n < 0 ? given(-$n) : 'none');
}

function turnsLeft($a, $b, $n)
{
    return $n > 0 ? turnsRight($b, $a, $n - 1) : $a;
}

function turnsRight($c, $d, $n)
{
    return $n > 0 ? turnsLeft($c, $d, $n - 1) : [$d];
}

function wrapsIn($v, $n)
{
    return $n > 0 ? wrapsOut([$v], $n - 1) : $v;
}

function wrapsOut($w, $n)
{
    return $n > 0 ? wrapsIn(['out' => $w], $n - 1) : $w;
}

function keepsLeft($v, $n)
{
    return function () use ($v, $n) {
        return $n > 0 ? keepsRight($v, $n - 1)() : $v;
    };
}

function keepsRight($w, $n)
{
    return function () use ($w, $n) {
        return $n > 0 ? keepsLeft($w, $n - 1)() : [$w];
    };
}

function onlyLeft($v)
{
    return onlyRight($v);
}

function onlyRight($w)
{
    return $w ? onlyLeft(null) : $w;
}
