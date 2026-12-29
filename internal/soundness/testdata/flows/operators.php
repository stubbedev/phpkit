<?php

namespace App\Operators;

use function App\sink;

function itemOfWritten(): void
{
    $later = ['later'];
    $all = ['sooner'];
    $read = $all[($all = $later) === [] ? 1 : 0];
    sink($read);
}

function joinedToWritten(): void
{
    $later = 'later';
    $text = 'sooner';
    sink($text . ($text = $later));
}

function joinedAtOnce(): void
{
    $later = 'later';
    $text = 'sooner';
    sink($text . '.' . ($text = $later));
}

function tenth(int &$number): int
{
    $number = 10;

    return 100;
}

function addedToWritten(): void
{
    $number = 1;
    $sum = $number + (function () use (&$number) {
        $number = 10;

        return 100;
    })();
    sink($sum);
}

function subtractedFromWritten(): void
{
    $number = 1;
    $rest = $number - tenth($number);
    sink($rest);
}

function itemByWritten(): void
{
    $all = ['sooner'];
    $read = $all[(function () use (&$all) {
        $all = ['later'];

        return 0;
    })()];
    sink($read);
}
